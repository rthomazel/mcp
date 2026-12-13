package monitor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
)

type instruments struct {
	domain.InstrumentStore
}

func (instruments) GetInstrument(_ context.Context, id int) (domain.Instrument, error) {
	if id == 99 {
		return domain.Instrument{}, domain.ErrInstrumentNotFound
	}

	return domain.Instrument{ID: id, Name: "BOVA11"}, nil
}

type monitorStore struct {
	domain.MonitorStore

	target     *domain.PriceTarget
	volatility *domain.PriceVolatility
	drawdown   domain.DrawdownState
	high       *domain.HighState
	pDrawdown  domain.DrawdownState
	pHigh      *domain.HighState
	recovery   domain.RecoveryState
	held       []int
	movement   *domain.MarketMovement
	drift      *domain.AllocationDrift
	perf       *domain.Performance
	perfErr    error
	asked      struct {
		window, lookback duration.Duration
	}
}

func (s *monitorStore) GetInstrumentDrawdownState(context.Context, int, decimal.Decimal) (domain.DrawdownState, error) {
	return s.drawdown, nil
}

func (s *monitorStore) GetInstrumentHighState(context.Context, int) (*domain.HighState, error) {
	return s.high, nil
}

func (s *monitorStore) GetPortfolioDrawdownState(context.Context, decimal.Decimal) (domain.DrawdownState, error) {
	return s.pDrawdown, nil
}

func (s *monitorStore) GetPortfolioHighState(context.Context) (*domain.HighState, error) {
	return s.pHigh, nil
}

func (s *monitorStore) GetMarketMovement(context.Context, duration.Duration, decimal.Decimal) (*domain.MarketMovement, error) {
	return s.movement, nil
}

func (s *monitorStore) GetAllocationDrift(context.Context, []domain.AllocationGroup) (*domain.AllocationDrift, error) {
	return s.drift, nil
}

func (s *monitorStore) GetPerformance(context.Context, int, domain.Benchmark, duration.Duration, decimal.Decimal) (*domain.Performance, error) {
	return s.perf, s.perfErr
}

func (s *monitorStore) ListHeldInstrumentIDs(context.Context) ([]int, error) { return s.held, nil }

func (s *monitorStore) GetPriceVolatility(_ context.Context, _ int, window, lookback duration.Duration, _ decimal.Decimal) (*domain.PriceVolatility, error) {
	s.asked.window, s.asked.lookback = window, lookback

	return s.volatility, nil
}

func (s *monitorStore) GetPriceTarget(context.Context, int, decimal.Decimal) (*domain.PriceTarget, error) {
	return s.target, nil
}

type noFX struct{}

func (noFX) Rate(context.Context, decimal.Date) *domain.FXRate { return nil }

func targets(entries ...map[string]any) Params {
	list := make([]any, len(entries))
	for i, entry := range entries {
		list[i] = entry
	}

	return Params{"targets": list}
}

func TestPriceTarget(t *testing.T) {
	reached := &domain.PriceTarget{Date: day("2026-12-01"), Low: "124", High: "126", Close: "125", Reached: true}
	params := targets(map[string]any{"instrument": 4, "price": "125.50", "note": " sell a third "})

	t.Run("a reached target is announced once", func(t *testing.T) {
		sink := &events{}
		m := NewPriceTarget(&monitorStore{target: reached}, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(context.Background(), params))
		require.NoError(t, m.Run(context.Background(), params))
		require.Len(t, sink.recorded, 1)
		require.Equal(t, domain.Events.PriceTarget, sink.recorded[0].Type)
		require.Equal(t, "4@125.5", *sink.recorded[0].Subject)

		var data domain.PriceTargetData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.Equal(t, "BOVA11", data.Name)
		require.Equal(t, "sell a third", data.Note)
		require.Equal(t, decimal.Decimal("125"), data.Close)
	})

	t.Run("nothing to say", func(t *testing.T) {
		for name, target := range map[string]*domain.PriceTarget{
			"no price":    nil,
			"not reached": {Date: day("2026-12-01"), Low: "120", High: "123", Close: "121"},
		} {
			sink := &events{}
			require.NoError(t, NewPriceTarget(&monitorStore{target: target}, instruments{}, sink, noFX{}).Run(context.Background(), params), name)
			require.Empty(t, sink.recorded, name)
		}
	})

	t.Run("an unregistered instrument is skipped", func(t *testing.T) {
		sink := &events{}
		m := NewPriceTarget(&monitorStore{target: reached}, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(context.Background(), targets(map[string]any{"instrument": 99, "price": "1"})))
		require.Empty(t, sink.recorded)
	})

	t.Run("settings", func(t *testing.T) {
		m := NewPriceTarget(nil, nil, nil, nil)
		require.Equal(t, "price.target", m.Name())
		require.NoError(t, m.ValidateParams(params))
		require.NoError(t, m.ValidateParams(targets(
			map[string]any{"instrument": 4, "price": "1"}, map[string]any{"instrument": 4, "price": "2"})))

		for name, bad := range map[string]Params{
			"none":               {},
			"empty":              targets(),
			"zero price":         targets(map[string]any{"instrument": 4, "price": "0"}),
			"negative price":     targets(map[string]any{"instrument": 4, "price": "-1"}),
			"repeated":           targets(map[string]any{"instrument": 4, "price": "1.0"}, map[string]any{"instrument": 4, "price": "1"}),
			"text id":            targets(map[string]any{"instrument": "BOVA11", "price": "1"}),
			"fractional id":      targets(map[string]any{"instrument": 4.5, "price": "1"}),
			"unknown key":        targets(map[string]any{"instrument": 4, "price": "1", "x": 1}),
			"unknown top key":    {"targets": []any{map[string]any{"instrument": 4, "price": "1"}}, "x": 1},
			"missing price":      targets(map[string]any{"instrument": 4}),
			"missing instrument": targets(map[string]any{"price": "1"}),
		} {
			require.Error(t, m.ValidateParams(bad), name)
		}
	})
}

func (s *monitorStore) GetInstrumentRecoveryState(context.Context, int, decimal.Decimal) (domain.RecoveryState, error) {
	return s.recovery, nil
}

func (s *monitorStore) GetPortfolioRecoveryState(context.Context, decimal.Decimal) (domain.RecoveryState, error) {
	return s.recovery, nil
}
