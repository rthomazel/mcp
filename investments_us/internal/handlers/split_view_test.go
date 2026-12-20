package handlers

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

func TestTransactionViewCarriesThePriceCheckOfASplitOnly(t *testing.T) {
	matched := time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)
	instrument := domain.Instrument{Symbol: "AAA", Exchange: "NYSE"}

	split := toTransactionView(domain.Transaction{
		EventType: domain.EventSplit, EffectiveDate: matched.AddDate(0, 0, -1),
		PriceCheck: &domain.SplitCheck{Outcome: domain.SplitMisdated, Ratio: "3.000000", MatchedDate: &matched},
	}, instrument)
	require.NotNil(t, split.PriceCheck)
	assert.Equal(t, domain.SplitMisdated, split.PriceCheck.Outcome)
	assert.Equal(t, "3.000000", *split.PriceCheck.Ratio)
	assert.Equal(t, "2026-11-05", *split.PriceCheck.MatchedDate)

	buy, err := json.Marshal(toTransactionView(domain.Transaction{EventType: domain.EventBuy}, instrument))
	require.NoError(t, err)
	assert.NotContains(t, string(buy), "price_check")
}

func TestStatusViewHasNoSplitList(t *testing.T) {
	status := domain.Status{Splits: []domain.SplitCheck{{Symbol: "AAA", Outcome: domain.SplitNoMatch}}}
	status.Summarize()

	body, err := json.Marshal(toStatusView(status))
	require.NoError(t, err)
	assert.NotContains(t, string(body), `"splits"`)
	assert.Contains(t, string(body), "1 recorded split needs attention")
}
