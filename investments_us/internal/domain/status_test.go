package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSummarizeReportsMisdatedAndUnmatchedSplitsButNotUnverifiedOnes(t *testing.T) {
	recorded := time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)
	matched := recorded.AddDate(0, 0, 1)
	status := Status{Splits: []SplitCheck{
		{Symbol: "AAA", EffectiveDate: recorded, Ratio: "3.000000", Outcome: SplitMisdated, MatchedDate: &matched},
		{Symbol: "BBB", EffectiveDate: recorded, Ratio: "0.200000", Outcome: SplitNoMatch},
		{Symbol: "CCC", EffectiveDate: recorded, Outcome: SplitUnverified},
	}}

	status.Summarize()

	assert.False(t, status.Healthy)
	assert.Equal(t, []string{
		"AAA split recorded on 2026-11-04 but prices change on 2026-11-05 (ratio 3.000000); correct the ledger and rebuild snapshots",
		"BBB split recorded on 2026-11-04 has no price change that fits its ratio 0.200000 nearby",
	}, status.Reasons)
}

func TestSummarizeIgnoresAnUnverifiedSplit(t *testing.T) {
	status := Status{Splits: []SplitCheck{{Symbol: "CCC", Outcome: SplitUnverified}}}

	status.Summarize()

	assert.True(t, status.Healthy)
	assert.Empty(t, status.Reasons)
}
