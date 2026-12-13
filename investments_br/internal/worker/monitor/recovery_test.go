package monitor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

func recoveryState() domain.RecoveryState {
	return domain.RecoveryState{
		Date: day("2026-12-07"), Value: "960000", DrawdownPercent: "-4", HighDate: day("2026-11-01"), HighValue: "1000000",
		LowDate: day("2026-11-20"), LowValue: "888000", LowPercent: "-11.2", Level: "-6", RecoveredOn: day("2026-12-05"),
	}
}

func TestPortfolioRecovery(t *testing.T) {
	ctx := context.Background()
	params := Params{"increment_pct": "3"}

	t.Run("one event for the recovered level, once", func(t *testing.T) {
		sink := &events{}
		m := NewPortfolioRecovery(&monitorStore{recovery: recoveryState()}, sink, noFX{})

		require.Equal(t, "portfolio.recovery", m.Name())
		require.NoError(t, m.Run(ctx, params))
		require.NoError(t, m.Run(ctx, params))
		require.Len(t, sink.recorded, 1)
		require.Equal(t, domain.Events.PortfolioRecovery, sink.recorded[0].Type)
		require.Equal(t, "-6@2026-12-05", *sink.recorded[0].Subject)

		var data domain.PortfolioRecoveryData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.EqualValues(t, "960000", data.Value)
		require.EqualValues(t, "-11.2", data.LowPercent)
	})

	t.Run("nothing to say", func(t *testing.T) {
		sink := &events{}

		require.NoError(t, NewPortfolioRecovery(&monitorStore{}, sink, noFX{}).Run(ctx, params))
		require.Empty(t, sink.recorded)
	})

	t.Run("settings", func(t *testing.T) {
		m := NewPortfolioRecovery(nil, nil, nil)

		require.NoError(t, m.ValidateParams(params))
		require.Error(t, m.ValidateParams(Params{}))
		require.Error(t, m.ValidateParams(Params{"increment_pct": "0"}))
		require.Error(t, m.ValidateParams(Params{"increment_pct": "3", "interval": "5d"}))
	})
}

func TestInstrumentRecovery(t *testing.T) {
	ctx := context.Background()
	params := Params{"increment_pct": "5", "instruments": []any{4}}

	t.Run("one event for the recovered level", func(t *testing.T) {
		sink := &events{}
		m := NewInstrumentRecovery(&monitorStore{recovery: recoveryState()}, instruments{}, sink, noFX{})

		require.Equal(t, "instrument.recovery", m.Name())
		require.NoError(t, m.Run(ctx, params))
		require.Len(t, sink.recorded, 1)
		require.Equal(t, "4@-6@2026-12-05", *sink.recorded[0].Subject)

		var data domain.InstrumentRecoveryData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.Equal(t, "BOVA11", data.Name)
	})

	t.Run("nothing to say or unregistered", func(t *testing.T) {
		sink := &events{}

		require.NoError(t, NewInstrumentRecovery(&monitorStore{}, instruments{}, sink, noFX{}).Run(ctx, params))
		require.NoError(t, NewInstrumentRecovery(&monitorStore{recovery: recoveryState()}, instruments{}, sink, noFX{}).
			Run(ctx, Params{"increment_pct": "5", "instruments": []any{99}}))
		require.Empty(t, sink.recorded)
	})

	t.Run("settings", func(t *testing.T) {
		m := NewInstrumentRecovery(nil, nil, nil, nil)

		require.NoError(t, m.ValidateParams(params))
		require.Error(t, m.ValidateParams(Params{"increment_pct": "5"}))
	})
}
