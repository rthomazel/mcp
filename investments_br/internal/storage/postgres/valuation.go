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
SELECT i.id, i.class, i.valuation_method, i.tax_category, i.tax_basis, min(o.effective_date)
FROM instruments i
JOIN lots l ON l.instrument_id = i.id
JOIN transactions o ON o.id = l.opening_transaction_id
WHERE o.effective_date <= $1 AND ($2::int IS NULL OR i.id = $2)
GROUP BY i.id
ORDER BY i.name, i.id`

	// markedSQL values the marked holdings: the units on the date times the latest price on or before it.
	markedSQL = `
SELECT i.id, held.units::text, p.date, (held.units * p.price)::text, p.carried_forward, p.price::text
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

	// lotsSQL reads the lots of the accrual holdings: what each was opened with, the terms it grows
	// under and the date it is valued to, the due date when earlier than the date asked.
	lotsSQL = `
SELECT l.id, l.instrument_id, o.effective_date, abs(o.cash_amount)::text, t.index_name, t.index_percent::text,
       COALESCE(l.yield_at_purchase, t.spread_rate)::text, LEAST($1::date, COALESCE(t.maturity_date, $1::date)),
       i.class = 'LIABILITY'
FROM lots l
JOIN transactions o ON o.id = l.opening_transaction_id
JOIN instruments i ON i.id = l.instrument_id
JOIN accrual_terms t ON t.instrument_id = i.id
WHERE i.valuation_method = 'ACCRUAL' AND o.effective_date <= $1 AND ($2::int IS NULL OR i.id = $2)
ORDER BY l.instrument_id, l.id`

	// flowsSQL reads the money paid out of the accrual holdings: amortizations, redemptions,
	// repayments and coupons, each with its lot. A coupon without a lot goes to the only lot open
	// at its date; one that cannot be placed comes back with no lot, counted, not guessed.
	flowsSQL = `
SELECT x.instrument_id, x.event_type, x.effective_date, abs(x.cash_amount)::text,
       COALESCE(x.lot_id, CASE WHEN x.event_type = 'COUPON' THEN (
           SELECT min(l2.id) FROM lots l2 JOIN transactions o2 ON o2.id = l2.opening_transaction_id
           WHERE l2.instrument_id = x.instrument_id AND o2.effective_date <= x.effective_date
           HAVING count(*) = 1) END)
FROM transactions x
JOIN instruments i ON i.id = x.instrument_id
WHERE i.valuation_method = 'ACCRUAL' AND x.effective_date <= $1 AND ($2::int IS NULL OR i.id = $2)
  AND x.event_type IN ('AMORTIZATION', 'REDEMPTION', 'REPAYMENT', 'COUPON')
ORDER BY x.instrument_id, x.effective_date, x.id`

	// daysSQL and ratesSQL read the curve of a window: its business days, and the figures of an index
	// from the month before the window's first month, which is as far back as IPCA reaches.
	daysSQL  = `SELECT date FROM business_days WHERE date >= $1 AND date < $2 ORDER BY date`
	ratesSQL = `SELECT date, value::text FROM index_rates WHERE index_name = $1 AND date >= $2 AND date <= $3`

	upsertReportSQL = `
INSERT INTO reported_values (instrument_id, as_of, gross_value, market_value, notes)
VALUES ($1, $2, $3::numeric, NULLIF($4, '')::numeric, NULLIF($5, ''))
ON CONFLICT (instrument_id, as_of) DO UPDATE
SET gross_value = EXCLUDED.gross_value, market_value = EXCLUDED.market_value,
    notes = EXCLUDED.notes, entered_at = now()`
)

// held is a holding to value.
type held struct {
	id          int
	class       string
	method      string
	taxCategory string
	taxBasis    string
	first       time.Time
}

type markedRow struct {
	units     string
	priceDate sql.NullTime
	value     sql.NullString
	carried   sql.NullBool
	price     sql.NullString
}

type reportedRow struct {
	date   time.Time
	gross  string
	market sql.NullString
}

// GetValuations values every holding opened on or before date, ordered by name then id.
func (s *Store) GetValuations(ctx context.Context, date decimal.Date, filter domain.ValuationFilter) ([]domain.Valuation, error) {
	if date.IsZero() {
		return nil, fmt.Errorf("%w: as of date is required", domain.ErrInvalidInput)
	}

	holdings, err := s.heldOn(ctx, date, filter)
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

	if err := s.EnsureCalendar(ctx, earliest, date); err != nil {
		return nil, err
	}

	books, err := s.readBooks(ctx, date, filter)
	if err != nil {
		return nil, err
	}

	for _, holding := range holdings {
		valuation := domain.Valuation{InstrumentID: holding.id, Class: holding.class, Method: holding.method, Date: date}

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

		if err := s.applyTax(&valuation, holding, books); err != nil {
			return nil, err
		}

		valuations = append(valuations, valuation)
	}

	return valuations, nil
}

func (s *Store) heldOn(ctx context.Context, date decimal.Date, filter domain.ValuationFilter) ([]held, error) {
	rows, err := s.db.QueryxContext(ctx, heldSQL, date, filter.InstrumentID)
	if err != nil {
		return nil, fmt.Errorf("listing holdings: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var holdings []held

	for rows.Next() {
		var holding held
		if err := rows.Scan(&holding.id, &holding.class, &holding.method, &holding.taxCategory, &holding.taxBasis, &holding.first); err != nil {
			return nil, fmt.Errorf("scanning holding: %w", err)
		}

		holdings = append(holdings, holding)
	}

	return holdings, rows.Err()
}

// books are the source values of every holding on the date, by instrument id.
type books struct {
	date     time.Time
	marked   map[int]markedRow
	reported map[int]reportedRow
	accrual  map[int]accrualRow
	lots     map[int][]lotRow
	filter   domain.ValuationFilter
}

func (s *Store) readBooks(ctx context.Context, date time.Time, filter domain.ValuationFilter) (books, error) {
	result := books{date: date, filter: filter, marked: map[int]markedRow{}, reported: map[int]reportedRow{}}

	rows, err := s.db.QueryxContext(ctx, markedSQL, date, filter.InstrumentID)
	if err != nil {
		return result, fmt.Errorf("valuing marked holdings: %w", err)
	}

	for rows.Next() {
		var (
			id  int
			row markedRow
		)

		if err := rows.Scan(&id, &row.units, &row.priceDate, &row.value, &row.carried, &row.price); err != nil {
			_ = rows.Close()

			return result, fmt.Errorf("scanning marked value: %w", err)
		}

		result.marked[id] = row
	}

	_ = rows.Close()

	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("valuing marked holdings: %w", err)
	}

	if result.reported, err = s.reportedOn(ctx, date, filter.InstrumentID); err != nil {
		return result, err
	}

	if result.accrual, err = s.accrualOn(ctx, date, filter.InstrumentID); err != nil {
		return result, err
	}

	result.lots, err = s.lotsOn(ctx, date, filter.InstrumentID)

	return result, err
}

func (s *Store) reportedOn(ctx context.Context, date time.Time, instrumentID *int) (map[int]reportedRow, error) {
	rows, err := s.db.QueryxContext(ctx, reportedSQL, date, instrumentID)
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

		if err := rows.Scan(&id, &row.date, &row.gross, &row.market); err != nil {
			return nil, fmt.Errorf("scanning reported value: %w", err)
		}

		reported[id] = row
	}

	return reported, rows.Err()
}

func (s *Store) valueMarked(valuation *domain.Valuation, row markedRow) {
	valuation.Units = decimal.Decimal(row.units)

	if row.units == "0" {
		valuation.GrossValue = "0"
		valuation.ValueDate = valuation.Date

		return
	}

	if !row.priceDate.Valid {
		valuation.Incomplete = append(valuation.Incomplete, "no price on or before the date")

		return
	}

	valuation.GrossValue = decimal.Decimal(row.value.String)
	valuation.ValueDate = row.priceDate.Time
	valuation.CarriedForward = row.priceDate.Time.Before(valuation.Date) || row.carried.Bool

	if age := ageDays(valuation.Date, row.priceDate.Time); age > s.settings.StalePriceDays {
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
	valuation.ValueDate = row.date
	valuation.CarriedForward = row.date.Before(valuation.Date)

	if age := ageDays(valuation.Date, row.date); age > s.settings.StaleReportDays {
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

	computed, err := s.accrualOn(ctx, report.date, &instrumentID)
	if err != nil {
		return err
	}

	if at, found := computed[instrumentID]; found {
		valuation.CurveCheck = &domain.CurveCheck{Date: report.date, Computed: decimal.Decimal(at.gross), Reported: decimal.Decimal(report.gross)}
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

	if _, err := s.db.ExecContext(ctx, upsertReportSQL, report.InstrumentID, report.Date, report.GrossValue,
		report.MarketValue, report.Notes); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: id %d", domain.ErrInstrumentNotFound, report.InstrumentID)
		}

		return fmt.Errorf("recording reported value: %w", err)
	}

	slog.InfoContext(ctx, "reported value recorded", "instrument_id", report.InstrumentID, "as_of", report.Date.Format(time.DateOnly))

	return nil
}

func ageDays(date, valueDate time.Time) int {
	return int(date.Sub(valueDate).Hours() / 24)
}

func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}

	return a
}
