package monitor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
)

// ReportStale watches holdings valued from the operator's reports whose latest report is old.
type ReportStale struct {
	valuations  domain.ValuationStore
	instruments domain.InstrumentStore
	ledger      domain.LedgerStore
	events      domain.EventStore
	fx          FX
	today       Today
}

type staleSettings struct {
	days      int
	interval  duration.Duration
	selection Selection
}

// NewReportStale builds the monitor.
func NewReportStale(valuations domain.ValuationStore, instruments domain.InstrumentStore, ledger domain.LedgerStore,
	events domain.EventStore, fx FX, today Today,
) *ReportStale {
	return &ReportStale{valuations: valuations, instruments: instruments, ledger: ledger, events: events, fx: fx, today: today}
}

// Name is the event type the monitor records without its notification prefix.
func (m *ReportStale) Name() string {
	return strings.TrimPrefix(domain.Events.ReportStale, domain.NotificationPrefix)
}

// ValidateParams accepts the days, the interval and the instruments, and rejects any other setting.
func (m *ReportStale) ValidateParams(params Params) error {
	_, err := staleSettingsFrom(params)

	return err
}

// Run records one event for every holding with reports whose latest report is old enough, once for each interval.
func (m *ReportStale) Run(ctx context.Context, params Params) error {
	settings, err := staleSettingsFrom(params)
	if err != nil {
		return err
	}

	today := m.today()

	valuations, err := m.valuations.GetValuations(ctx, today, domain.ValuationFilter{})
	if err != nil {
		return fmt.Errorf("valuing the holdings: %w", err)
	}

	registered, err := termsByID(ctx, m.instruments)
	if err != nil {
		return err
	}

	rate := m.fx.Rate(ctx, today)

	var failures []error

	for _, valuation := range valuations {
		instrument := registered[valuation.InstrumentID]
		if !settings.selection.Has(instrument.ID) || valuation.Method != domain.MethodManual || valuation.Class == domain.ClassLiability {
			continue
		}

		if err := m.judge(ctx, settings, instrument, valuation, today, rate); err != nil {
			failures = append(failures, fmt.Errorf("instrument %d: %w", instrument.ID, err))
		}
	}

	return errors.Join(failures...)
}

// judge records the event of one holding with reports. A holding that is not held is skipped; one with no report has
// the age of its first lot.
func (m *ReportStale) judge(ctx context.Context, settings staleSettings, instrument domain.Instrument, valuation domain.Valuation,
	today decimal.Date, rate *domain.FXRate,
) error {
	data := domain.ReportStaleData{InstrumentID: instrument.ID, Name: instrument.Name, Date: today, FX: rate}

	if valuation.GrossValue == "" {
		opened, err := m.firstLot(ctx, instrument.ID)
		if err != nil || opened == nil {
			return err
		}

		data.DaysOld = daysBetween(*opened, today)
	} else {
		if held, err := holds(valuation); err != nil || !held {
			return err
		}

		data.ReportDate, data.ReportValue = &valuation.ValueDate, valuation.GrossValue
		data.DaysOld = daysBetween(valuation.ValueDate, today)
	}

	if data.DaysOld < settings.days {
		return nil
	}

	id := strconv.Itoa(instrument.ID)

	last, err := lastEventDate(ctx, m.events, domain.Events.ReportStale, id+"@")
	if err != nil {
		return err
	}

	if withinInterval(last, settings.interval, today) {
		slog.InfoContext(ctx, "report stale monitor: reminded within the interval", "instrument", instrument.ID)

		return nil
	}

	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	subject := id + "@" + today.Format(time.DateOnly)

	if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.ReportStale, Subject: &subject, Data: payload}); err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	return nil
}

// firstLot is the date of the holding's oldest lot, nil when it has none.
func (m *ReportStale) firstLot(ctx context.Context, id int) (*decimal.Date, error) {
	lots, err := m.ledger.ListLots(ctx, domain.LotFilter{InstrumentID: &id})
	if err != nil {
		return nil, fmt.Errorf("listing lots: %w", err)
	}

	if len(lots) == 0 {
		return nil, nil //nolint:nilnil // nothing was ever held
	}

	first := lots[0].OpenedOn
	for _, lot := range lots[1:] {
		if lot.OpenedOn.Before(first) {
			first = lot.OpenedOn
		}
	}

	return &first, nil
}

func staleSettingsFrom(params Params) (staleSettings, error) {
	settings := staleSettings{days: 10}

	if err := params.Unknown(daysKey, intervalKey, heldInstrumentsKey, instrumentsKey); err != nil {
		return settings, err
	}

	if _, present := params[daysKey]; present {
		days, _, err := params.Integer(daysKey)
		if err != nil || days < 1 {
			return settings, fmt.Errorf("setting %q must be a positive whole number", daysKey)
		}

		settings.days = days
	}

	var err error

	if settings.interval, err = params.DurationOr(intervalKey, "7d"); err != nil {
		return settings, err
	}

	settings.selection, err = selectionOr(params)

	return settings, err
}
