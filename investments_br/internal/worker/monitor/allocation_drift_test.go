package monitor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

func driftOn(side string) *domain.AllocationDrift {
	stay := day("2026-11-17")

	return &domain.AllocationDrift{
		Date: day("2026-12-01"), Unmatched: []string{"instrument 99"},
		Groups: []domain.GroupAllocation{
			{
				Name: "equity", AllocationPercent: "17.5", Side: side, StayStart: &stay,
				Members: []domain.MemberAllocation{{InstrumentID: 4, Name: "BOVA11", AllocationPercent: "10", Value: "1000"}},
			},
			{Name: "fixed-income", AllocationPercent: "60"},
		},
	}
}

func groupsParams() Params {
	return Params{"groups": []any{
		map[string]any{"name": "equity", "instruments": []any{4}, "max_pct": "15"},
		map[string]any{"name": "fixed-income", "classes": []any{"bank_fixed", "CREDIT_SECURITY"}, "min_pct": "50"},
	}}
}

func TestAllocationDrift(t *testing.T) {
	ctx := context.Background()

	t.Run("one event per group outside the band, once for each stay", func(t *testing.T) {
		sink := &events{}
		m := NewAllocationDrift(&monitorStore{drift: driftOn(domain.SideAbove)}, sink, noFX{})

		require.NoError(t, m.Run(ctx, groupsParams()))
		require.NoError(t, m.Run(ctx, groupsParams()))
		require.Len(t, sink.recorded, 1)
		require.Equal(t, domain.Events.AllocationDrift, sink.recorded[0].Type)
		require.Equal(t, "equity@above@2026-11-17", *sink.recorded[0].Subject)

		var data domain.AllocationDriftData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.EqualValues(t, "15", *data.MaxPercent)
		require.Nil(t, data.MinPercent)
		require.Equal(t, "BOVA11", data.Members[0].Name)
	})

	t.Run("nothing to say", func(t *testing.T) {
		for name, drift := range map[string]*domain.AllocationDrift{"no assets": nil, "inside": driftOn("")} {
			sink := &events{}
			require.NoError(t, NewAllocationDrift(&monitorStore{drift: drift}, sink, noFX{}).Run(ctx, groupsParams()), name)
			require.Empty(t, sink.recorded, name)
		}
	})

	t.Run("settings", func(t *testing.T) {
		m := NewAllocationDrift(nil, nil, nil)
		require.Equal(t, "allocation.drift", m.Name())
		require.NoError(t, m.ValidateParams(groupsParams()))
		require.NoError(t, m.ValidateParams(Params{"groups": []any{
			map[string]any{"name": "a", "tax_categories": []any{"cdb"}, "min_pct": "1", "max_pct": "2"},
		}}))

		group := func(fields map[string]any) Params { return Params{"groups": []any{fields}} }

		for name, bad := range map[string]Params{
			"none":              {},
			"unknown key":       {"groups": groupsParams()["groups"], "x": 1},
			"no name":           group(map[string]any{"instruments": []any{4}, "max_pct": "1"}),
			"no members":        group(map[string]any{"name": "a", "max_pct": "1"}),
			"unknown class":     group(map[string]any{"name": "a", "classes": []any{"STOCKS"}, "max_pct": "1"}),
			"held":              group(map[string]any{"name": "a", "instruments": "held", "max_pct": "1"}),
			"text id":           group(map[string]any{"name": "a", "instruments": []any{"BOVA11"}, "max_pct": "1"}),
			"no band":           group(map[string]any{"name": "a", "instruments": []any{4}}),
			"band reversed":     group(map[string]any{"name": "a", "instruments": []any{4}, "min_pct": "5", "max_pct": "1"}),
			"band above 100":    group(map[string]any{"name": "a", "instruments": []any{4}, "max_pct": "101"}),
			"unknown group key": group(map[string]any{"name": "a", "instruments": []any{4}, "max_pct": "1", "x": 1}),
			"repeated name": {"groups": []any{
				map[string]any{"name": "a", "instruments": []any{4}, "max_pct": "1"},
				map[string]any{"name": "a", "instruments": []any{5}, "max_pct": "1"},
			}},
			"id in two groups": {"groups": []any{
				map[string]any{"name": "a", "instruments": []any{4}, "max_pct": "1"},
				map[string]any{"name": "b", "instruments": []any{4}, "max_pct": "1"},
			}},
		} {
			require.Error(t, m.ValidateParams(bad), name)
		}
	})
}
