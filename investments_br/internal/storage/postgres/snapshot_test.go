package postgres

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

func TestSaveAndListSnapshots(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := fund(t, store, "FUND_EQUITY", domain.TaxBasisAssumed)

	record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))
	addPrice(t, store, asset.ID, "2026-03-02", "130", false)

	valuations, err := store.GetValuations(ctx, day("2026-03-02"), domain.ValuationFilter{})
	require.NoError(t, err)

	changed, err := store.SaveSnapshots(ctx, day("2026-03-02"), valuations)
	require.NoError(t, err)
	require.Equal(t, 1, changed)

	again, err := store.SaveSnapshots(ctx, day("2026-03-02"), valuations)
	require.NoError(t, err)
	require.Zero(t, again, "the same snapshot again changes nothing")

	// a day with no price is a snapshot with no gross value and the reason
	late, err := store.GetValuations(ctx, day("2026-03-20"), domain.ValuationFilter{})
	require.NoError(t, err)

	_, err = store.SaveSnapshots(ctx, day("2026-03-20"), late)
	require.NoError(t, err)

	got, err := store.ListSnapshots(ctx, domain.SnapshotFilter{InstrumentID: asset.ID})
	require.NoError(t, err)
	require.Len(t, got, 2)

	require.True(t, got[0].BusinessDay.Equal(day("2026-03-20")))
	require.Equal(t, []string{"the price is 18 days old"}, got[0].Incomplete)
	require.True(t, got[0].CarriedForward)

	requireNear(t, "10", got[1].Units)
	requireNear(t, "1300", got[1].GrossValue)
	requireNear(t, "45", got[1].EstimatedTax)
	requireNear(t, "1255", got[1].NetValue)
	require.Empty(t, got[1].NetWithheld)
	require.Empty(t, got[1].Incomplete)
	require.True(t, got[1].ValueDate.Equal(day("2026-03-02")))
	require.Equal(t, domain.MethodMarked, got[1].Method)

	from := day("2026-03-10")
	got, err = store.ListSnapshots(ctx, domain.SnapshotFilter{From: &from})
	require.NoError(t, err)
	require.Len(t, got, 1)

	// a changed price rewrites the snapshot
	_, err = store.db.Exec(`UPDATE prices SET price = 140 WHERE instrument_id = $1`, asset.ID)
	require.NoError(t, err)

	valuations, err = store.GetValuations(ctx, day("2026-03-02"), domain.ValuationFilter{})
	require.NoError(t, err)

	changed, err = store.SaveSnapshots(ctx, day("2026-03-02"), valuations)
	require.NoError(t, err)
	require.Equal(t, 1, changed)
}

func TestSnapshotWithNoValueKeepsItsRow(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := fund(t, store, "FUND_EQUITY", domain.TaxBasisAssumed)
	record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))

	valuations, err := store.GetValuations(ctx, day("2026-03-02"), domain.ValuationFilter{})
	require.NoError(t, err)

	_, err = store.SaveSnapshots(ctx, day("2026-03-02"), valuations)
	require.NoError(t, err)

	got, err := store.ListSnapshots(ctx, domain.SnapshotFilter{})
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Empty(t, got[0].GrossValue)
	require.Equal(t, "there is no gross value", got[0].NetWithheld)
	require.Equal(t, []string{"no price on or before the date"}, got[0].Incomplete)
	require.True(t, got[0].ValueDate.Equal(day("2026-03-02")), "the date stands in for a missing value date")
}

func TestSaveSnapshotsRejects(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := fund(t, store, "FUND_EQUITY", domain.TaxBasisAssumed)
	record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))
	addPrice(t, store, asset.ID, "2026-03-02", "130", false)

	valuations, err := store.GetValuations(ctx, day("2026-03-07"), domain.ValuationFilter{})
	require.NoError(t, err)

	_, err = store.SaveSnapshots(ctx, day("2026-03-07"), valuations)
	require.ErrorIs(t, err, domain.ErrInvalidInput, "2026-03-07 is a Saturday")

	valuations, err = store.GetValuations(ctx, day("2026-03-02"), domain.ValuationFilter{})
	require.NoError(t, err)

	_, err = store.SaveSnapshots(ctx, day("2026-03-03"), valuations)
	require.ErrorIs(t, err, domain.ErrInvalidInput, "the valuation is of another day")

	got, err := store.ListSnapshots(ctx, domain.SnapshotFilter{})
	require.NoError(t, err)
	require.Empty(t, got)

	_, err = store.ListSnapshots(ctx, domain.SnapshotFilter{Limit: -1})
	require.ErrorIs(t, err, domain.ErrInvalidInput)
}

func TestSnapshotDates(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)

	first, err := store.FirstLotDate(ctx)
	require.NoError(t, err)
	require.Nil(t, first)

	latest, err := store.LatestSnapshotDate(ctx)
	require.NoError(t, err)
	require.Nil(t, latest)

	asset := fund(t, store, "FUND_EQUITY", domain.TaxBasisAssumed)
	record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-02-02"))
	record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))
	addPrice(t, store, asset.ID, "2026-03-02", "130", false)

	first, err = store.FirstLotDate(ctx)
	require.NoError(t, err)
	require.True(t, first.Equal(day("2026-01-02")))

	valuations, err := store.GetValuations(ctx, day("2026-03-02"), domain.ValuationFilter{})
	require.NoError(t, err)

	_, err = store.SaveSnapshots(ctx, day("2026-03-02"), valuations)
	require.NoError(t, err)

	latest, err = store.LatestSnapshotDate(ctx)
	require.NoError(t, err)
	require.True(t, latest.Equal(day("2026-03-02")))
}
