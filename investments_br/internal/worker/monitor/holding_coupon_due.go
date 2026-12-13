package monitor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
)

const (
	graceKey     = "grace"
	toleranceKey = "tolerance"
)

// HoldingCouponDue watches scheduled coupons that were not recorded.
type HoldingCouponDue struct {
	valuations  domain.ValuationStore
	instruments domain.InstrumentStore
	ledger      domain.LedgerStore
	events      domain.EventStore
	fx          FX
	today       Today
}

type couponSettings struct {
	grace, lookback, tolerance duration.Duration
	selection                  Selection
}

// NewHoldingCouponDue builds the monitor.
func NewHoldingCouponDue(valuations domain.ValuationStore, instruments domain.InstrumentStore, ledger domain.LedgerStore,
	events domain.EventStore, fx FX, today Today,
) *HoldingCouponDue {
	return &HoldingCouponDue{valuations: valuations, instruments: instruments, ledger: ledger, events: events, fx: fx, today: today}
}

// Name is the event type the monitor records without its notification prefix.
func (m *HoldingCouponDue) Name() string {
	return strings.TrimPrefix(domain.Events.HoldingCouponDue, domain.NotificationPrefix)
}

// ValidateParams accepts the grace, look-back, tolerance and instruments, and rejects any other setting.
func (m *HoldingCouponDue) ValidateParams(params Params) error {
	_, err := couponSettingsFrom(params)

	return err
}

// Run records one event for every scheduled coupon date inside the look-back that no coupon entry covers, once.
func (m *HoldingCouponDue) Run(ctx context.Context, params Params) error {
	settings, err := couponSettingsFrom(params)
	if err != nil {
		return err
	}

	today := m.today()
	newest, oldest := settings.grace.Before(today), settings.lookback.Before(today)

	registered, err := termsByID(ctx, m.instruments)
	if err != nil {
		return err
	}

	rate := m.fx.Rate(ctx, today)

	var failures []error

	for _, instrument := range registered {
		if !settings.selection.Has(instrument.ID) || instrument.Terms == nil {
			continue
		}

		for _, due := range domain.CouponDates(*instrument.Terms, oldest, newest) {
			if err := m.judge(ctx, settings, instrument, due, today, rate); err != nil {
				failures = append(failures, fmt.Errorf("instrument %d, %s: %w", instrument.ID, due.Format(time.DateOnly), err))
			}
		}
	}

	return errors.Join(failures...)
}

// judge records the event of one scheduled date that the holding was held on and no coupon covers.
func (m *HoldingCouponDue) judge(ctx context.Context, settings couponSettings, instrument domain.Instrument, due, today decimal.Date, rate *domain.FXRate) error {
	valuations, err := m.valuations.GetValuations(ctx, due, domain.ValuationFilter{InstrumentID: &instrument.ID})
	if err != nil {
		return fmt.Errorf("valuing the holding: %w", err)
	}

	if len(valuations) == 0 {
		return nil
	}

	if held, err := holds(valuations[0]); err != nil || !held {
		return err
	}

	from, to := settings.tolerance.Before(due), settings.tolerance.After(due)

	covering, err := m.ledger.ListTransactions(ctx, domain.TransactionFilter{
		InstrumentID: &instrument.ID, EventType: domain.EventCoupon, From: &from, To: &to, Limit: 1,
	})
	if err != nil {
		return fmt.Errorf("listing coupons: %w", err)
	}

	if len(covering) > 0 {
		return nil
	}

	expected, err := expectedCoupon(*instrument.Terms)
	if err != nil {
		return err
	}

	data, err := json.Marshal(domain.HoldingCouponDueData{
		InstrumentID: instrument.ID, Name: instrument.Name, Date: today, ScheduledDate: due,
		DaysAgo: daysBetween(due, today), Expected: expected, FX: rate,
	})
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	subject := strconv.Itoa(instrument.ID) + "@" + due.Format(time.DateOnly)

	if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.HoldingCouponDue, Subject: &subject, Data: data}); err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	return nil
}

// expectedCoupon is the coupon a fixed-rate holding's terms give: the face value times the annual rate over the coupons
// in a year. Empty for any other index or without a face value, whose coupon the terms do not give.
func expectedCoupon(terms domain.AccrualTerms) (decimal.Decimal, error) {
	perYear := domain.CouponsPerYear(terms.CouponFrequency)
	if terms.IndexName != domain.IndexFixed || terms.FaceValue == "" || perYear == 0 {
		return "", nil
	}

	face, err := domain.NewAmount(terms.FaceValue)
	if err != nil {
		return "", err
	}

	yearly, err := face.Percent(terms.SpreadRate)
	if err != nil {
		return "", err
	}

	one, _ := domain.NewAmount("1")

	return yearly.Ratio(one, mustAmount(decimal.Decimal(strconv.Itoa(perYear)))).Fixed(2), nil
}

func mustAmount(text decimal.Decimal) domain.Amount {
	amount, _ := domain.NewAmount(text)

	return amount
}

func couponSettingsFrom(params Params) (couponSettings, error) {
	var settings couponSettings

	if err := params.Unknown(graceKey, lookbackKey, toleranceKey, heldInstrumentsKey, instrumentsKey); err != nil {
		return settings, err
	}

	var err error

	if settings.grace, err = params.DurationOr(graceKey, "3d"); err != nil {
		return settings, err
	}

	if settings.lookback, err = params.DurationOr(lookbackKey, "30d"); err != nil {
		return settings, err
	}

	if settings.lookback.Compare(settings.grace) < 0 {
		return settings, fmt.Errorf("setting %q (%s) may not be shorter than %q (%s)", lookbackKey, settings.lookback, graceKey, settings.grace)
	}

	if settings.tolerance, err = params.DurationOr(toleranceKey, "5d"); err != nil {
		return settings, err
	}

	settings.selection, err = selectionOr(params)

	return settings, err
}
