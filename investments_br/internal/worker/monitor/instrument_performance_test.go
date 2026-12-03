package monitor

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

func performanceResult(up, down bool) *domain.Performance {
	return &domain.Performance{
		Date: day("2026-12-01"), StartDate: day("2026-11-02"), Close: "125", Return: "5", BenchmarkReturn: "1", Spread: "4",
		AtLeastUp: up, AtLeastDown: down,
	}
}

func performanceParams(extra map[string]any) Params {
	params := Params{"instruments": []any{
		map[string]any{"instrument": 4, "benchmark": "cdi", "spread_pct": "2"},
		map[string]any{"instrument": 7, "benchmark": 4, "spread_pct": "5", "direction": "down"},
	}}
	for key, value := range extra {
		params[key] = value
	}

	return params
}

func TestInstrumentPerformance(t *testing.T) {
	ctx := context.Background()

	t.Run("records the reached side with its benchmark", func(t *testing.T) {
		store, sink := &monitorStore{perf: performanceResult(true, false)}, &events{}
		m := NewInstrumentPerformance(store, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(ctx, performanceParams(nil)))
		require.Len(t, sink.recorded, 1, "instrument 7 watches down only, and the gap is up")
		require.Equal(t, domain.Events.InstrumentPerf, sink.recorded[0].Type)
		require.Equal(t, "4@2026-12-01@up", *sink.recorded[0].Subject)

		var data domain.InstrumentPerformanceData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.Equal(t, "CDI", data.Benchmark)
		require.Equal(t, "30d", data.Window)
		require.EqualValues(t, "4", data.Spread)
		require.EqualValues(t, "2", data.Threshold)
	})

	t.Run("an instrument benchmark is named", func(t *testing.T) {
		sink := &events{}
		m := NewInstrumentPerformance(&monitorStore{perf: performanceResult(false, true)}, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(ctx, performanceParams(nil)))
		require.Len(t, sink.recorded, 2, "both entries watch down")
		require.Equal(t, "4@2026-12-01@down", *sink.recorded[0].Subject)
		require.Equal(t, "7@2026-12-01@down", *sink.recorded[1].Subject)

		var data domain.InstrumentPerformanceData
		require.NoError(t, json.Unmarshal(sink.recorded[1].Data, &data))
		require.Equal(t, "BOVA11", data.Benchmark)
	})

	t.Run("the interval holds a repeat back", func(t *testing.T) {
		sink := &events{last: map[string]string{"4@": "2026-11-28"}}
		m := NewInstrumentPerformance(&monitorStore{perf: performanceResult(true, false)}, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(ctx, performanceParams(nil)))
		require.Empty(t, sink.recorded, "seven days by default")
	})

	t.Run("nothing to say", func(t *testing.T) {
		for name, store := range map[string]*monitorStore{
			"no price":       {},
			"below":          {perf: performanceResult(false, false)},
			"rates missing":  {perfErr: domain.ErrMissingRates},
			"benchmark gone": {perfErr: domain.ErrInstrumentNotFound},
		} {
			sink := &events{}
			require.NoError(t, NewInstrumentPerformance(store, instruments{}, sink, noFX{}).Run(ctx, performanceParams(nil)), name)
			require.Empty(t, sink.recorded, name)
		}
	})

	t.Run("a failure is reported", func(t *testing.T) {
		m := NewInstrumentPerformance(&monitorStore{perfErr: errors.New("down")}, instruments{}, &events{}, noFX{})
		require.Error(t, m.Run(ctx, performanceParams(nil)))
	})

	t.Run("settings", func(t *testing.T) {
		m := NewInstrumentPerformance(nil, nil, nil, nil)
		require.Equal(t, "instrument.performance", m.Name())
		require.NoError(t, m.ValidateParams(performanceParams(map[string]any{"window": "90d", "interval": "14d"})))

		entry := func(fields map[string]any) Params { return Params{"instruments": []any{fields}} }

		for name, bad := range map[string]Params{
			"none":              {},
			"unknown key":       performanceParams(map[string]any{"x": 1}),
			"bad window":        performanceParams(map[string]any{"window": "x"}),
			"no benchmark":      entry(map[string]any{"instrument": 4, "spread_pct": "2"}),
			"unknown index":     entry(map[string]any{"instrument": 4, "benchmark": "IBOV", "spread_pct": "2"}),
			"itself":            entry(map[string]any{"instrument": 4, "benchmark": 4, "spread_pct": "2"}),
			"fractional bench":  entry(map[string]any{"instrument": 4, "benchmark": 4.5, "spread_pct": "2"}),
			"no spread":         entry(map[string]any{"instrument": 4, "benchmark": "CDI"}),
			"zero spread":       entry(map[string]any{"instrument": 4, "benchmark": "CDI", "spread_pct": "0"}),
			"bad direction":     entry(map[string]any{"instrument": 4, "benchmark": "CDI", "spread_pct": "2", "direction": "x"}),
			"text instrument":   entry(map[string]any{"instrument": "BOVA11", "benchmark": "CDI", "spread_pct": "2"}),
			"unknown entry key": entry(map[string]any{"instrument": 4, "benchmark": "CDI", "spread_pct": "2", "x": 1}),
			"repeated": {"instruments": []any{
				map[string]any{"instrument": 4, "benchmark": "CDI", "spread_pct": "2"},
				map[string]any{"instrument": 4, "benchmark": "SELIC", "spread_pct": "2"},
			}},
		} {
			require.Error(t, m.ValidateParams(bad), name)
		}
	})
}
