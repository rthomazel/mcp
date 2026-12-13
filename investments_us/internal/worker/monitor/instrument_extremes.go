package monitor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
	"github.com/rthomazel/mcp/pkg/duration"
	"github.com/rthomazel/mcp/pkg/extremes"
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

	recorded, err := extremes.RecordDeepest(ctx, m.events, domain.Events.InstrumentDrawdown, ticker+"@", state, func(level extremes.Level) any {
		return domain.InstrumentDrawdownData{
			Instrument: ticker, Level: level.Level, CrossedOn: level.CrossedOn, Date: state.Date,
			DrawdownPercent: state.DrawdownPercent, Close: state.Value, HighDate: state.HighDate, HighClose: state.HighValue,
		}
	})
	if err == nil && !recorded {
		slog.InfoContext(ctx, "instrument drawdown monitor: no level crossed", "ticker", ticker)
	}

	return err
}

func instrumentDrawdownSettings(params Params) (domain.Decimal, Selection, error) {
	increment, err := extremes.DrawdownSettings(params, heldInstrumentsKey, instrumentsKey)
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

	outcome, err := extremes.RecordHigh(ctx, m.events, domain.Events.InstrumentATH, ticker+"@", state, interval, func(last *domain.Date) any {
		return domain.InstrumentATHData{
			Instrument: ticker, Date: state.Date, Close: state.Value,
			PreviousHighDate: state.Previous.Date, PreviousHigh: state.Previous.Value,
			IncreasePercent: state.IncreasePercent, LastAnnouncedDate: last,
		}
	})
	if outcome == extremes.WithinInterval {
		slog.InfoContext(ctx, "instrument all-time high monitor: new high within the interval", "ticker", ticker)
	}

	return err
}

func instrumentATHSettings(params Params) (duration.Duration, Selection, error) {
	interval, err := extremes.HighSettings(params, heldInstrumentsKey, instrumentsKey)
	if err != nil {
		return interval, Selection{}, err
	}

	selection, err := selectionFrom(params)

	return interval, selection, err
}

// Selection is the instruments a monitor watches: the listed tickers and, when Held, every held instrument.
type Selection struct {
	Held    bool
	Tickers []string
}

// tickersOf resolves a selection to tickers: the listed ones, then the symbols held on the latest snapshot date that are not listed.
func tickersOf(ctx context.Context, store domain.MonitorStore, selection Selection) ([]string, error) {
	tickers := slices.Clone(selection.Tickers)

	if !selection.Held {
		return tickers, nil
	}

	held, err := store.ListHeldTickers(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing held tickers: %w", err)
	}

	for _, ticker := range held {
		if !slices.Contains(tickers, ticker) {
			tickers = append(tickers, ticker)
		}
	}

	return tickers, nil
}

// selectionFrom reads the held_instruments and instruments settings, at least one of which must select something.
func selectionFrom(params Params) (Selection, error) {
	held, _, err := params.Boolean(heldInstrumentsKey)
	if err != nil {
		return Selection{}, err
	}

	tickers, ok, err := params.Instruments(instrumentsKey)
	if err != nil {
		return Selection{}, err
	}

	if !held && !ok {
		return Selection{}, fmt.Errorf("setting %q is required unless %q is true", instrumentsKey, heldInstrumentsKey)
	}

	return Selection{Held: held, Tickers: tickers}, nil
}

// InstrumentRecovery watches instrument adjusted closes rising back above levels of their drawdowns.
type InstrumentRecovery struct {
	store  domain.MonitorStore
	events domain.EventStore
}

// NewInstrumentRecovery builds the monitor.
func NewInstrumentRecovery(store domain.MonitorStore, events domain.EventStore) *InstrumentRecovery {
	return &InstrumentRecovery{store: store, events: events}
}

// Name is the event type the monitor records without its notification prefix.
func (m *InstrumentRecovery) Name() string {
	return strings.TrimPrefix(domain.Events.InstrumentRecovery, domain.NotificationPrefix)
}

// ValidateParams requires a positive increment and the instruments, and rejects any other setting.
func (m *InstrumentRecovery) ValidateParams(params Params) error {
	_, _, err := instrumentDrawdownSettings(params)

	return err
}

// Run records, for each selected instrument, one event for the shallowest level it has recovered above.
func (m *InstrumentRecovery) Run(ctx context.Context, params Params) error {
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

// judge records the recovered level of one instrument. An instrument that is not registered is logged and skipped.
func (m *InstrumentRecovery) judge(ctx context.Context, ticker string, increment domain.Decimal) error {
	state, err := m.store.GetInstrumentRecoveryState(ctx, ticker, increment)
	if errors.Is(err, domain.ErrInstrumentNotFound) {
		slog.WarnContext(ctx, "instrument recovery monitor: ticker is not a registered instrument", "ticker", ticker)

		return nil
	}

	if err != nil {
		return fmt.Errorf("reading recovery state: %w", err)
	}

	recorded, err := extremes.RecordRecovery(ctx, m.events, domain.Events.InstrumentRecovery, ticker+"@", state, func(s extremes.RecoveryState) any {
		return domain.InstrumentRecoveryData{
			Instrument: ticker, Level: s.Level, RecoveredOn: s.RecoveredOn, Date: s.Date,
			DrawdownPercent: s.DrawdownPercent, Close: s.Value, HighDate: s.HighDate, HighClose: s.HighValue,
			LowDate: s.LowDate, LowPercent: s.LowPercent,
		}
	})
	if err == nil && !recorded {
		slog.InfoContext(ctx, "instrument recovery monitor: no level recovered", "ticker", ticker)
	}

	return err
}
