package monitor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

func decimalPointer(text string) *decimal.Decimal {
	value := decimal.Decimal(text)

	return &value
}

func volatilityResult(up, down bool) *domain.PriceVolatility {
	return &domain.PriceVolatility{
		Date: day("2026-12-01"), StartDate: day("2026-11-30"), MovePercent: "2.4", Moves: 60, Close: "125",
		VolatilityPercent: decimalPointer("1"), Variation: decimalPointer("2.4"), AtLeastUp: up, AtLeastDown: down,
	}
}

func volatilityParams(extra map[string]any) Params {
	params := Params{"instruments": []any{
		map[string]any{"instrument": 4, "variation_std_dev": "2", "direction": "up"},
		map[string]any{"instrument": 7, "variation_std_dev": "3"},
	}}
	for key, value := range extra {
		params[key] = value
	}

	return params
}

func TestPriceVolatility(t *testing.T) {
	ctx := context.Background()

	t.Run("records the reached side", func(t *testing.T) {
		store, sink := &monitorStore{volatility: volatilityResult(true, false)}, &events{}
		m := NewPriceVolatility(store, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(ctx, volatilityParams(nil)))
		require.Equal(t, 1, store.asked.window.Days)
		require.Equal(t, 3, store.asked.lookback.Months, "the default look-back")
		require.Len(t, sink.recorded, 2, "both instruments reached up; only the first watches only up")
		require.Equal(t, domain.Events.PriceVolatility, sink.recorded[0].Type)
		require.Equal(t, "4@2026-12-01@up", *sink.recorded[0].Subject)
		require.Equal(t, "7@2026-12-01@up", *sink.recorded[1].Subject)

		var data domain.PriceVolatilityData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.Equal(t, "BOVA11", data.Name)
		require.Equal(t, "1d", data.Window)
		require.Equal(t, "3mo", data.Lookback)
		require.Equal(t, decimal.Decimal("125"), data.Close)
	})

	t.Run("a move below the minimum is not announced", func(t *testing.T) {
		small := volatilityResult(true, false)
		small.MovePercent = "0.1"
		sink := &events{}
		m := NewPriceVolatility(&monitorStore{volatility: small}, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(ctx, volatilityParams(nil)))
		require.Empty(t, sink.recorded)
	})

	t.Run("a side that is not watched is not announced", func(t *testing.T) {
		sink := &events{}
		m := NewPriceVolatility(&monitorStore{volatility: volatilityResult(false, true)}, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(ctx, volatilityParams(nil)))
		require.Len(t, sink.recorded, 1)
		require.Equal(t, "7@2026-12-01@down", *sink.recorded[0].Subject)
	})

	t.Run("nothing to say", func(t *testing.T) {
		few := volatilityResult(true, false)
		few.Moves = 19
		flat := volatilityResult(true, false)
		flat.VolatilityPercent, flat.Variation = nil, nil

		for name, result := range map[string]*domain.PriceVolatility{
			"no price": nil, "below the threshold": volatilityResult(false, false), "few moves": few, "no volatility": flat,
		} {
			sink := &events{}
			require.NoError(t, NewPriceVolatility(&monitorStore{volatility: result}, instruments{}, sink, noFX{}).Run(ctx, volatilityParams(nil)), name)
			require.Empty(t, sink.recorded, name)
		}
	})

	t.Run("the interval holds a repeat back", func(t *testing.T) {
		sink := &events{last: map[string]string{"4@": "2026-11-30"}}
		m := NewPriceVolatility(&monitorStore{volatility: volatilityResult(true, false)}, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(ctx, volatilityParams(map[string]any{"interval": "3d"})))
		require.Len(t, sink.recorded, 1, "instrument 4 is inside its interval, 7 has no earlier event")
		require.Equal(t, "7@2026-12-01@up", *sink.recorded[0].Subject)
	})

	t.Run("settings", func(t *testing.T) {
		m := NewPriceVolatility(nil, nil, nil, nil)
		require.Equal(t, "price.volatility", m.Name())
		require.NoError(t, m.ValidateParams(volatilityParams(map[string]any{"window": "1w", "lookback": "6mo", "interval": "2d"})))

		entry := func(fields map[string]any) Params { return Params{"instruments": []any{fields}} }

		for name, bad := range map[string]Params{
			"none":               {},
			"lookback too short": volatilityParams(map[string]any{"window": "1mo", "lookback": "1w"}),
			"unknown key":        volatilityParams(map[string]any{"x": 1}),
			"text id":            entry(map[string]any{"instrument": "BOVA11", "variation_std_dev": "2"}),
			"no threshold":       entry(map[string]any{"instrument": 4}),
			"zero threshold":     entry(map[string]any{"instrument": 4, "variation_std_dev": "0"}),
			"bad direction":      entry(map[string]any{"instrument": 4, "variation_std_dev": "2", "direction": "sideways"}),
			"unknown entry key":  entry(map[string]any{"instrument": 4, "variation_std_dev": "2", "x": 1}),
			"repeated": {"instruments": []any{
				map[string]any{"instrument": 4, "variation_std_dev": "2"}, map[string]any{"instrument": 4, "variation_std_dev": "3"},
			}},
		} {
			require.Error(t, m.ValidateParams(bad), name)
		}
	})
}
