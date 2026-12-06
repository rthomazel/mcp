package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

// accrualRow is the value of an accrual holding on a date, summed over its lots.
type accrualRow struct {
	gross      decimal.Decimal
	gaps       int
	valueDate  time.Time
	unresolved int
	lots       []lotValue
}

// lotValue is the value of one lot of an accrual holding, and whether it has paid anything out.
type lotValue struct {
	id        int64
	openedOn  time.Time
	principal decimal.Decimal
	gross     decimal.Decimal
	// grown is the principal grown to the date before anything paid out of it, what the lot would be worth untouched.
	grown   decimal.Decimal
	paidOut bool
}

type accrualLot struct {
	id, instrumentID int
	start, end       time.Time
	principal        decimal.Decimal
	index, percent   string
	spread           decimal.Decimal
	liability        bool
}

type accrualFlow struct {
	date   time.Time
	amount decimal.Decimal
}

// accrualOn values the accrual holdings on a date lot by lot: the principal grown from the opening
// date to the date (or the due date when earlier), less each amortization, redemption, repayment
// and coupon grown from its date. The growth is worked out in Go, from the curve the database holds.
func (s *Store) accrualOn(ctx context.Context, date time.Time, instrumentID *int) (map[int]accrualRow, error) {
	lots, err := s.accrualLots(ctx, date, instrumentID)
	if err != nil {
		return nil, err
	}

	flows, unresolved, err := s.accrualFlows(ctx, date, instrumentID)
	if err != nil {
		return nil, err
	}

	curves := map[int]domain.Curve{}
	rows := map[int]accrualRow{}

	for _, lot := range lots {
		curve, ok := curves[lot.instrumentID]
		if !ok {
			if curve, err = s.curveFor(ctx, lots, lot); err != nil {
				return nil, err
			}

			curves[lot.instrumentID] = curve
		}

		value, grown, gaps, err := valueLot(curve, lot, flows[lot.id])
		if err != nil {
			return nil, fmt.Errorf("valuing lot %d: %w", lot.id, err)
		}

		row := rows[lot.instrumentID]
		if row.gross == "" {
			row.gross = "0"
		}

		sum, err := addAmounts(row.gross, value)
		if err != nil {
			return nil, err
		}

		row.lots = append(row.lots, lotValue{id: int64(lot.id), openedOn: lot.start, principal: lot.principal, gross: value, grown: grown, paidOut: len(flows[lot.id]) > 0})
		row.gross, row.gaps = sum, row.gaps+gaps
		row.valueDate = laterOf(row.valueDate, lastDay(curve, lot.start, lot.end))
		row.unresolved = unresolved[lot.instrumentID]
		rows[lot.instrumentID] = row
	}

	return rows, nil
}

// valueLot is the principal grown to the end, less every flow out of the lot grown from its date, then the
// principal grown with nothing taken out, and the number of rates the growth of the lot itself lacked. A liability
// is negative.
func valueLot(curve domain.Curve, lot accrualLot, flows []accrualFlow) (decimal.Decimal, decimal.Decimal, int, error) {
	growth, gaps, err := curve.Growth(lot.spread, lot.start, lot.end)
	if err != nil {
		return "", "", 0, err
	}

	principal, err := domain.NewAmount(lot.principal)
	if err != nil {
		return "", "", 0, err
	}

	total, err := principal.Times(growth)
	if err != nil {
		return "", "", 0, err
	}

	grown := total

	for _, flow := range flows {
		factor, _, err := curve.Growth(lot.spread, flow.date, lot.end)
		if err != nil {
			return "", "", 0, err
		}

		amount, err := domain.NewAmount(flow.amount)
		if err != nil {
			return "", "", 0, err
		}

		out, err := amount.Times(factor)
		if err != nil {
			return "", "", 0, err
		}

		total = total.Minus(out)
	}

	if lot.liability {
		total = total.Negated()
	}

	return total.Text(), grown.Text(), gaps, nil
}

func (s *Store) accrualLots(ctx context.Context, date time.Time, instrumentID *int) ([]accrualLot, error) {
	rows, err := s.db.QueryxContext(ctx, lotsSQL, date, instrumentID)
	if err != nil {
		return nil, fmt.Errorf("reading accrual lots: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var lots []accrualLot

	for rows.Next() {
		var lot accrualLot
		if err := rows.Scan(&lot.id, &lot.instrumentID, &lot.start, &lot.principal, &lot.index, &lot.percent,
			&lot.spread, &lot.end, &lot.liability); err != nil {
			return nil, fmt.Errorf("scanning accrual lot: %w", err)
		}

		lots = append(lots, lot)
	}

	return lots, rows.Err()
}

// accrualFlows returns the flows by lot, and the coupons that name no lot and fit none, by instrument.
func (s *Store) accrualFlows(ctx context.Context, date time.Time, instrumentID *int) (map[int][]accrualFlow, map[int]int, error) {
	rows, err := s.db.QueryxContext(ctx, flowsSQL, date, instrumentID)
	if err != nil {
		return nil, nil, fmt.Errorf("reading accrual flows: %w", err)
	}
	defer func() { _ = rows.Close() }()

	flows, unresolved := map[int][]accrualFlow{}, map[int]int{}

	for rows.Next() {
		var (
			instrument int
			event      string
			flow       accrualFlow
			lotID      *int
		)

		if err := rows.Scan(&instrument, &event, &flow.date, &flow.amount, &lotID); err != nil {
			return nil, nil, fmt.Errorf("scanning accrual flow: %w", err)
		}

		switch {
		case lotID != nil:
			flows[*lotID] = append(flows[*lotID], flow)
		case event == domain.EventCoupon:
			unresolved[instrument]++
		}
	}

	return flows, unresolved, rows.Err()
}

// curveFor loads the business days and the index figures that cover every lot of the instrument.
func (s *Store) curveFor(ctx context.Context, lots []accrualLot, of accrualLot) (domain.Curve, error) {
	from, to := of.start, of.end

	for _, lot := range lots {
		if lot.instrumentID == of.instrumentID {
			from, to = earlierOf(from, lot.start), laterOf(to, lot.end)
		}
	}

	return s.loadCurve(ctx, of.index, decimal.Decimal(of.percent), from, to)
}

// loadCurve reads the business days from the first date to the last and the rates of the index they need.
func (s *Store) loadCurve(ctx context.Context, index string, percent decimal.Decimal, from, to time.Time) (domain.Curve, error) {
	curve := domain.Curve{Index: index, Percent: percent, Rates: map[time.Time]decimal.Decimal{}, StaleDays: s.settings.StaleRateDays}

	days, err := s.db.QueryxContext(ctx, daysSQL, from, to)
	if err != nil {
		return curve, fmt.Errorf("reading business days: %w", err)
	}

	for days.Next() {
		var day time.Time
		if err := days.Scan(&day); err != nil {
			_ = days.Close()

			return curve, fmt.Errorf("scanning business day: %w", err)
		}

		curve.Days = append(curve.Days, day)
	}

	_ = days.Close()

	if err := days.Err(); err != nil {
		return curve, fmt.Errorf("reading business days: %w", err)
	}

	// IPCA starts the month before the first month of the window
	reach := time.Date(from.Year(), from.Month()-1, 1, 0, 0, 0, 0, time.UTC)

	rates, err := s.db.QueryxContext(ctx, ratesSQL, index, reach, to)
	if err != nil {
		return curve, fmt.Errorf("reading %s rates: %w", index, err)
	}
	defer func() { _ = rates.Close() }()

	for rates.Next() {
		var (
			date  time.Time
			value decimal.Decimal
		)

		if err := rates.Scan(&date, &value); err != nil {
			return curve, fmt.Errorf("scanning rate: %w", err)
		}

		curve.Rates[date] = value
	}

	return curve, rates.Err()
}

// lastDay is the last business day of [from, to) the value rests on, the opening date when none. For a daily index
// it is the last day with a rate, so days not yet published are not claimed.
func lastDay(curve domain.Curve, from, to time.Time) time.Time {
	last := from
	daily := curve.Index == domain.IndexCDI || curve.Index == domain.IndexSelic

	for _, day := range curve.Days {
		if !day.Before(from) && day.Before(to) && day.After(last) {
			if _, ok := curve.Rates[day]; daily && !ok {
				continue
			}

			last = day
		}
	}

	return last
}

func addAmounts(a, b decimal.Decimal) (decimal.Decimal, error) {
	left, err := domain.NewAmount(a)
	if err != nil {
		return "", err
	}

	right, err := domain.NewAmount(b)
	if err != nil {
		return "", err
	}

	return left.Plus(right).Text(), nil
}

func earlierOf(a, b time.Time) time.Time { return minTime(a, b) }

func laterOf(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}

	return a
}
