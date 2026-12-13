package monitor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

func TestTaxBandStep(t *testing.T) {
	ctx := context.Background()
	today := day("2026-12-03")
	rules := domain.DefaultTaxRules()
	list := holdingInstruments{list: []domain.Instrument{
		{ID: 1, Name: "CDB A", TaxCategory: "REGRESSIVE"},
		{ID: 2, Name: "LCA", TaxCategory: "EXEMPT"},
		{ID: 3, Name: "Equity fund", TaxCategory: "FUND_EQUITY"},
	}}

	lot := func(id int64, daysHeld int, gain string) domain.LotTax {
		return domain.LotTax{LotID: id, OpenedOn: today.AddDate(0, 0, -daysHeld), DaysHeld: daysHeld, Gain: decimalText(gain), Credit: "0"}
	}
	valuation := func(id int, lots ...domain.LotTax) domain.Valuation {
		v := held(id, domain.MethodAccrual)
		v.Lots = lots

		return v
	}
	run := func(params Params, valuations ...domain.Valuation) *events {
		sink := &events{}
		m := NewTaxBandStep(holdingValuations{valuations: valuations}, list, rules, sink, noFX{}, func() decimal.Date { return today })
		require.NoError(t, m.Run(ctx, params))

		return sink
	}

	t.Run("a lot five days from a lower band", func(t *testing.T) {
		sink := run(Params{}, valuation(1, lot(7, 176, "1000")))
		require.Len(t, sink.recorded, 1)
		require.Equal(t, domain.Events.TaxBandStep, sink.recorded[0].Type)
		require.Equal(t, "7@2026-12-08", *sink.recorded[0].Subject, "the 181st day")

		var data domain.TaxBandStepData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.Equal(t, "CDB A", data.Name)
		require.Equal(t, 5, data.DaysAway)
		require.EqualValues(t, "22.5", data.RateNow)
		require.EqualValues(t, "20", data.RateAfter)
		require.EqualValues(t, "225", data.TaxNow)
		require.EqualValues(t, "200", data.TaxAfter)
		require.EqualValues(t, "25", data.Saving)
	})

	t.Run("the transaction tax ends on the thirtieth day", func(t *testing.T) {
		sink := run(Params{}, valuation(1, lot(8, 25, "1000")))
		require.Len(t, sink.recorded, 1)

		var data domain.TaxBandStepData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.Equal(t, 5, data.DaysAway)
		require.EqualValues(t, "16", data.IOFNow)
		require.EqualValues(t, "0", data.IOFAfter)
		require.EqualValues(t, "349", data.TaxNow, "160 of transaction tax and 22.5% of the other 840")
		require.EqualValues(t, "225", data.TaxAfter)
		require.EqualValues(t, "124", data.Saving)
	})

	t.Run("announced once for each step", func(t *testing.T) {
		sink := &events{}
		m := NewTaxBandStep(holdingValuations{valuations: []domain.Valuation{valuation(1, lot(7, 176, "1000"))}}, list, rules, sink, noFX{},
			func() decimal.Date { return today })

		require.NoError(t, m.Run(ctx, Params{}))
		require.NoError(t, m.Run(ctx, Params{}))
		require.Len(t, sink.recorded, 1)
	})

	t.Run("nothing to announce", func(t *testing.T) {
		for name, valuations := range map[string][]domain.Valuation{
			"step beyond the days": {valuation(1, lot(1, 100, "1000"))},
			"last band":            {valuation(1, lot(2, 800, "1000"))},
			"no gain":              {valuation(1, lot(3, 176, "0"))},
			"a loss":               {valuation(1, lot(4, 176, "-50"))},
			"exempt":               {valuation(2, lot(5, 176, "1000"))},
			"a single band":        {valuation(3, lot(6, 176, "1000"))},
			"no lots":              {valuation(1)},
			"net withheld":         {func() domain.Valuation { v := valuation(1, lot(9, 176, "1000")); v.NetWithheld = "no rule"; return v }()},
			"not held":             {func() domain.Valuation { v := valuation(1, lot(9, 176, "1000")); v.GrossValue = "0.01"; return v }()},
			"unknown tax category": {valuation(9, lot(9, 176, "1000"))},
			"liability (not an asset)": {func() domain.Valuation {
				v := valuation(1, lot(9, 176, "1000"))
				v.Class = domain.ClassLiability
				return v
			}()},
		} {
			require.Empty(t, run(Params{}, valuations...).recorded, name)
		}
	})

	t.Run("days and the least saving", func(t *testing.T) {
		// 25 saved in 5 days
		require.Empty(t, run(Params{"days": 4}, valuation(1, lot(7, 176, "1000"))).recorded)
		require.Len(t, run(Params{"days": 5}, valuation(1, lot(7, 176, "1000"))).recorded, 1)
		require.Len(t, run(Params{"min_saving": "25"}, valuation(1, lot(7, 176, "1000"))).recorded, 1)
		require.Empty(t, run(Params{"min_saving": "25.01"}, valuation(1, lot(7, 176, "1000"))).recorded)
	})

	t.Run("instruments", func(t *testing.T) {
		both := []domain.Valuation{valuation(1, lot(7, 176, "1000")), valuation(3, lot(6, 176, "1000"))}
		require.Empty(t, run(Params{"instruments": []any{3}}, both...).recorded)
		require.Len(t, run(Params{"instruments": []any{1}}, both...).recorded, 1)
		require.Len(t, run(Params{"held_instruments": true}, both...).recorded, 1)
	})

	t.Run("settings", func(t *testing.T) {
		m := NewTaxBandStep(nil, nil, nil, nil, nil, nil)
		require.Equal(t, "tax.band_step", m.Name())
		require.NoError(t, m.ValidateParams(Params{}))
		require.NoError(t, m.ValidateParams(Params{"days": 7, "min_saving": "20", "held_instruments": true}))

		for name, bad := range map[string]Params{
			"zero days":       {"days": 0},
			"text days":       {"days": "7"},
			"negative saving": {"min_saving": "-1"},
			"text saving":     {"min_saving": "lots"},
			"unknown key":     {"window": "7d"},
			"bad instruments": {"instruments": []any{}},
			"former word":     {"instruments": "held"},
			"held off":        {"held_instruments": false},
		} {
			require.Error(t, m.ValidateParams(bad), name)
		}
	})
}

func decimalText(text string) decimal.Decimal { return decimal.Decimal(text) }
