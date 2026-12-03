package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strconv"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	// allocationSeriesSQL is the series of the gross value of all assets by snapshot date. Liabilities are not assets.
	// A date on which an asset has no gross value is left out, as the totals of the snapshots are withheld.
	allocationSeriesSQL = `
daily AS (
    SELECT s.date, SUM(s.gross_value) AS total
    FROM snapshots s JOIN instruments i ON i.id = s.instrument_id
    WHERE i.class <> 'LIABILITY'
    GROUP BY s.date
    HAVING bool_and(s.gross_value IS NOT NULL)
)`

	// allocationMembersCTE takes $1 the group names with $2 and $3 their bounds as text, an empty text meaning
	// none, and $4 the group of each member with $5 the member's instrument id.
	allocationMembersCTE = `
bands AS (
    SELECT name, NULLIF(min_text, '')::numeric AS min_pct, NULLIF(max_text, '')::numeric AS max_pct
    FROM unnest($1::text[], $2::text[], $3::text[]) AS b(name, min_text, max_text)
), members AS (
    SELECT group_name, instrument_id FROM unnest($4::text[], $5::int[]) AS m(group_name, instrument_id)
)`

	// allocationDriftSQL judges each group on every date of the asset series. A group is outside the band by
	// cross multiplication, so no division rounds it, and never on a date without assets. The stay start is the date
	// after the most recent date on a different side, else the first date of the series.
	allocationDriftSQL = `WITH ` + allocationSeriesSQL + `, ` + allocationMembersCTE + `, group_daily AS (
    SELECT b.name, b.min_pct, b.max_pct, d.date, d.total, COALESCE(SUM(s.gross_value), 0) AS value
    FROM bands b CROSS JOIN daily d
    LEFT JOIN members m ON m.group_name = b.name
    LEFT JOIN snapshots s ON s.date = d.date AND s.instrument_id = m.instrument_id
    GROUP BY b.name, b.min_pct, b.max_pct, d.date, d.total
), judged AS (
    SELECT *, CASE
        WHEN total > 0 AND max_pct IS NOT NULL AND value * 100 > max_pct * total THEN 'above'
        WHEN total > 0 AND min_pct IS NOT NULL AND value * 100 < min_pct * total THEN 'below'
    END AS side
    FROM group_daily
), latest AS (
    SELECT MAX(date) AS date FROM daily
)
SELECT latest.date, j.name, trim_scale(COALESCE(j.value * 100 / NULLIF(j.total, 0), 0))::text, j.side,
       CASE WHEN j.side IS NULL THEN NULL ELSE COALESCE(
           (SELECT MIN(x.date) FROM judged x WHERE x.name = j.name AND x.date > (
               SELECT MAX(y.date) FROM judged y WHERE y.name = j.name AND y.side IS DISTINCT FROM j.side)),
           (SELECT MIN(date) FROM daily)) END,
       j.total > 0
FROM judged j JOIN latest ON j.date = latest.date`

	// allocationMemberSharesSQL takes the same parameters and lists each member's share on the latest date.
	allocationMemberSharesSQL = `WITH ` + allocationSeriesSQL + `, ` + allocationMembersCTE + `, latest AS (
    SELECT date, total FROM daily ORDER BY date DESC LIMIT 1
)
SELECT m.group_name, i.id, i.name, trim_scale(COALESCE(s.gross_value, 0) * 100 / NULLIF(latest.total, 0))::text,
       trim_scale(COALESCE(s.gross_value, 0))::text
FROM members m
JOIN instruments i ON i.id = m.instrument_id
CROSS JOIN latest
LEFT JOIN snapshots s ON s.date = latest.date AND s.instrument_id = m.instrument_id
ORDER BY m.group_name, COALESCE(s.gross_value, 0) DESC, i.id`
)

type allocationArgs struct {
	names, mins, maxs, memberGroups []string
	memberIDs                       []int32
}

// GetAllocationDrift judges every group against its band on the latest date.
func (s *Store) GetAllocationDrift(ctx context.Context, groups []domain.AllocationGroup) (*domain.AllocationDrift, error) {
	args, unmatched, err := s.allocationArgs(ctx, groups)
	if err != nil {
		return nil, err
	}

	byName := make(map[string]*domain.GroupAllocation, len(groups))

	var (
		latest        sql.NullTime
		hasAssetValue = true
	)

	rows, err := s.db.QueryxContext(ctx, allocationDriftSQL, args.names, args.mins, args.maxs, args.memberGroups, args.memberIDs)
	if err != nil {
		return nil, fmt.Errorf("reading allocation drift: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			group     domain.GroupAllocation
			side      sql.NullString
			stayStart sql.NullTime
			held      bool
		)

		if err := rows.Scan(&latest, &group.Name, &group.AllocationPercent, &side, &stayStart, &held); err != nil {
			return nil, fmt.Errorf("scanning allocation drift: %w", err)
		}

		hasAssetValue = hasAssetValue && held
		group.Side = side.String

		if stayStart.Valid {
			group.StayStart = &stayStart.Time
		}

		group.Members = []domain.MemberAllocation{}
		byName[group.Name] = &group
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading allocation drift: %w", err)
	}

	if len(byName) == 0 || !hasAssetValue {
		return nil, nil //nolint:nilnil // no snapshots, or no assets worth anything on the latest date
	}

	if err := s.addMemberShares(ctx, args, byName); err != nil {
		return nil, err
	}

	drift := &domain.AllocationDrift{Date: latest.Time, Unmatched: unmatched}
	for _, group := range groups {
		drift.Groups = append(drift.Groups, *byName[group.Name])
	}

	return drift, nil
}

// allocationArgs resolves the classes, tax categories and ids of the groups to the registered assets. A holding in
// two groups is an error; a named class, category or id that matches no asset is returned and has no member row.
func (s *Store) allocationArgs(ctx context.Context, groups []domain.AllocationGroup) (allocationArgs, []string, error) {
	registered, err := s.ListInstruments(ctx)
	if err != nil {
		return allocationArgs{}, nil, err
	}

	args := allocationArgs{}
	owner := map[int]string{}

	var unmatched []string

	for _, group := range groups {
		args.names = append(args.names, group.Name)
		args.mins = append(args.mins, boundText(group.MinPercent))
		args.maxs = append(args.maxs, boundText(group.MaxPercent))

		matched := map[string]bool{}

		for _, instrument := range registered {
			if instrument.Class == domain.ClassLiability {
				continue
			}

			via := ""

			switch {
			case slices.Contains(group.Classes, instrument.Class):
				via = instrument.Class
			case slices.Contains(group.TaxCategories, instrument.TaxCategory):
				via = instrument.TaxCategory
			case slices.Contains(group.Instruments, instrument.ID):
				via = strconv.Itoa(instrument.ID)
			default:
				continue
			}

			if other, taken := owner[instrument.ID]; taken {
				return allocationArgs{}, nil, fmt.Errorf("%w: instrument %d is in the groups %q and %q, a holding belongs to one group at most",
					domain.ErrInvalidInput, instrument.ID, other, group.Name)
			}

			owner[instrument.ID] = group.Name
			matched[via] = true

			args.memberGroups = append(args.memberGroups, group.Name)
			args.memberIDs = append(args.memberIDs, int32(instrument.ID)) //nolint:gosec // instrument ids are serial integers
		}

		for _, class := range group.Classes {
			if !matched[class] {
				unmatched = append(unmatched, "class "+class)
			}
		}

		for _, category := range group.TaxCategories {
			if !matched[category] {
				unmatched = append(unmatched, "tax category "+category)
			}
		}

		for _, id := range group.Instruments {
			if !matched[strconv.Itoa(id)] {
				unmatched = append(unmatched, "instrument "+strconv.Itoa(id))
			}
		}
	}

	return args, unmatched, nil
}

func (s *Store) addMemberShares(ctx context.Context, args allocationArgs, byName map[string]*domain.GroupAllocation) error {
	rows, err := s.db.QueryxContext(ctx, allocationMemberSharesSQL, args.names, args.mins, args.maxs, args.memberGroups, args.memberIDs)
	if err != nil {
		return fmt.Errorf("reading member allocations: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			name   string
			member domain.MemberAllocation
		)

		if err := rows.Scan(&name, &member.InstrumentID, &member.Name, &member.AllocationPercent, &member.Value); err != nil {
			return fmt.Errorf("scanning member allocation: %w", err)
		}

		group, ok := byName[name]
		if !ok {
			return fmt.Errorf("member allocation for unknown group %q", name)
		}

		group.Members = append(group.Members, member)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("reading member allocations: %w", err)
	}

	return nil
}

func boundText(bound *decimal.Decimal) string {
	if bound == nil {
		return ""
	}

	return string(*bound)
}
