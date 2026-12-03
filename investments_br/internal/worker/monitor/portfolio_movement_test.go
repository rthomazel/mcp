package monitor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

func movementResult(up, down bool) *domain.MarketMovement {
	return &domain.MarketMovement{
		StartDate: day("2026-11-30"), EndDate: day("2026-12-01"), StartValue: "2000", EndValue: "2600", Market: "50",
		MarketPercent: decimalPointer("2.5"), Trades: "550", AtLeastUp: up, AtLeastDown: down,
		Gainers: []domain.Contributor{{InstrumentID: 4, Name: "BOVA11", Movement: "100"}}, Losers: []domain.Contributor{},
	}
}

func TestPortfolioMovement(t *testing.T) {
	ctx := context.Background()
	params := Params{"variation_pct": "2"}

	t.Run("records the reached side once", func(t *testing.T) {
		sink := &events{}
		m := NewPortfolioMovement(&monitorStore{movement: movementResult(true, false)}, sink, noFX{})

		require.NoError(t, m.Run(ctx, params))
		require.NoError(t, m.Run(ctx, params))
		require.Len(t, sink.recorded, 1)
		require.Equal(t, "2026-12-01@up", *sink.recorded[0].Subject)

		var data domain.PortfolioMovementData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.Equal(t, "1d", data.Window)
		require.EqualValues(t, "550", data.Trades)
		require.Len(t, data.Gainers, 1)
	})

	t.Run("direction and interval", func(t *testing.T) {
		sink := &events{}
		m := NewPortfolioMovement(&monitorStore{movement: movementResult(true, false)}, sink, noFX{})
		require.NoError(t, m.Run(ctx, Params{"variation_pct": "2", "direction": "down"}))
		require.Empty(t, sink.recorded, "up is not watched")

		sink = &events{last: map[string]string{"": "2026-11-30"}}
		m = NewPortfolioMovement(&monitorStore{movement: movementResult(true, false)}, sink, noFX{})
		require.NoError(t, m.Run(ctx, Params{"variation_pct": "2", "interval": "3d"}))
		require.Empty(t, sink.recorded, "the last event is inside the interval")
	})

	t.Run("nothing to say", func(t *testing.T) {
		for name, movement := range map[string]*domain.MarketMovement{"no snapshots": nil, "below": movementResult(false, false)} {
			sink := &events{}
			require.NoError(t, NewPortfolioMovement(&monitorStore{movement: movement}, sink, noFX{}).Run(ctx, params), name)
			require.Empty(t, sink.recorded, name)
		}
	})

	t.Run("settings", func(t *testing.T) {
		m := NewPortfolioMovement(nil, nil, nil)
		require.Equal(t, "portfolio.movement", m.Name())
		require.NoError(t, m.ValidateParams(Params{"variation_pct": "3", "direction": "both", "window": "1w", "interval": "2d"}))

		for name, bad := range map[string]Params{
			"none": {}, "zero": {"variation_pct": "0"}, "bad direction": {"variation_pct": "1", "direction": "x"},
			"bad window": {"variation_pct": "1", "window": "x"}, "unknown key": {"variation_pct": "1", "x": 1},
		} {
			require.Error(t, m.ValidateParams(bad), name)
		}
	})
}
