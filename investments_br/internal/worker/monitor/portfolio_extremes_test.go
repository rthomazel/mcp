package monitor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

func TestPortfolioDrawdown(t *testing.T) {
	ctx := context.Background()
	params := Params{"increment_pct": "3"}
	levels := []domain.DrawdownLevel{{Level: "-3", CrossedOn: day("2026-11-20")}, {Level: "-6", CrossedOn: day("2026-11-25")}}
	state := domain.DrawdownState{
		Date: day("2026-12-01"), Value: "910000", DrawdownPercent: "-9", HighDate: day("2026-06-01"), HighValue: "1000000", Levels: levels,
	}

	t.Run("one event for the deepest level, once", func(t *testing.T) {
		sink := &events{}
		m := NewPortfolioDrawdown(&monitorStore{pDrawdown: state}, sink, noFX{})

		require.NoError(t, m.Run(ctx, params))
		require.NoError(t, m.Run(ctx, params))
		require.Len(t, sink.recorded, 1)
		require.Equal(t, "-6@2026-11-25", *sink.recorded[0].Subject)

		var data domain.PortfolioDrawdownData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.EqualValues(t, "-6", data.Level)
		require.EqualValues(t, "910000", data.Value)
		require.EqualValues(t, "1000000", data.HighValue)
		require.Equal(t, domain.Events.PortfolioDrawdown, sink.recorded[0].Type)
	})

	t.Run("nothing to say", func(t *testing.T) {
		sink := &events{}
		empty := state
		empty.Levels = nil

		require.NoError(t, NewPortfolioDrawdown(&monitorStore{pDrawdown: empty}, sink, noFX{}).Run(ctx, params))
		require.Empty(t, sink.recorded)
	})

	t.Run("settings", func(t *testing.T) {
		m := NewPortfolioDrawdown(nil, nil, nil)
		require.Equal(t, "portfolio.drawdown", m.Name())
		require.NoError(t, m.ValidateParams(params))

		for name, bad := range map[string]Params{
			"none":           {},
			"zero increment": {"increment_pct": "0"},
			"negative":       {"increment_pct": "-3"},
			"unknown key":    {"increment_pct": "3", "instruments": "held"},
		} {
			require.Error(t, m.ValidateParams(bad), name)
		}
	})
}

func TestPortfolioATH(t *testing.T) {
	ctx := context.Background()
	params := Params{"interval": "15d"}
	high := &domain.HighState{
		Date: day("2026-12-01"), Value: "1100000", NewHigh: true,
		Previous: &domain.Extreme{Date: day("2026-06-01"), Value: "1000000"}, Increase: "100000", IncreasePercent: "10",
	}

	t.Run("a new high is announced once", func(t *testing.T) {
		sink := &events{}
		m := NewPortfolioATH(&monitorStore{pHigh: high}, sink, noFX{})

		require.NoError(t, m.Run(ctx, params))
		require.NoError(t, m.Run(ctx, params))
		require.Len(t, sink.recorded, 1)
		require.Equal(t, "2026-12-01", *sink.recorded[0].Subject)
		require.Equal(t, domain.Events.PortfolioATH, sink.recorded[0].Type)
		require.JSONEq(t, `"100000"`, string(payloadField(t, sink.recorded[0].Data, "increase")))
	})

	t.Run("the interval holds a repeat back", func(t *testing.T) {
		sink := &events{last: map[string]string{"": "2026-11-20"}}
		require.NoError(t, NewPortfolioATH(&monitorStore{pHigh: high}, sink, noFX{}).Run(ctx, params))
		require.Empty(t, sink.recorded)

		sink = &events{last: map[string]string{"": "2026-11-10"}}
		require.NoError(t, NewPortfolioATH(&monitorStore{pHigh: high}, sink, noFX{}).Run(ctx, params))
		require.Len(t, sink.recorded, 1)

		var data domain.PortfolioATHData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.Equal(t, day("2026-11-10"), *data.LastAnnouncedDate)
		require.EqualValues(t, "1100000", data.Value)
	})

	t.Run("nothing to say", func(t *testing.T) {
		notHigh := *high
		notHigh.NewHigh = false

		for name, state := range map[string]*domain.HighState{"no snapshot": nil, "not a high": &notHigh} {
			sink := &events{}
			require.NoError(t, NewPortfolioATH(&monitorStore{pHigh: state}, sink, noFX{}).Run(ctx, params), name)
			require.Empty(t, sink.recorded, name)
		}
	})

	t.Run("settings", func(t *testing.T) {
		m := NewPortfolioATH(nil, nil, nil)
		require.Equal(t, "portfolio.ath", m.Name())
		require.NoError(t, m.ValidateParams(Params{}), "the interval is optional")
		require.NoError(t, m.ValidateParams(params))

		for name, bad := range map[string]Params{
			"bare number": {"interval": 15},
			"unknown key": {"instruments": "held"},
		} {
			require.Error(t, m.ValidateParams(bad), name)
		}
	})
}

// payloadField reads one top-level field of a payload as JSON.
func payloadField(t *testing.T, data []byte, field string) json.RawMessage {
	t.Helper()

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &fields))

	return fields[field]
}
