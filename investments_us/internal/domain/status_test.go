package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSummarizeGivesOneHintForSplitsNeedingAttention(t *testing.T) {
	recorded := time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)
	matched := recorded.AddDate(0, 0, 1)
	status := Status{Splits: []SplitCheck{
		{Symbol: "AAA", EffectiveDate: recorded, Outcome: SplitMisdated, MatchedDate: &matched},
		{Symbol: "BBB", EffectiveDate: recorded, Outcome: SplitNoMatch},
		{Symbol: "CCC", EffectiveDate: recorded, Outcome: SplitUnverified},
	}}

	status.Summarize()

	assert.False(t, status.Healthy)
	assert.Len(t, status.Reasons, 1)
	assert.Contains(t, status.Reasons[0], "2 recorded splits need attention")
	assert.Contains(t, status.Reasons[0], "list_transactions")
}

func TestSummarizeNamesASingleSplitInTheSingular(t *testing.T) {
	status := Status{Splits: []SplitCheck{{Symbol: "AAA", Outcome: SplitNoMatch}}}

	status.Summarize()

	assert.Contains(t, status.Reasons[0], "1 recorded split needs attention")
}

func TestSummarizeIgnoresAnUnverifiedSplit(t *testing.T) {
	status := Status{Splits: []SplitCheck{{Symbol: "CCC", Outcome: SplitUnverified}}}

	status.Summarize()

	assert.True(t, status.Healthy)
	assert.Empty(t, status.Reasons)
}
