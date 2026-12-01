package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	// heldSQL lists the holdings with a lot opened on or before the date, and the first of those dates.
	heldSQL = `
SELECT i.id, i.class, i.valuation_method, min(o.effective_date)
FROM instruments i
JOIN lots l ON l.instrument_id = i.id
JOIN transactions o ON o.id = l.opening_transaction_id
WHERE o.effective_date <= $1 AND ($2::int IS NULL OR i.id = $2)
GROUP BY i.id
ORDER BY i.name, i.id`

	// markedSQL values the marked holdings: the units on the date times the latest price on or before it.
	markedSQL = `
SELECT i.id, held.units::text, p.date, (held.units * p.price)::text, p.carried_forward
FROM instruments i
CROSS JOIN LATERAL (
	SELECT COALESCE(sum(t.quantity_change), 0) AS units
	FROM transactions t WHERE t.instrument_id = i.id AND t.effective_date <= $1
) held
LEFT JOIN LATERAL (
	SELECT date, price, carried_forward FROM prices
	WHERE instrument_id = i.id AND date <= $1 ORDER BY date DESC LIMIT 1
) p ON true
WHERE i.valuation_method = 'MARKED' AND ($2::int IS NULL OR i.id = $2)`

	// reportedSQL reads the latest report on or before the date; the sign makes a liability negative.
	reportedSQL = `
SELECT i.id, r.as_of, (r.gross_value * s.sign)::text, (r.market_value * s.sign)::text
FROM instruments i
CROSS JOIN LATERAL (SELECT CASE WHEN i.class = 'LIABILITY' THEN -1 ELSE 1 END AS sign) s
JOIN LATERAL (
	SELECT as_of, gross_value, market_value FROM reported_values
	WHERE instrument_id = i.id AND as_of <= $1 ORDER BY as_of DESC LIMIT 1
) r ON true
WHERE ($2::int IS NULL OR i.id = $2)`

	// accrualSQL values the accrual holdings lot by lot: the principal grown over the business days
	// from the opening date to the date (or the due date when earlier), less each amortization,
	// redemption, repayment and coupon grown from its date. A coupon without a lot goes to the only
	// lot open at its date; one that cannot be placed is counted, not guessed.
	accrualSQL = `
WITH scope AS (
	SELECT l.id AS lot_id, l.instrument_id, o.effective_date AS start_date, abs(o.cash_amount) AS principal,
	       t.index_name, t.index_percent, COALESCE(l.yield_at_purchase, t.spread_rate) AS spread,
	       LEAST($1::date, COALESCE(t.maturity_date, $1::date)) AS end_date,
	       CASE WHEN i.class = 'LIABILITY' THEN -1 ELSE 1 END AS sign
	FROM lots l
	JOIN transactions o ON o.id = l.opening_transaction_id
	JOIN instruments i ON i.id = l.instrument_id
	JOIN accrual_terms t ON t.instrument_id = i.id
	WHERE i.valuation_method = 'ACCRUAL' AND o.effective_date <= $1 AND ($2::int IS NULL OR i.id = $2)
), valued AS (
	SELECT s.*,
	       (s.principal * accrual_growth(s.index_name, s.index_percent, s.spread, s.start_date, s.end_date)
	        - COALESCE((
	            SELECT sum(abs(x.cash_amount) * accrual_growth(s.index_name, s.index_percent, s.spread, x.effective_date, s.end_date))
	            FROM transactions x
	            WHERE x.instrument_id = s.instrument_id AND x.effective_date <= $1
	              AND x.event_type IN ('AMORTIZATION', 'REDEMPTION', 'REPAYMENT', 'COUPON')
	              AND (x.lot_id = s.lot_id
	                   OR (x.lot_id IS NULL AND x.event_type = 'COUPON' AND x.effective_date >= s.start_date
	                       AND (SELECT count(*) FROM lots l2 JOIN transactions o2 ON o2.id = l2.opening_transaction_id
	                            WHERE l2.instrument_id = s.instrument_id AND o2.effective_date <= x.effective_date) = 1))
	        ), 0)) * s.sign AS lot_value,
	       accrual_gaps(s.index_name, s.start_date, s.end_date) AS gaps,
	       COALESCE((SELECT max(b.date) FROM business_days b WHERE b.date >= s.start_date AND b.date < s.end_date), s.start_date) AS value_date
	FROM scope s
)
SELECT v.instrument_id, sum(v.lot_value)::text, sum(v.gaps)::int, max(v.value_date),
       (SELECT count(*) FROM transactions c
         WHERE c.instrument_id = v.instrument_id AND c.event_type = 'COUPON' AND c.lot_id IS NULL AND c.effective_date <= $1
           AND (SELECT count(*) FROM lots l3 JOIN transactions o3 ON o3.id = l3.opening_transaction_id
                WHERE l3.instrument_id = v.instrument_id AND o3.effective_date <= c.effective_date) <> 1)::int
FROM valued v
GROUP BY v.instrument_id`

	upsertReportSQL = `
INSERT INTO reported_values (instrument_id, as_of, gross_value, market_value, notes)
VALUES ($1, $2, $3::numeric, NULLIF($4, '')::numeric, NULLIF($5, ''))
ON CONFLICT (instrument_id, as_of) DO UPDATE
SET gross_value = EXCLUDED.gross_value, market_value = EXCLUDED.market_value,
    notes = EXCLUDED.notes, entered_at = now()`
)

// held is a holding to value.
type held struct {
	id     int
	class  string
	method string
	first  time.Time
}

type markedRow struct {
	units     string
	priceDate sql.NullTime
	value     sql.NullString
	carried   sql.NullBool
}

type reportedRow struct {
	asOf   time.Time
	gross  string
	market sql.NullString
}

type accrualRow struct {
	gross      string
	gaps       int
	valueDate  time.Time
	unresolved int
}

// GetValuations values every holding opened on or before asOf, ordered by name then id.
func (s *Store) GetValuations(ctx context.Context, asOf decimal.Date, filter domain.ValuationFilter) ([]domain.Valuation, error) {
	if asOf.IsZero() {
		return nil, fmt.Errorf("%w: as of date is required", domain.ErrInvalidInput)
	}

	holdings, err := s.heldOn(ctx, asOf, filter)
	if err != nil {
		return nil, err
	}

	valuations := []domain.Valuation{}
	if len(holdings) == 0 {
		return valuations, nil
	}

	earliest := holdings[0].first
	for _, holding := range holdings {
		earliest = minTime(earliest, holding.first)
	}

	if err := s.EnsureCalendar(ctx, earliest, asOf); err != nil {
		return nil, err
	}

	books, err := s.readBooks(ctx, asOf, filter)
	if err != nil {
		return nil, err
	}

	for _, holding := range holdings {
		valuation := domain.Valuation{InstrumentID: holding.id, Class: holding.class, Method: holding.method, AsOf: asOf}

		switch holding.method {
		case domain.MethodMarked:
			s.valueMarked(&valuation, books.marked[holding.id])
		case domain.MethodManual:
			s.valueManual(&valuation, books.reported, holding.id)
		case domain.MethodAccrual:
			if err := s.valueAccrual(ctx, &valuation, books); err != nil {
				return nil, err
			}
		}

		valuations = append(valuations, valuation)
	}

	return valuations, nil
}

func (s *Store) heldOn(ctx context.Context, asOf decimal.Date, filter domain.ValuationFilter) ([]held, error) {
	rows, err := s.db.QueryxContext(ctx, heldSQL, asOf, filter.InstrumentID)
	if err != nil {
		return nil, fmt.Errorf("listing holdings: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var holdings []held

	for rows.Next() {
		var holding held
		if err := rows.Scan(&holding.id, &holding.class, &holding.method, &holding.first); err != nil {
			return nil, fmt.Errorf("scanning holding: %w", err)
		}

		holdings = append(holdings, holding)
	}

	return holdings, rows.Err()
}

// books are the source values of every holding on the date, by instrument id.
type books struct {
	asOf     time.Time
	marked   map[int]markedRow
	reported map[int]reportedRow
	accrual  map[int]accrualRow
	filter   domain.ValuationFilter
}

func (s *Store) readBooks(ctx context.Context, asOf time.Time, filter domain.ValuationFilter) (books, error) {
	result := books{asOf: asOf, filter: filter, marked: map[int]markedRow{}, reported: map[int]reportedRow{}}

	rows, err := s.db.QueryxContext(ctx, markedSQL, asOf, filter.InstrumentID)
	if err != nil {
		return result, fmt.Errorf("valuing marked holdings: %w", err)
	}

	for rows.Next() {
		var (
			id  int
			row markedRow
		)

		if err := rows.Scan(&id, &row.units, &row.priceDate, &row.value, &row.carried); err != nil {
			_ = rows.Close()

			return result, fmt.Errorf("scanning marked value: %w", err)
		}

		result.marked[id] = row
	}

	_ = rows.Close()

	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("valuing marked holdings: %w", err)
	}

	if result.reported, err = s.reportedOn(ctx, asOf, filter.InstrumentID); err != nil {
		return result, err
	}

	result.accrual, err = s.accrualOn(ctx, asOf, filter.InstrumentID)

	return result, err
}

func (s *Store) reportedOn(ctx context.Context, asOf time.Time, instrumentID *int) (map[int]reportedRow, error) {
	rows, err := s.db.QueryxContext(ctx, reportedSQL, asOf, instrumentID)
	if err != nil {
		return nil, fmt.Errorf("reading reported values: %w", err)
	}
	defer func() { _ = rows.Close() }()

	reported := map[int]reportedRow{}

	for rows.Next() {
		var (
			id  int
			row reportedRow
		)

		if err := rows.Scan(&id, &row.asOf, &row.gross, &row.market); err != nil {
			return nil, fmt.Errorf("scanning reported value: %w", err)
		}

		reported[id] = row
	}

	return reported, rows.Err()
}

func (s *Store) accrualOn(ctx context.Context, asOf time.Time, instrumentID *int) (map[int]accrualRow, error) {
	rows, err := s.db.QueryxContext(ctx, accrualSQL, asOf, instrumentID)
	if err != nil {
		return nil, fmt.Errorf("valuing accrual holdings: %w", err)
	}
	defer func() { _ = rows.Close() }()

	accrual := map[int]accrualRow{}

	for rows.Next() {
		var (
			id  int
			row accrualRow
		)

		if err := rows.Scan(&id, &row.gross, &row.gaps, &row.valueDate, &row.unresolved); err != nil {
			return nil, fmt.Errorf("scanning accrual value: %w", err)
		}

		accrual[id] = row
	}

	return accrual, rows.Err()
}

func (s *Store) valueMarked(valuation *domain.Valuation, row markedRow) {
	valuation.Units = decimal.Decimal(row.units)

	if row.units == "0" {
		valuation.GrossValue = "0"
		valuation.ValueDate = valuation.AsOf

		return
	}

	if !row.priceDate.Valid {
		valuation.Incomplete = append(valuation.Incomplete, "no price on or before the date")

		return
	}

	valuation.GrossValue = decimal.Decimal(row.value.String)
	valuation.ValueDate = row.priceDate.Time
	valuation.CarriedForward = row.priceDate.Time.Before(valuation.AsOf) || row.carried.Bool

	if age := ageDays(valuation.AsOf, row.priceDate.Time); age > s.settings.StalePriceDays {
		valuation.Incomplete = append(valuation.Incomplete, fmt.Sprintf("the price is %d days old", age))
	}
}

func (s *Store) valueManual(valuation *domain.Valuation, reported map[int]reportedRow, id int) {
	row, ok := reported[id]
	if !ok {
		valuation.Incomplete = append(valuation.Incomplete, "no reported value on or before the date")

		return
	}

	valuation.GrossValue = decimal.Decimal(row.gross)
	valuation.MarketValue = decimal.Decimal(row.market.String)
	valuation.ValueDate = row.asOf
	valuation.CarriedForward = row.asOf.Before(valuation.AsOf)

	if age := ageDays(valuation.AsOf, row.asOf); age > s.settings.StaleReportDays {
		valuation.Incomplete = append(valuation.Incomplete, fmt.Sprintf("the reported value is %d days old", age))
	}
}

func (s *Store) valueAccrual(ctx context.Context, valuation *domain.Valuation, all books) error {
	row, ok := all.accrual[valuation.InstrumentID]
	if !ok {
		valuation.Incomplete = append(valuation.Incomplete, "no contract terms to accrue from")

		return nil
	}

	valuation.GrossValue = decimal.Decimal(row.gross)
	valuation.ValueDate = row.valueDate

	if row.gaps > 0 {
		valuation.Incomplete = append(valuation.Incomplete, fmt.Sprintf("%d rates are missing", row.gaps))
	}

	if row.unresolved > 0 {
		valuation.Incomplete = append(valuation.Incomplete,
			fmt.Sprintf("%d coupons name no lot and the holding has several", row.unresolved))
	}

	report, ok := all.reported[valuation.InstrumentID]
	if !ok {
		return nil
	}

	valuation.MarketValue = decimal.Decimal(report.market.String)

	// the curve the terms give on the day of the report, beside the figure the operator reported
	instrumentID := valuation.InstrumentID

	computed, err := s.accrualOn(ctx, report.asOf, &instrumentID)
	if err != nil {
		return err
	}

	if at, found := computed[instrumentID]; found {
		valuation.CurveCheck = &domain.CurveCheck{AsOf: report.asOf, Computed: decimal.Decimal(at.gross), Reported: decimal.Decimal(report.gross)}
	}

	return nil
}

// RecordReportedValue validates and stores a reported value, replacing the one for the same holding and date.
func (s *Store) RecordReportedValue(ctx context.Context, report domain.ReportedValue) error {
	report = report.Normalize()
	if err := report.Validate(); err != nil {
		return err
	}

	instrument, err := s.GetInstrument(ctx, report.InstrumentID)
	if err != nil {
		return err
	}

	if err := report.ValidateFor(instrument); err != nil {
		return err
	}

	if _, err := s.db.ExecContext(ctx, upsertReportSQL, report.InstrumentID, report.AsOf, report.GrossValue,
		report.MarketValue, report.Notes); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: id %d", domain.ErrInstrumentNotFound, report.InstrumentID)
		}

		return fmt.Errorf("recording reported value: %w", err)
	}

	slog.InfoContext(ctx, "reported value recorded", "instrument_id", report.InstrumentID, "as_of", report.AsOf.Format(time.DateOnly))

	return nil
}

func ageDays(asOf, valueDate time.Time) int {
	return int(asOf.Sub(valueDate).Hours() / 24)
}

func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}

	return a
}
