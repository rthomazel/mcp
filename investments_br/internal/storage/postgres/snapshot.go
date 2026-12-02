package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/pgdb"
)

const (
	upsertSnapshotSQL = `
INSERT INTO snapshots (date, instrument_id, valuation_method, units, gross_value, estimated_tax, net_value,
                       net_withheld, market_value, value_date, carried_forward, incomplete)
VALUES ($1, $2, $3, NULLIF($4, '')::numeric, NULLIF($5, '')::numeric, NULLIF($6, '')::numeric, NULLIF($7, '')::numeric,
        NULLIF($8, ''), NULLIF($9, '')::numeric, $10, $11, NULLIF($12, ''))
ON CONFLICT (date, instrument_id) DO UPDATE
SET valuation_method = EXCLUDED.valuation_method, units = EXCLUDED.units, gross_value = EXCLUDED.gross_value,
    estimated_tax = EXCLUDED.estimated_tax, net_value = EXCLUDED.net_value, net_withheld = EXCLUDED.net_withheld,
    market_value = EXCLUDED.market_value, value_date = EXCLUDED.value_date,
    carried_forward = EXCLUDED.carried_forward, incomplete = EXCLUDED.incomplete
WHERE (snapshots.valuation_method, snapshots.units, snapshots.gross_value, snapshots.estimated_tax, snapshots.net_value,
       snapshots.net_withheld, snapshots.market_value, snapshots.value_date, snapshots.carried_forward, snapshots.incomplete)
      IS DISTINCT FROM
      (EXCLUDED.valuation_method, EXCLUDED.units, EXCLUDED.gross_value, EXCLUDED.estimated_tax, EXCLUDED.net_value,
       EXCLUDED.net_withheld, EXCLUDED.market_value, EXCLUDED.value_date, EXCLUDED.carried_forward, EXCLUDED.incomplete)`

	listSnapshotsSQL = `
SELECT date, instrument_id, valuation_method, COALESCE(units::text, ''), COALESCE(gross_value::text, ''),
       COALESCE(estimated_tax::text, ''), COALESCE(net_value::text, ''), COALESCE(net_withheld, ''),
       COALESCE(market_value::text, ''), value_date, carried_forward, COALESCE(incomplete, '')
FROM snapshots
WHERE ($1 = 0 OR instrument_id = $1)
  AND ($2::date IS NULL OR date >= $2)
  AND ($3::date IS NULL OR date <= $3)
ORDER BY date DESC, instrument_id
LIMIT $4`

	latestSnapshotSQL = `SELECT max(date) FROM snapshots`

	firstLotSQL = `
SELECT min(o.effective_date) FROM lots l JOIN transactions o ON o.id = l.opening_transaction_id`

	// reasonSeparator joins the reasons of an incomplete snapshot in its column.
	reasonSeparator = "\n"
)

// SaveSnapshots stores the valuations of a business day as snapshots, replacing the rows of the same holding and
// business day that differ, and returns how many rows were inserted or changed.
func (s *Store) SaveSnapshots(ctx context.Context, businessDay decimal.Date, valuations []domain.Valuation) (int, error) {
	snapshots := make([]domain.Snapshot, len(valuations))

	for index, valuation := range valuations {
		if !valuation.Date.Equal(businessDay) {
			return 0, fmt.Errorf("%w: a valuation of %s is not of %s", domain.ErrInvalidInput,
				valuation.Date.Format(time.DateOnly), businessDay.Format(time.DateOnly))
		}

		snapshots[index] = domain.SnapshotOf(valuation)
		if err := snapshots[index].Validate(); err != nil {
			return 0, err
		}
	}

	changed := 0

	err := pgdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		for _, snapshot := range snapshots {
			result, err := tx.ExecContext(ctx, upsertSnapshotSQL, snapshot.BusinessDay, snapshot.InstrumentID, snapshot.Method,
				snapshot.Units, snapshot.GrossValue, snapshot.EstimatedTax, snapshot.NetValue, snapshot.NetWithheld,
				snapshot.MarketValue, snapshot.ValueDate, snapshot.CarriedForward, strings.Join(snapshot.Incomplete, reasonSeparator))
			if err != nil {
				return err
			}

			affected, err := result.RowsAffected()
			if err != nil {
				return err
			}

			changed += int(affected)
		}

		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("storing snapshots: %w", err)
	}

	return changed, nil
}

// ListSnapshots returns snapshots matching filter, newest first.
func (s *Store) ListSnapshots(ctx context.Context, filter domain.SnapshotFilter) ([]domain.Snapshot, error) {
	filter, err := filter.Normalize()
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryxContext(ctx, listSnapshotsSQL, filter.InstrumentID, filter.From, filter.To, filter.Limit)
	if err != nil {
		return nil, fmt.Errorf("listing snapshots: %w", err)
	}
	defer func() { _ = rows.Close() }()

	snapshots := []domain.Snapshot{}

	for rows.Next() {
		var (
			snapshot   domain.Snapshot
			incomplete string
		)

		if err := rows.Scan(&snapshot.BusinessDay, &snapshot.InstrumentID, &snapshot.Method, &snapshot.Units, &snapshot.GrossValue,
			&snapshot.EstimatedTax, &snapshot.NetValue, &snapshot.NetWithheld, &snapshot.MarketValue, &snapshot.ValueDate,
			&snapshot.CarriedForward, &incomplete); err != nil {
			return nil, fmt.Errorf("scanning snapshot: %w", err)
		}

		if incomplete != "" {
			snapshot.Incomplete = strings.Split(incomplete, reasonSeparator)
		}

		snapshots = append(snapshots, snapshot)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing snapshots: %w", err)
	}

	return snapshots, nil
}

// LatestSnapshotDate returns the date of the newest snapshot, nil when there is none.
func (s *Store) LatestSnapshotDate(ctx context.Context) (*decimal.Date, error) {
	return s.oneDate(ctx, latestSnapshotSQL, "reading latest snapshot date")
}

// FirstLotDate returns the effective date of the first lot of any holding, nil when there is none.
func (s *Store) FirstLotDate(ctx context.Context) (*decimal.Date, error) {
	return s.oneDate(ctx, firstLotSQL, "reading first lot date")
}

func (s *Store) oneDate(ctx context.Context, query, action string) (*decimal.Date, error) {
	var date sql.NullTime

	if err := s.db.QueryRowContext(ctx, query).Scan(&date); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%s: %w", action, err)
	}

	if !date.Valid {
		return nil, nil //nolint:nilnil // nil date means none yet
	}

	return &date.Time, nil
}
