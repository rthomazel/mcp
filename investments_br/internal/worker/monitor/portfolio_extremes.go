package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
)

// PortfolioDrawdown watches the gross value of the assets falling to multiples of an increment below its all-time high.
type PortfolioDrawdown struct {
	store  domain.MonitorStore
	events domain.EventStore
	fx     FX
}

// NewPortfolioDrawdown builds the monitor.
func NewPortfolioDrawdown(store domain.MonitorStore, events domain.EventStore, fx FX) *PortfolioDrawdown {
	return &PortfolioDrawdown{store: store, events: events, fx: fx}
}

// Name is the event type the monitor records without its notification prefix.
func (m *PortfolioDrawdown) Name() string {
	return strings.TrimPrefix(domain.Events.PortfolioDrawdown, domain.NotificationPrefix)
}

// ValidateParams requires a positive increment and rejects any other setting.
func (m *PortfolioDrawdown) ValidateParams(params Params) error {
	_, err := portfolioDrawdownSettings(params)

	return err
}

// Run records one event for the deepest level the drawdown is at or below, once for each stay.
func (m *PortfolioDrawdown) Run(ctx context.Context, params Params) error {
	increment, err := portfolioDrawdownSettings(params)
	if err != nil {
		return err
	}

	state, err := m.store.GetPortfolioDrawdownState(ctx, increment)
	if err != nil {
		return fmt.Errorf("reading drawdown state: %w", err)
	}

	if len(state.Levels) == 0 {
		slog.InfoContext(ctx, "portfolio drawdown monitor: no level crossed")

		return nil
	}

	rate := m.fx.Rate(ctx, state.Date)

	level := state.Levels[len(state.Levels)-1]

	data, err := json.Marshal(domain.PortfolioDrawdownData{
		Level: level.Level, CrossedOn: level.CrossedOn, Date: state.Date, DrawdownPercent: state.DrawdownPercent,
		Value: state.Close, HighDate: state.HighDate, HighValue: state.HighClose, FX: rate,
	})
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	subject := string(level.Level) + "@" + level.CrossedOn.Format(time.DateOnly)

	if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.PortfolioDrawdown, Subject: &subject, Data: data}); err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	return nil
}

func portfolioDrawdownSettings(params Params) (decimal.Decimal, error) {
	if err := params.Unknown(incrementKey); err != nil {
		return "", err
	}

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

// PortfolioATH watches the gross value of the assets reaching new all-time highs.
type PortfolioATH struct {
	store  domain.MonitorStore
	events domain.EventStore
	fx     FX
}

// NewPortfolioATH builds the monitor.
func NewPortfolioATH(store domain.MonitorStore, events domain.EventStore, fx FX) *PortfolioATH {
	return &PortfolioATH{store: store, events: events, fx: fx}
}

// Name is the event type the monitor records without its notification prefix.
func (m *PortfolioATH) Name() string {
	return strings.TrimPrefix(domain.Events.PortfolioATH, domain.NotificationPrefix)
}

// ValidateParams accepts an interval and rejects any other setting.
func (m *PortfolioATH) ValidateParams(params Params) error {
	_, err := portfolioATHSettings(params)

	return err
}

// Run records one event when the latest day is a new high and none was announced within the interval.
func (m *PortfolioATH) Run(ctx context.Context, params Params) error {
	interval, err := portfolioATHSettings(params)
	if err != nil {
		return err
	}

	state, err := m.store.GetPortfolioHighState(ctx)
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
		Date: state.Date, Value: state.Close, PreviousHighDate: state.Previous.Date, PreviousHigh: state.Previous.Close,
		IncreasePercent: state.IncreasePercent, LastAnnouncedDate: last, FX: m.fx.Rate(ctx, state.Date),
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

func portfolioATHSettings(params Params) (duration.Duration, error) {
	if err := params.Unknown(intervalKey); err != nil {
		return duration.Duration{}, err
	}

	return params.DurationOr(intervalKey, athDefaultInterval)
}
