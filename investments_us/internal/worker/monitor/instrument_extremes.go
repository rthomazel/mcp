package monitor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
	"github.com/rthomazel/mcp/pkg/duration"
)

// InstrumentDrawdown watches instrument adjusted closes falling to multiples of an increment below their all-time highs.
type InstrumentDrawdown struct {
	store  domain.MonitorStore
	events domain.EventStore
}

// NewInstrumentDrawdown builds the monitor.
func NewInstrumentDrawdown(store domain.MonitorStore, events domain.EventStore) *InstrumentDrawdown {
	return &InstrumentDrawdown{store: store, events: events}
}

// Name is the event type the monitor records without its notification prefix.
func (m *InstrumentDrawdown) Name() string {
	return strings.TrimPrefix(domain.Events.InstrumentDrawdown, domain.NotificationPrefix)
}

// ValidateParams requires a positive increment and the instruments, and rejects any other setting.
func (m *InstrumentDrawdown) ValidateParams(params Params) error {
	_, _, err := instrumentDrawdownSettings(params)

	return err
}

// Run records, for each selected instrument, one event for the deepest level its drawdown is at or below, once for each stay.
func (m *InstrumentDrawdown) Run(ctx context.Context, params Params) error {
	increment, selection, err := instrumentDrawdownSettings(params)
	if err != nil {
		return err
	}

	tickers, err := tickersOf(ctx, m.store, selection)
	if err != nil {
		return err
	}

	var failures []error

	for _, ticker := range tickers {
		if err := m.judge(ctx, ticker, increment); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", ticker, err))
		}
	}

	return errors.Join(failures...)
}

// judge records the deepest level of one instrument. An instrument that is not registered is logged and skipped.
func (m *InstrumentDrawdown) judge(ctx context.Context, ticker string, increment domain.Decimal) error {
	state, err := m.store.GetInstrumentDrawdownState(ctx, ticker, increment)
	if errors.Is(err, domain.ErrInstrumentNotFound) {
		slog.WarnContext(ctx, "instrument drawdown monitor: ticker is not a registered instrument", "ticker", ticker)

		return nil
	}

	if err != nil {
		return fmt.Errorf("reading drawdown state: %w", err)
	}

	if len(state.Levels) == 0 {
		slog.InfoContext(ctx, "instrument drawdown monitor: no level crossed", "ticker", ticker)

		return nil
	}

	level := state.Levels[len(state.Levels)-1]

	data, err := json.Marshal(domain.InstrumentDrawdownData{
		Instrument: ticker, Level: level.Level, CrossedOn: level.CrossedOn, Date: state.Date,
		DrawdownPercent: state.DrawdownPercent, Close: state.ValueUSD, HighDate: state.HighDate, HighClose: state.HighValueUSD,
	})
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	subject := ticker + "@" + drawdownSubject(level.Level, level.CrossedOn)

	if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.InstrumentDrawdown, Subject: &subject, Data: data}); err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	return nil
}

func instrumentDrawdownSettings(params Params) (domain.Decimal, Selection, error) {
	if err := params.Unknown(incrementKey, instrumentsKey); err != nil {
		return "", Selection{}, err
	}

	increment, err := incrementFrom(params)
	if err != nil {
		return "", Selection{}, err
	}

	selection, err := selectionFrom(params)

	return increment, selection, err
}

// InstrumentATH watches instrument adjusted closes reaching new all-time highs.
type InstrumentATH struct {
	store  domain.MonitorStore
	events domain.EventStore
}

// NewInstrumentATH builds the monitor.
func NewInstrumentATH(store domain.MonitorStore, events domain.EventStore) *InstrumentATH {
	return &InstrumentATH{store: store, events: events}
}

// Name is the event type the monitor records without its notification prefix.
func (m *InstrumentATH) Name() string {
	return strings.TrimPrefix(domain.Events.InstrumentATH, domain.NotificationPrefix)
}

// ValidateParams requires the instruments, accepts an interval and rejects any other setting.
func (m *InstrumentATH) ValidateParams(params Params) error {
	_, _, err := instrumentATHSettings(params)

	return err
}

// Run records, for each selected instrument at a new high, one event unless one was recorded within the interval.
func (m *InstrumentATH) Run(ctx context.Context, params Params) error {
	interval, selection, err := instrumentATHSettings(params)
	if err != nil {
		return err
	}

	tickers, err := tickersOf(ctx, m.store, selection)
	if err != nil {
		return err
	}

	var failures []error

	for _, ticker := range tickers {
		if err := m.judge(ctx, ticker, interval); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", ticker, err))
		}
	}

	return errors.Join(failures...)
}

// judge records the event of one instrument. An instrument that is not registered is logged and skipped.
func (m *InstrumentATH) judge(ctx context.Context, ticker string, interval duration.Duration) error {
	state, err := m.store.GetInstrumentHighState(ctx, ticker)
	if errors.Is(err, domain.ErrInstrumentNotFound) {
		slog.WarnContext(ctx, "instrument all-time high monitor: ticker is not a registered instrument", "ticker", ticker)

		return nil
	}

	if err != nil {
		return fmt.Errorf("reading high state: %w", err)
	}

	if state == nil || !state.NewHigh {
		return nil
	}

	last, err := lastEventDate(ctx, m.events, domain.Events.InstrumentATH, ticker+"@")
	if err != nil {
		return err
	}

	if withinInterval(last, interval, state.Date) {
		slog.InfoContext(ctx, "instrument all-time high monitor: new high within the interval", "ticker", ticker)

		return nil
	}

	data, err := json.Marshal(domain.InstrumentATHData{
		Instrument: ticker, Date: state.Date, Close: state.ValueUSD,
		PreviousHighDate: state.Previous.Date, PreviousHigh: state.Previous.ValueUSD,
		IncreasePercent: state.IncreasePercent, LastAnnouncedDate: last,
	})
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	subject := ticker + "@" + state.Date.Format(time.DateOnly)

	if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.InstrumentATH, Subject: &subject, Data: data}); err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	return nil
}

func instrumentATHSettings(params Params) (duration.Duration, Selection, error) {
	if err := params.Unknown(intervalKey, instrumentsKey); err != nil {
		return duration.Duration{}, Selection{}, err
	}

	interval, err := params.DurationOr(intervalKey, athDefaultInterval)
	if err != nil {
		return interval, Selection{}, err
	}

	selection, err := selectionFrom(params)

	return interval, selection, err
}

// tickersOf resolves a selection to tickers: the listed ones, or the symbols held on the latest snapshot date.
func tickersOf(ctx context.Context, store domain.MonitorStore, selection Selection) ([]string, error) {
	if !selection.Held {
		return selection.Tickers, nil
	}

	tickers, err := store.ListHeldTickers(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing held tickers: %w", err)
	}

	return tickers, nil
}

// selectionFrom reads the required instruments setting.
func selectionFrom(params Params) (Selection, error) {
	selection, ok, err := params.Instruments(instrumentsKey)
	if err != nil {
		return selection, err
	}

	if !ok {
		return selection, fmt.Errorf("setting %q is required", instrumentsKey)
	}

	return selection, nil
}
