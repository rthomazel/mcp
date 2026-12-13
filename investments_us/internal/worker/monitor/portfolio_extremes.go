package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

// PortfolioDrawdown watches the securities value falling to multiples of an
// increment below its all-time high.
type PortfolioDrawdown struct {
	store  domain.MonitorStore
	events domain.EventStore
}

// NewPortfolioDrawdown builds the monitor.
func NewPortfolioDrawdown(store domain.MonitorStore, events domain.EventStore) *PortfolioDrawdown {
	return &PortfolioDrawdown{store: store, events: events}
}

// Name is the event type the monitor records without its notification prefix.
func (m *PortfolioDrawdown) Name() string {
	return strings.TrimPrefix(domain.Events.PortfolioDrawdown, domain.NotificationPrefix)
}

// ValidateParams requires a positive increment and rejects any other setting.
func (m *PortfolioDrawdown) ValidateParams(params Params) error {
	if err := params.Unknown(incrementKey); err != nil {
		return err
	}

	_, err := incrementFrom(params)

	return err
}

// Run records one event for the deepest level the drawdown is at or below, once for each stay.
func (m *PortfolioDrawdown) Run(ctx context.Context, params Params) error {
	increment, err := incrementFrom(params)
	if err != nil {
		return err
	}

	state, err := m.store.GetDrawdownState(ctx, increment)
	if err != nil {
		return fmt.Errorf("reading drawdown state: %w", err)
	}

	if len(state.Levels) == 0 {
		slog.InfoContext(ctx, "portfolio drawdown monitor: no level crossed")

		return nil
	}

	level := state.Levels[len(state.Levels)-1]

	data, err := json.Marshal(domain.PortfolioDrawdownData{
		Level: level.Level, CrossedOn: level.CrossedOn, Date: state.Date, DrawdownPercent: state.DrawdownPercent,
		ValueUSD: state.ValueUSD, HighDate: state.HighDate, HighValueUSD: state.HighValueUSD,
	})
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	subject := drawdownSubject(level.Level, level.CrossedOn)

	created, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.PortfolioDrawdown, Subject: &subject, Data: data})
	if err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	slog.InfoContext(ctx, "portfolio drawdown monitor: judged deepest level", "levels", len(state.Levels), "level", level.Level, "recorded", created)

	return nil
}

func incrementFrom(params Params) (domain.Decimal, error) {
	increment, ok, err := params.Decimal(incrementKey)
	if err != nil {
		return "", err
	}

	if !ok {
		return "", fmt.Errorf("setting %q is required", incrementKey)
	}

	if increment.Sign() <= 0 {
		return "", fmt.Errorf("setting %q must be greater than zero, got %q", incrementKey, increment)
	}

	return increment, nil
}

// drawdownSubject is the level, an at sign and the crossing date.
func drawdownSubject(level domain.Decimal, crossedOn domain.Date) string {
	return string(level) + "@" + crossedOn.Format(time.DateOnly)
}

// PortfolioATH watches the securities value reaching a new all-time high.
type PortfolioATH struct {
	store  domain.MonitorStore
	events domain.EventStore
}

// NewPortfolioATH builds the monitor.
func NewPortfolioATH(store domain.MonitorStore, events domain.EventStore) *PortfolioATH {
	return &PortfolioATH{store: store, events: events}
}

// Name is the event type the monitor records without its notification prefix.
func (m *PortfolioATH) Name() string {
	return strings.TrimPrefix(domain.Events.PortfolioATH, domain.NotificationPrefix)
}

// ValidateParams accepts only a valid interval.
func (m *PortfolioATH) ValidateParams(params Params) error {
	if err := params.Unknown(intervalKey); err != nil {
		return err
	}

	_, err := params.DurationOr(intervalKey, athDefaultInterval)

	return err
}

// Run records one event when the latest date is a new high and the interval
// has passed since the last announced one.
func (m *PortfolioATH) Run(ctx context.Context, params Params) error {
	interval, err := params.DurationOr(intervalKey, athDefaultInterval)
	if err != nil {
		return err
	}

	state, err := m.store.GetHighState(ctx)
	if err != nil {
		return fmt.Errorf("reading high state: %w", err)
	}

	if state == nil || !state.NewHigh {
		slog.InfoContext(ctx, "portfolio all-time high monitor: no new high")

		return nil
	}

	last, err := lastEventDate(ctx, m.events, domain.Events.PortfolioATH, "")
	if err != nil {
		return err
	}

	if withinInterval(last, interval, state.Date) {
		slog.InfoContext(ctx, "portfolio all-time high monitor: new high within the interval", "date", state.Date.Format(time.DateOnly))

		return nil
	}

	data, err := json.Marshal(domain.PortfolioATHData{
		Date: state.Date, ValueUSD: state.ValueUSD,
		PreviousHighDate: state.Previous.Date, PreviousHighValueUSD: state.Previous.ValueUSD,
		IncreaseUSD: state.IncreaseUSD, IncreasePercent: state.IncreasePercent, LastAnnouncedDate: last,
	})
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	subject := state.Date.Format(time.DateOnly)

	if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.PortfolioATH, Subject: &subject, Data: data}); err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	return nil
}
