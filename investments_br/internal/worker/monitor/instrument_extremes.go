package monitor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
	"github.com/rthomazel/mcp/pkg/extremes"
)

// InstrumentDrawdown watches instrument prices falling to multiples of an increment below their all-time highs.
type InstrumentDrawdown struct {
	store       domain.MonitorStore
	instruments domain.InstrumentStore
	events      domain.EventStore
	fx          FX
}

// NewInstrumentDrawdown builds the monitor.
func NewInstrumentDrawdown(store domain.MonitorStore, instruments domain.InstrumentStore, events domain.EventStore, fx FX) *InstrumentDrawdown {
	return &InstrumentDrawdown{store: store, instruments: instruments, events: events, fx: fx}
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

	ids, err := idsOf(ctx, m.store, selection)
	if err != nil {
		return err
	}

	var failures []error

	for _, id := range ids {
		if err := m.judge(ctx, id, increment); err != nil {
			failures = append(failures, fmt.Errorf("instrument %d: %w", id, err))
		}
	}

	return errors.Join(failures...)
}

// judge records the deepest level of one instrument. An instrument that is not registered is logged and skipped.
func (m *InstrumentDrawdown) judge(ctx context.Context, id int, increment decimal.Decimal) error {
	name, ok, err := instrumentName(ctx, m.instruments, "instrument drawdown", id)
	if err != nil || !ok {
		return err
	}

	state, err := m.store.GetInstrumentDrawdownState(ctx, id, increment)
	if err != nil {
		return fmt.Errorf("reading drawdown state: %w", err)
	}

	recorded, err := extremes.RecordDeepest(ctx, m.events, domain.Events.InstrumentDrawdown, strconv.Itoa(id)+"@", state, func(level extremes.Level) any {
		return domain.InstrumentDrawdownData{
			InstrumentID: id, Name: name, Level: level.Level, CrossedOn: level.CrossedOn, Date: state.Date,
			DrawdownPercent: state.DrawdownPercent, Close: state.Value, HighDate: state.HighDate, HighClose: state.HighValue,
			FX: m.fx.Rate(ctx, state.Date),
		}
	})
	if err == nil && !recorded {
		slog.InfoContext(ctx, "instrument drawdown monitor: no level crossed", "instrument", id)
	}

	return err
}

func instrumentDrawdownSettings(params Params) (decimal.Decimal, IDSelection, error) {
	increment, err := extremes.DrawdownSettings(params, instrumentsKey)
	if err != nil {
		return "", IDSelection{}, err
	}

	selection, err := selectionFrom(params)

	return increment, selection, err
}

// InstrumentATH watches instrument prices reaching new all-time highs.
type InstrumentATH struct {
	store       domain.MonitorStore
	instruments domain.InstrumentStore
	events      domain.EventStore
	fx          FX
}

// NewInstrumentATH builds the monitor.
func NewInstrumentATH(store domain.MonitorStore, instruments domain.InstrumentStore, events domain.EventStore, fx FX) *InstrumentATH {
	return &InstrumentATH{store: store, instruments: instruments, events: events, fx: fx}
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

	ids, err := idsOf(ctx, m.store, selection)
	if err != nil {
		return err
	}

	var failures []error

	for _, id := range ids {
		if err := m.judge(ctx, id, interval); err != nil {
			failures = append(failures, fmt.Errorf("instrument %d: %w", id, err))
		}
	}

	return errors.Join(failures...)
}

// judge records the event of one instrument. An instrument that is not registered is logged and skipped.
func (m *InstrumentATH) judge(ctx context.Context, id int, interval duration.Duration) error {
	name, ok, err := instrumentName(ctx, m.instruments, "instrument all-time high", id)
	if err != nil || !ok {
		return err
	}

	state, err := m.store.GetInstrumentHighState(ctx, id)
	if err != nil {
		return fmt.Errorf("reading high state: %w", err)
	}

	outcome, err := extremes.RecordHigh(ctx, m.events, domain.Events.InstrumentATH, strconv.Itoa(id)+"@", state, interval, func(last *decimal.Date) any {
		return domain.InstrumentATHData{
			InstrumentID: id, Name: name, Date: state.Date, Close: state.Value,
			PreviousHighDate: state.Previous.Date, PreviousHigh: state.Previous.Value,
			IncreasePercent: state.IncreasePercent, LastAnnouncedDate: last, FX: m.fx.Rate(ctx, state.Date),
		}
	})
	if outcome == extremes.WithinInterval {
		slog.InfoContext(ctx, "instrument all-time high monitor: new high within the interval", "instrument", id)
	}

	return err
}

func instrumentATHSettings(params Params) (duration.Duration, IDSelection, error) {
	interval, err := extremes.HighSettings(params, instrumentsKey)
	if err != nil {
		return interval, IDSelection{}, err
	}

	selection, err := selectionFrom(params)

	return interval, selection, err
}

// idsOf resolves a selection to instrument ids: the listed ones, or those held on the latest snapshot date.
func idsOf(ctx context.Context, store domain.MonitorStore, selection IDSelection) ([]int, error) {
	if !selection.Held {
		return selection.IDs, nil
	}

	ids, err := store.ListHeldInstrumentIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing held instruments: %w", err)
	}

	return ids, nil
}

// selectionFrom reads the required instruments setting: held, or a list of ids.
func selectionFrom(params Params) (IDSelection, error) {
	selection, ok, err := params.InstrumentIDs(instrumentsKey)
	if err != nil {
		return selection, err
	}

	if !ok {
		return selection, fmt.Errorf("setting %q is required", instrumentsKey)
	}

	return selection, nil
}

// InstrumentRecovery watches instrument prices rising back above levels of their drawdowns.
type InstrumentRecovery struct {
	store       domain.MonitorStore
	instruments domain.InstrumentStore
	events      domain.EventStore
	fx          FX
}

// NewInstrumentRecovery builds the monitor.
func NewInstrumentRecovery(store domain.MonitorStore, instruments domain.InstrumentStore, events domain.EventStore, fx FX) *InstrumentRecovery {
	return &InstrumentRecovery{store: store, instruments: instruments, events: events, fx: fx}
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

	ids, err := idsOf(ctx, m.store, selection)
	if err != nil {
		return err
	}

	var failures []error

	for _, id := range ids {
		if err := m.judge(ctx, id, increment); err != nil {
			failures = append(failures, fmt.Errorf("instrument %d: %w", id, err))
		}
	}

	return errors.Join(failures...)
}

// judge records the recovered level of one instrument. An instrument that is not registered is logged and skipped.
func (m *InstrumentRecovery) judge(ctx context.Context, id int, increment decimal.Decimal) error {
	name, ok, err := instrumentName(ctx, m.instruments, "instrument recovery", id)
	if err != nil || !ok {
		return err
	}

	state, err := m.store.GetInstrumentRecoveryState(ctx, id, increment)
	if err != nil {
		return fmt.Errorf("reading recovery state: %w", err)
	}

	recorded, err := extremes.RecordRecovery(ctx, m.events, domain.Events.InstrumentRecovery, strconv.Itoa(id)+"@", state, func(s extremes.RecoveryState) any {
		return domain.InstrumentRecoveryData{
			InstrumentID: id, Name: name, Level: s.Level, RecoveredOn: s.RecoveredOn, Date: s.Date,
			DrawdownPercent: s.DrawdownPercent, Close: s.Value, HighDate: s.HighDate, HighClose: s.HighValue,
			LowDate: s.LowDate, LowPercent: s.LowPercent, FX: m.fx.Rate(ctx, s.Date),
		}
	})
	if err == nil && !recorded {
		slog.InfoContext(ctx, "instrument recovery monitor: no level recovered", "instrument", id)
	}

	return err
}
