package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
	"github.com/rthomazel/mcp/pkg/extremes"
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
	_, err := extremes.DrawdownSettings(params)

	return err
}

// Run records one event for the deepest level the drawdown is at or below, once for each stay.
func (m *PortfolioDrawdown) Run(ctx context.Context, params Params) error {
	increment, err := extremes.DrawdownSettings(params)
	if err != nil {
		return err
	}

	state, err := m.store.GetDrawdownState(ctx, increment)
	if err != nil {
		return fmt.Errorf("reading drawdown state: %w", err)
	}

	recorded, err := extremes.RecordDeepest(ctx, m.events, domain.Events.PortfolioDrawdown, "", state, func(level extremes.Level) any {
		return domain.PortfolioDrawdownData{
			Level: level.Level, CrossedOn: level.CrossedOn, Date: state.Date, DrawdownPercent: state.DrawdownPercent,
			ValueUSD: state.Value, HighDate: state.HighDate, HighValueUSD: state.HighValue,
		}
	})
	if err == nil && !recorded {
		slog.InfoContext(ctx, "portfolio drawdown monitor: no level crossed")
	}

	return err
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
	_, err := extremes.HighSettings(params)

	return err
}

// Run records one event when the latest date is a new high and the interval
// has passed since the last announced one.
func (m *PortfolioATH) Run(ctx context.Context, params Params) error {
	interval, err := extremes.HighSettings(params)
	if err != nil {
		return err
	}

	state, err := m.store.GetHighState(ctx)
	if err != nil {
		return fmt.Errorf("reading high state: %w", err)
	}

	outcome, err := extremes.RecordHigh(ctx, m.events, domain.Events.PortfolioATH, "", state, interval, func(last *domain.Date) any {
		return domain.PortfolioATHData{
			Date: state.Date, ValueUSD: state.Value,
			PreviousHighDate: state.Previous.Date, PreviousHighValueUSD: state.Previous.Value,
			IncreaseUSD: state.Increase, IncreasePercent: state.IncreasePercent, LastAnnouncedDate: last,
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

// PortfolioRecovery watches the securities value rising back above levels of its drawdown.
type PortfolioRecovery struct {
	store  domain.MonitorStore
	events domain.EventStore
}

// NewPortfolioRecovery builds the monitor.
func NewPortfolioRecovery(store domain.MonitorStore, events domain.EventStore) *PortfolioRecovery {
	return &PortfolioRecovery{store: store, events: events}
}

// Name is the event type the monitor records without its notification prefix.
func (m *PortfolioRecovery) Name() string {
	return strings.TrimPrefix(domain.Events.PortfolioRecovery, domain.NotificationPrefix)
}

// ValidateParams requires a positive increment and rejects any other setting.
func (m *PortfolioRecovery) ValidateParams(params Params) error {
	_, err := extremes.DrawdownSettings(params)

	return err
}

// Run records one event for the shallowest level the value has recovered above, once for each recovery of it.
func (m *PortfolioRecovery) Run(ctx context.Context, params Params) error {
	increment, err := extremes.DrawdownSettings(params)
	if err != nil {
		return err
	}

	state, err := m.store.GetRecoveryState(ctx, increment)
	if err != nil {
		return fmt.Errorf("reading recovery state: %w", err)
	}

	recorded, err := extremes.RecordRecovery(ctx, m.events, domain.Events.PortfolioRecovery, "", state, func(s extremes.RecoveryState) any {
		return domain.PortfolioRecoveryData{
			Level: s.Level, RecoveredOn: s.RecoveredOn, Date: s.Date, DrawdownPercent: s.DrawdownPercent,
			ValueUSD: s.Value, HighDate: s.HighDate, HighValueUSD: s.HighValue, LowDate: s.LowDate, LowPercent: s.LowPercent,
		}
	})
	if err == nil && !recorded {
		slog.InfoContext(ctx, "portfolio recovery monitor: no level recovered")
	}

	return err
}
