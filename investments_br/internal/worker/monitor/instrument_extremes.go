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

const (
	incrementKey       = "increment_pct"
	athDefaultInterval = "15d"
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

	if len(state.Levels) == 0 {
		slog.InfoContext(ctx, "instrument drawdown monitor: no level crossed", "instrument", id)

		return nil
	}

	rate := m.fx.Rate(ctx, state.Date)

	level := state.Levels[len(state.Levels)-1]

	data, err := json.Marshal(domain.InstrumentDrawdownData{
		InstrumentID: id, Name: name, Level: level.Level, CrossedOn: level.CrossedOn, Date: state.Date,
		DrawdownPercent: state.DrawdownPercent, Close: state.Close, HighDate: state.HighDate, HighClose: state.HighClose, FX: rate,
	})
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	subject := strconv.Itoa(id) + "@" + string(level.Level) + "@" + level.CrossedOn.Format(time.DateOnly)

	if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.InstrumentDrawdown, Subject: &subject, Data: data}); err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	return nil
}

func instrumentDrawdownSettings(params Params) (decimal.Decimal, IDSelection, error) {
	if err := params.Unknown(incrementKey, instrumentsKey); err != nil {
		return "", IDSelection{}, err
	}

	increment, ok, err := params.Decimal(incrementKey)
	if err != nil {
		return "", IDSelection{}, err
	}

	if !ok {
		return "", IDSelection{}, fmt.Errorf("setting %q is required", incrementKey)
	}

	if increment.Sign() <= 0 {
		return "", IDSelection{}, fmt.Errorf("setting %q must be greater than zero, got %q", incrementKey, increment)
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

	if state == nil || !state.NewHigh {
		return nil
	}

	last, err := lastEventDate(ctx, m.events, domain.Events.InstrumentATH, strconv.Itoa(id)+"@")
	if err != nil {
		return err
	}

	if withinInterval(last, interval, state.Date) {
		slog.InfoContext(ctx, "instrument all-time high monitor: new high within the interval", "instrument", id)

		return nil
	}

	data, err := json.Marshal(domain.InstrumentATHData{
		InstrumentID: id, Name: name, Date: state.Date, Close: state.Close,
		PreviousHighDate: state.Previous.Date, PreviousHigh: state.Previous.Close,
		IncreasePercent: state.IncreasePercent, LastAnnouncedDate: last, FX: m.fx.Rate(ctx, state.Date),
	})
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	subject := strconv.Itoa(id) + "@" + state.Date.Format(time.DateOnly)

	if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.InstrumentATH, Subject: &subject, Data: data}); err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	return nil
}

func instrumentATHSettings(params Params) (duration.Duration, IDSelection, error) {
	if err := params.Unknown(intervalKey, instrumentsKey); err != nil {
		return duration.Duration{}, IDSelection{}, err
	}

	interval, err := params.DurationOr(intervalKey, athDefaultInterval)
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
