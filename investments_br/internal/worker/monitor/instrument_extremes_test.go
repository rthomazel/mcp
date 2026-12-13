package monitor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

func drawdownState(levels ...domain.DrawdownLevel) domain.DrawdownState {
	return domain.DrawdownState{
		Date: day("2026-12-01"), Value: "88", DrawdownPercent: "-12", HighDate: day("2026-06-01"), HighValue: "100", Levels: levels,
	}
}

func TestInstrumentDrawdown(t *testing.T) {
	ctx := context.Background()
	params := Params{"increment_pct": "5", "instruments": []any{4}}
	levels := []domain.DrawdownLevel{{Level: "-5", CrossedOn: day("2026-11-20")}, {Level: "-10", CrossedOn: day("2026-11-25")}}

	t.Run("one event for the deepest level", func(t *testing.T) {
		sink := &events{}
		m := NewInstrumentDrawdown(&monitorStore{drawdown: drawdownState(levels...)}, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(ctx, params))
		require.NoError(t, m.Run(ctx, params))
		require.Len(t, sink.recorded, 1)
		require.Equal(t, "4@-10@2026-11-25", *sink.recorded[0].Subject)

		var data domain.InstrumentDrawdownData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.Equal(t, "BOVA11", data.Name)
		require.EqualValues(t, "-10", data.Level)
		require.EqualValues(t, "100", data.HighClose)
	})

	t.Run("held instruments", func(t *testing.T) {
		sink := &events{}
		m := NewInstrumentDrawdown(&monitorStore{drawdown: drawdownState(levels[:1]...), held: []int{4, 7}}, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(ctx, Params{"increment_pct": "5", "held_instruments": true}))
		require.Len(t, sink.recorded, 2)
		require.Equal(t, "7@-5@2026-11-20", *sink.recorded[1].Subject)
	})

	t.Run("held and listed instruments are each watched once", func(t *testing.T) {
		sink := &events{}
		m := NewInstrumentDrawdown(&monitorStore{drawdown: drawdownState(levels[:1]...), held: []int{4, 7}}, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(ctx, Params{"increment_pct": "5", "held_instruments": true, "instruments": []any{7, 9}}))
		require.Len(t, sink.recorded, 3, "7 and 9 listed, 4 held, 7 not repeated")
	})

	t.Run("nothing to say", func(t *testing.T) {
		sink := &events{}
		require.NoError(t, NewInstrumentDrawdown(&monitorStore{drawdown: drawdownState()}, instruments{}, sink, noFX{}).Run(ctx, params))
		require.Empty(t, sink.recorded)

		require.NoError(t, NewInstrumentDrawdown(&monitorStore{drawdown: drawdownState(levels...)}, instruments{}, sink, noFX{}).
			Run(ctx, Params{"increment_pct": "5", "instruments": []any{99}}))
		require.Empty(t, sink.recorded, "an unregistered instrument is skipped")
	})

	t.Run("settings", func(t *testing.T) {
		m := NewInstrumentDrawdown(nil, nil, nil, nil)
		require.Equal(t, "instrument.drawdown", m.Name())
		require.NoError(t, m.ValidateParams(params))

		for name, bad := range map[string]Params{
			"none":            {},
			"no increment":    {"instruments": []any{4}},
			"zero increment":  {"increment_pct": "0", "instruments": []any{4}},
			"no instruments":  {"increment_pct": "5"},
			"text instrument": {"increment_pct": "5", "instruments": []any{"BOVA11"}},
			"unknown key":     {"increment_pct": "5", "instruments": []any{4}, "x": 1},
		} {
			require.Error(t, m.ValidateParams(bad), name)
		}
	})
}

func TestInstrumentATH(t *testing.T) {
	ctx := context.Background()
	params := Params{"interval": "15d", "instruments": []any{4}}
	high := &domain.HighState{
		Date: day("2026-12-01"), Value: "110", NewHigh: true,
		Previous: &domain.Extreme{Date: day("2026-06-01"), Value: "100"}, IncreasePercent: "10",
	}

	t.Run("a new high is announced once", func(t *testing.T) {
		sink := &events{}
		m := NewInstrumentATH(&monitorStore{high: high}, instruments{}, sink, noFX{})

		require.NoError(t, m.Run(ctx, params))
		require.NoError(t, m.Run(ctx, params))
		require.Len(t, sink.recorded, 1)
		require.Equal(t, "4@2026-12-01", *sink.recorded[0].Subject)
	})

	t.Run("the interval holds a repeat back", func(t *testing.T) {
		sink := &events{last: map[string]string{"4@": "2026-11-20"}}

		require.NoError(t, NewInstrumentATH(&monitorStore{high: high}, instruments{}, sink, noFX{}).Run(ctx, params))
		require.Empty(t, sink.recorded)

		sink = &events{last: map[string]string{"4@": "2026-11-10"}}
		require.NoError(t, NewInstrumentATH(&monitorStore{high: high}, instruments{}, sink, noFX{}).Run(ctx, params))
		require.Len(t, sink.recorded, 1)

		var data domain.InstrumentATHData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.Equal(t, day("2026-11-10"), *data.LastAnnouncedDate)
	})

	t.Run("nothing to say", func(t *testing.T) {
		notHigh := *high
		notHigh.NewHigh = false

		for name, state := range map[string]*domain.HighState{"no price": nil, "not a high": &notHigh} {
			sink := &events{}
			require.NoError(t, NewInstrumentATH(&monitorStore{high: state}, instruments{}, sink, noFX{}).Run(ctx, params), name)
			require.Empty(t, sink.recorded, name)
		}
	})

	t.Run("settings", func(t *testing.T) {
		m := NewInstrumentATH(nil, nil, nil, nil)
		require.Equal(t, "instrument.ath", m.Name())
		require.NoError(t, m.ValidateParams(Params{"held_instruments": true}))
		require.NoError(t, m.ValidateParams(Params{"held_instruments": true, "instruments": []any{4}}))

		for name, bad := range map[string]Params{
			"none":         {},
			"held off":     {"held_instruments": false},
			"held text":    {"held_instruments": "true", "instruments": []any{4}},
			"former word":  {"instruments": "held"},
			"bad interval": {"interval": "soon", "instruments": []any{4}},
			"unknown key":  {"instruments": []any{4}, "x": 1},
			"empty list":   {"instruments": []any{}},
		} {
			require.Error(t, m.ValidateParams(bad), name)
		}
	})
}
