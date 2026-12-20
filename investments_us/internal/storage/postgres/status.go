package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

const (
	splitMatchTolerance = "0.10"
	splitMatchWindow    = 5

	heldFreshnessSQL = `
SELECT i.id, i.symbol, i.exchange, p.date, ($1::date - p.date) AS age_days
FROM (
    SELECT instrument_id FROM transactions
    WHERE effective_date <= $1::date
    GROUP BY instrument_id
    HAVING SUM(quantity_change) > 0
) held
JOIN instruments i ON i.id = held.instrument_id
LEFT JOIN LATERAL (
    SELECT MAX(date) AS date FROM prices WHERE instrument_id = i.id AND date <= $1::date
) p ON true
ORDER BY i.symbol, i.exchange`

	// Each split's ratio is the share count after it over the count before, from the ledger in order. The price
	// step of a date is the adjusted close factor of the day before over that of the date: the provider restates
	// past adjusted closes by the split factor, so on the effective date the step is the inverse ratio whatever
	// the market did. The match is the closest step within the window, inside the tolerance. $1 is the tolerance
	// as a decimal, $2 the window in price dates either side of the effective date, $3 an instrument to restrict
	// to or null, $4 whether confirmed splits are returned too.
	splitCheckSQL = `
WITH running AS (
    SELECT t.instrument_id, t.event_type, t.quantity_change, t.effective_date,
           SUM(t.quantity_change) OVER (PARTITION BY t.instrument_id ORDER BY t.effective_date, t.executed_at, t.id) AS quantity_after
    FROM transactions t
    WHERE $3::int IS NULL OR t.instrument_id = $3
), splits AS (
    SELECT instrument_id, effective_date, quantity_after / NULLIF(quantity_after - quantity_change, 0) AS ratio
    FROM running
    WHERE event_type = 'SPLIT'
), ranked AS (
    SELECT p.instrument_id, p.date, p.adjusted_close / p.close AS factor,
           ROW_NUMBER() OVER (PARTITION BY p.instrument_id ORDER BY p.date) AS rn
    FROM prices p
    WHERE p.instrument_id IN (SELECT instrument_id FROM splits)
), steps AS (
    SELECT cur.instrument_id, cur.date, cur.rn, prev.factor / cur.factor AS step
    FROM ranked cur
    JOIN ranked prev ON prev.instrument_id = cur.instrument_id AND prev.rn = cur.rn - 1
), anchored AS (
    SELECT s.instrument_id, s.effective_date, s.ratio,
           (SELECT MIN(r.rn) FROM ranked r WHERE r.instrument_id = s.instrument_id AND r.date >= s.effective_date) AS effective_rn
    FROM splits s
), judged AS (
    SELECT a.instrument_id, a.effective_date, a.ratio, a.effective_rn, best.date AS matched_date, best.rn AS matched_rn
    FROM anchored a
    LEFT JOIN LATERAL (
        SELECT st.date, st.rn
        FROM steps st
        WHERE st.instrument_id = a.instrument_id
          AND st.rn BETWEEN a.effective_rn - $2::int AND a.effective_rn + $2::int
          AND ABS(st.step * a.ratio - 1) <= $1::numeric
        ORDER BY ABS(st.step * a.ratio - 1), st.date
        LIMIT 1
    ) best ON a.effective_rn IS NOT NULL
), outcomes AS (
    SELECT j.*,
           CASE WHEN j.ratio IS NULL OR j.effective_rn IS NULL OR j.effective_rn = 1 THEN 'unverified'
                WHEN j.matched_date IS NULL THEN 'no_match'
                WHEN j.matched_rn = j.effective_rn THEN 'confirmed'
                ELSE 'misdated' END AS outcome
    FROM judged j
)
SELECT o.instrument_id, i.symbol, i.exchange, o.effective_date, ROUND(o.ratio, 6)::text, o.outcome,
       CASE WHEN o.outcome = 'misdated' THEN o.matched_date END AS matched_date
FROM outcomes o
JOIN instruments i ON i.id = o.instrument_id
WHERE $4::bool OR o.outcome <> 'confirmed'
ORDER BY i.symbol, i.exchange, o.effective_date`

	// A price date is covered by a completed snapshots run for it or a completed rebuild containing it.
	latestCompletedSnapshotSQL = `
SELECT MAX(p.date)
FROM (SELECT DISTINCT date FROM prices) p
WHERE EXISTS (
    SELECT 1 FROM updates
    WHERE status = 'completed'
      AND ((data_type = 'snapshots' AND date_from = p.date AND date_to = p.date)
        OR (data_type = 'snapshot_rebuild' AND date_from <= p.date AND date_to >= p.date))
)`

	// Unresolved failed or incomplete runs: a snapshot run is superseded by a
	// completed run for its date, a prices run by a later completed prices
	// run, a rebuild by a later completed rebuild covering its range.
	attentionSQL = `
SELECT u.id, u.provider, u.data_type, u.started_at, u.completed_at, u.status, u.records_updated,
       u.error_message, u.date_from, u.date_to, u.reason
FROM updates u
WHERE u.status IN ('failed', 'incomplete')
  AND NOT CASE u.data_type
      WHEN 'snapshots' THEN EXISTS (
          SELECT 1 FROM updates n
          WHERE n.status = 'completed'
            AND ((n.data_type = 'snapshots' AND n.date_from = u.date_from AND n.date_to = u.date_to)
              OR (n.data_type = 'snapshot_rebuild' AND n.date_from <= u.date_from AND n.date_to >= u.date_to)))
      WHEN 'prices' THEN EXISTS (
          SELECT 1 FROM updates n
          WHERE n.status = 'completed' AND n.data_type = 'prices' AND n.started_at > u.started_at)
      WHEN 'snapshot_rebuild' THEN EXISTS (
          SELECT 1 FROM updates n
          WHERE n.status = 'completed' AND n.data_type = 'snapshot_rebuild' AND n.started_at > u.started_at
            AND n.date_from <= u.date_from AND n.date_to >= u.date_to)
      ELSE false
  END
ORDER BY u.started_at DESC, u.id DESC
LIMIT $1`
)

// GetStatus aggregates price freshness of held instruments, snapshot coverage
// and unresolved failed runs into a health view.
func (s *Store) GetStatus(ctx context.Context) (domain.Status, error) {
	today := s.referenceDate(nil)
	status := domain.Status{Date: today}

	instruments, err := s.heldInstrumentStatus(ctx, today)
	if err != nil {
		return domain.Status{}, err
	}

	status.Instruments = instruments

	if status.LatestPriceDate, err = s.latestSessionDate(ctx); err != nil {
		return domain.Status{}, err
	}

	var latestSnapshot sql.NullTime
	if err := s.db.GetContext(ctx, &latestSnapshot, latestCompletedSnapshotSQL); err != nil {
		return domain.Status{}, fmt.Errorf("reading latest completed snapshot: %w", err)
	}

	if latestSnapshot.Valid {
		status.LatestSnapshotDate = &latestSnapshot.Time
	}

	if status.LatestPriceDate != nil {
		var done bool
		if err := s.db.GetContext(ctx, &done, completedDateSQL, *status.LatestPriceDate); err != nil {
			return domain.Status{}, fmt.Errorf("checking latest snapshot: %w", err)
		}

		status.SnapshotMissing = !done
	}

	if status.Splits, err = s.splitChecks(ctx, nil, false); err != nil {
		return domain.Status{}, err
	}

	if status.NeedsAttention, err = s.queryUpdates(ctx, attentionSQL, domain.UpdateFilter{}.ResolvedLimit()); err != nil {
		return domain.Status{}, err
	}

	if status.GivenUpEvents, err = s.outbox.GivenUp(ctx, domain.UpdateFilter{}.ResolvedLimit()); err != nil {
		return domain.Status{}, err
	}

	if status.ExpiredEvents, err = s.outbox.Expired(ctx, domain.UpdateFilter{}.ResolvedLimit()); err != nil {
		return domain.Status{}, err
	}

	status.Summarize()

	return status, nil
}

func (s *Store) heldInstrumentStatus(ctx context.Context, today domain.Date) ([]domain.InstrumentStatus, error) {
	rows, err := s.db.QueryxContext(ctx, heldFreshnessSQL, today)
	if err != nil {
		return nil, fmt.Errorf("reading held instruments: %w", err)
	}
	defer func() { _ = rows.Close() }()

	instruments := []domain.InstrumentStatus{}

	for rows.Next() {
		var (
			instrument domain.InstrumentStatus
			priceDate  sql.NullTime
			ageDays    sql.NullInt64
		)

		if err := rows.Scan(&instrument.InstrumentID, &instrument.Symbol, &instrument.Exchange, &priceDate, &ageDays); err != nil {
			return nil, fmt.Errorf("scanning held instrument: %w", err)
		}

		instrument.PriceIssue, instrument.LatestPriceDate = s.priceIssue(priceDate, ageDays)
		instruments = append(instruments, instrument)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading held instruments: %w", err)
	}

	return instruments, nil
}

// splitChecks judges the recorded splits of one instrument, or of all when instrumentID is nil, and leaves out the
// confirmed ones unless withConfirmed.
func (s *Store) splitChecks(ctx context.Context, instrumentID *int, withConfirmed bool) ([]domain.SplitCheck, error) {
	rows, err := s.db.QueryxContext(ctx, splitCheckSQL, splitMatchTolerance, splitMatchWindow, instrumentID, withConfirmed)
	if err != nil {
		return nil, fmt.Errorf("checking splits against prices: %w", err)
	}
	defer func() { _ = rows.Close() }()

	checks := []domain.SplitCheck{}

	for rows.Next() {
		var (
			check   domain.SplitCheck
			ratio   sql.NullString
			matched sql.NullTime
		)

		if err := rows.Scan(&check.InstrumentID, &check.Symbol, &check.Exchange, &check.EffectiveDate, &ratio, &check.Outcome, &matched); err != nil {
			return nil, fmt.Errorf("scanning split check: %w", err)
		}

		check.Ratio = domain.Decimal(ratio.String)

		if matched.Valid {
			check.MatchedDate = &matched.Time
		}

		checks = append(checks, check)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("checking splits against prices: %w", err)
	}

	return checks, nil
}
