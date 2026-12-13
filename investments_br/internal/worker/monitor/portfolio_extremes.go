package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
	"github.com/rthomazel/mcp/pkg/extremes"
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

	recorded, err := extremes.RecordDeepest(ctx, m.events, domain.Events.PortfolioDrawdown, "", state, func(level extremes.Level) any {
		return domain.PortfolioDrawdownData{
			Level: level.Level, CrossedOn: level.CrossedOn, Date: state.Date, DrawdownPercent: state.DrawdownPercent,
			Value: state.Value, HighDate: state.HighDate, HighValue: state.HighValue, FX: m.fx.Rate(ctx, state.Date),
		}
	})
	if err == nil && !recorded {
		slog.InfoContext(ctx, "portfolio drawdown monitor: no level crossed")
	}

	return err
}

func portfolioDrawdownSettings(params Params) (decimal.Decimal, error) {
	return extremes.DrawdownSettings(params)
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

	outcome, err := extremes.RecordHigh(ctx, m.events, domain.Events.PortfolioATH, "", state, interval, func(last *decimal.Date) any {
		return domain.PortfolioATHData{
			Date: state.Date, Value: state.Value, PreviousHighDate: state.Previous.Date, PreviousHigh: state.Previous.Value,
			Increase: state.Increase, IncreasePercent: state.IncreasePercent, LastAnnouncedDate: last, FX: m.fx.Rate(ctx, state.Date),
		}
	})

	switch outcome {
	case extremes.NoNewHigh:
		slog.InfoContext(ctx, "portfolio all-time high monitor: no new high")
	case extremes.WithinInterval:
		slog.InfoContext(ctx, "portfolio all-time high monitor: new high within the interval", "date", state.Date.Format(time.DateOnly))
	case extremes.Announced:
	}

	return err
}

func portfolioATHSettings(params Params) (duration.Duration, error) {
	return extremes.HighSettings(params)
}

// PortfolioRecovery watches the gross value of the assets rising back above levels of its drawdown.
type PortfolioRecovery struct {
	store  domain.MonitorStore
	events domain.EventStore
	fx     FX
}

// NewPortfolioRecovery builds the monitor.
func NewPortfolioRecovery(store domain.MonitorStore, events domain.EventStore, fx FX) *PortfolioRecovery {
	return &PortfolioRecovery{store: store, events: events, fx: fx}
}

// Name is the event type the monitor records without its notification prefix.
func (m *PortfolioRecovery) Name() string {
	return strings.TrimPrefix(domain.Events.PortfolioRecovery, domain.NotificationPrefix)
}

// ValidateParams requires a positive increment and rejects any other setting.
func (m *PortfolioRecovery) ValidateParams(params Params) error {
	_, err := portfolioDrawdownSettings(params)

	return err
}

// Run records one event for the shallowest level the value has recovered above, once for each recovery of it.
func (m *PortfolioRecovery) Run(ctx context.Context, params Params) error {
	increment, err := portfolioDrawdownSettings(params)
	if err != nil {
		return err
	}

	state, err := m.store.GetPortfolioRecoveryState(ctx, increment)
	if err != nil {
		return fmt.Errorf("reading recovery state: %w", err)
	}

	recorded, err := extremes.RecordRecovery(ctx, m.events, domain.Events.PortfolioRecovery, "", state, func(s extremes.RecoveryState) any {
		return domain.PortfolioRecoveryData{
			Level: s.Level, RecoveredOn: s.RecoveredOn, Date: s.Date, DrawdownPercent: s.DrawdownPercent,
			Value: s.Value, HighDate: s.HighDate, HighValue: s.HighValue, LowDate: s.LowDate, LowPercent: s.LowPercent,
			FX: m.fx.Rate(ctx, s.Date),
		}
	})
	if err == nil && !recorded {
		slog.InfoContext(ctx, "portfolio recovery monitor: no level recovered")
	}

	return err
}
