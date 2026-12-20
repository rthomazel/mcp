package postgres

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

func insertBar(t *testing.T, store *Stores, instrumentID int, on domain.Date, closePrice, adjusted string) {
	t.Helper()

	_, err := store.DB().Exec(
		`INSERT INTO prices (instrument_id, date, open, high, low, close, adjusted_close, volume)
		 VALUES ($1, $2, $3::numeric, $3::numeric, $3::numeric, $3::numeric, $4::numeric, 1000)`,
		instrumentID, on, closePrice, adjusted)
	require.NoError(t, err)
}

// seedSplitPrices stores ten days that start on start. From the effective day the adjusted close equals the close;
// before it the provider has restated the adjusted close, so the step between the two days is the split factor.
func seedSplitPrices(t *testing.T, store *Stores, instrumentID int, start, effective domain.Date, beforeClose, beforeAdjusted, afterClose string) {
	t.Helper()

	for day := range 10 {
		on := start.AddDate(0, 0, day)
		if on.Before(effective) {
			insertBar(t, store, instrumentID, on, beforeClose, beforeAdjusted)
		} else {
			insertBar(t, store, instrumentID, on, afterClose, afterClose)
		}
	}
}

func listFor(t *testing.T, store *Stores, instrumentID int) []domain.Transaction {
	t.Helper()

	entries, err := store.ListTransactions(context.Background(), domain.TransactionFilter{InstrumentID: &instrumentID})
	require.NoError(t, err)

	return entries
}

func splitsOf(t *testing.T, store *Stores) []domain.SplitCheck {
	t.Helper()

	status, err := store.GetStatus(context.Background())
	require.NoError(t, err)

	return status.Splits
}

func TestSplitCheckConfirmsASplitOnTheDayThePricesChange(t *testing.T) {
	store := newTestStore(t)
	fund := registerETF(t, store, "SPL")
	start, effective := date(2026, 3, 1), date(2026, 3, 6)

	mustRecord(t, store, fund.ID, domain.EventBuy, "4", "-400", start)
	mustRecord(t, store, fund.ID, domain.EventSplit, "8", "0", effective)
	// The close moves against the ratio that day; the adjusted close factor still shows the split.
	seedSplitPrices(t, store, fund.ID, start, effective, "300", "100", "40")

	assert.Empty(t, splitsOf(t, store), "a confirmed split is not a reason")

	entries := listFor(t, store, fund.ID)
	require.Len(t, entries, 2)
	assert.Equal(t, domain.EventSplit, entries[0].EventType)
	require.NotNil(t, entries[0].PriceCheck)
	assert.Equal(t, domain.SplitConfirmed, entries[0].PriceCheck.Outcome)
	assert.Nil(t, entries[1].PriceCheck, "only a split carries a check")
}

func TestSplitCheckReportsASplitRecordedADayEarly(t *testing.T) {
	store := newTestStore(t)
	fund := registerETF(t, store, "SPL")
	start, effective := date(2026, 3, 1), date(2026, 3, 6)

	mustRecord(t, store, fund.ID, domain.EventBuy, "4", "-400", start)
	mustRecord(t, store, fund.ID, domain.EventSplit, "8", "0", effective.AddDate(0, 0, -1))
	seedSplitPrices(t, store, fund.ID, start, effective, "300", "100", "100")

	status, err := store.GetStatus(context.Background())
	require.NoError(t, err)
	require.Len(t, status.Splits, 1)

	split := status.Splits[0]
	assert.Equal(t, domain.SplitMisdated, split.Outcome)
	assert.Equal(t, effective.AddDate(0, 0, -1), split.EffectiveDate)
	assert.Equal(t, effective, *split.MatchedDate)
	assert.Equal(t, domain.Decimal("3.000000"), split.Ratio)
	assert.False(t, status.Healthy)
	entries := listFor(t, store, fund.ID)
	require.NotNil(t, entries[0].PriceCheck)
	assert.Equal(t, domain.SplitMisdated, entries[0].PriceCheck.Outcome)
	assert.Equal(t, effective, *entries[0].PriceCheck.MatchedDate)

	assert.Contains(t, status.Reasons, "SPL split recorded on 2026-03-05 but prices change on 2026-03-06 (ratio 3.000000); correct the ledger and rebuild snapshots")
}

func TestSplitCheckJudgesAReverseSplitAndAClosedPosition(t *testing.T) {
	store := newTestStore(t)
	fund := registerETF(t, store, "REV")
	start, effective := date(2026, 3, 1), date(2026, 3, 6)

	mustRecord(t, store, fund.ID, domain.EventBuy, "400", "-400", start)
	mustRecord(t, store, fund.ID, domain.EventSplit, "-380", "0", effective.AddDate(0, 0, 1))
	mustRecord(t, store, fund.ID, domain.EventSell, "-20", "400", effective.AddDate(0, 0, 3))
	// A one for twenty reverse split: the earlier adjusted closes were restated by twenty.
	for day := range 10 {
		on := start.AddDate(0, 0, day)
		if on.Before(effective) {
			insertBar(t, store, fund.ID, on, "1", "20")
		} else {
			insertBar(t, store, fund.ID, on, "20", "20")
		}
	}

	splits := splitsOf(t, store)
	require.Len(t, splits, 1, "the position is closed and the split is still checked")
	assert.Equal(t, domain.SplitMisdated, splits[0].Outcome)
	assert.Equal(t, domain.Decimal("0.050000"), splits[0].Ratio)
	assert.Equal(t, effective, *splits[0].MatchedDate)
}

func TestSplitCheckReportsNoMatchAndLeavesUnverifiedOutOfTheVerdict(t *testing.T) {
	store := newTestStore(t)
	flat, recent := registerETF(t, store, "FLT"), registerETF(t, store, "NEW")
	start := date(2026, 3, 1)

	mustRecord(t, store, flat.ID, domain.EventBuy, "4", "-400", start)
	mustRecord(t, store, flat.ID, domain.EventSplit, "8", "0", date(2026, 3, 6))
	seedSplitPrices(t, store, flat.ID, start, date(2026, 3, 1), "100", "100", "100")

	// The split is recorded the evening before; the first price on or after it does not exist yet.
	mustRecord(t, store, recent.ID, domain.EventBuy, "4", "-400", start)
	mustRecord(t, store, recent.ID, domain.EventSplit, "8", "0", date(2026, 3, 20))
	seedSplitPrices(t, store, recent.ID, start, date(2026, 3, 1), "100", "100", "100")

	status, err := store.GetStatus(context.Background())
	require.NoError(t, err)
	require.Len(t, status.Splits, 2)

	assert.Equal(t, "FLT", status.Splits[0].Symbol)
	assert.Equal(t, domain.SplitNoMatch, status.Splits[0].Outcome)
	assert.Nil(t, status.Splits[0].MatchedDate)
	assert.Equal(t, "NEW", status.Splits[1].Symbol)
	assert.Equal(t, domain.SplitUnverified, status.Splits[1].Outcome)

	joined := ""
	for _, reason := range status.Reasons {
		joined += reason + "\n"
	}

	assert.Contains(t, joined, "FLT split recorded on 2026-03-06 has no price change that fits")
	assert.NotContains(t, joined, "NEW split")
}
