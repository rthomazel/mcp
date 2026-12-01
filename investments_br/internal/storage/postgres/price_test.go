package postgres

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

func TestUpsertAndListPrices(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)
	volume := int64(479348)

	changed, err := store.UpsertPrices(ctx, []domain.Price{
		{InstrumentID: asset.ID, Date: day("2026-11-27"), Price: " 121.48 ", High: "121.9", Low: "121.1", Volume: &volume},
		{InstrumentID: asset.ID, Date: day("2026-11-30"), Price: "121.94"},
	})
	require.NoError(t, err)
	require.Equal(t, 2, changed)

	// the same rows again change nothing; a changed one is replaced
	changed, err = store.UpsertPrices(ctx, []domain.Price{
		{InstrumentID: asset.ID, Date: day("2026-11-27"), Price: "121.48", High: "121.9", Low: "121.1", Volume: &volume},
		{InstrumentID: asset.ID, Date: day("2026-11-30"), Price: "121.95"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, changed)

	got, err := store.ListPrices(ctx, domain.PriceFilter{InstrumentID: asset.ID})
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.True(t, got[0].Date.Equal(day("2026-11-30")))
	require.EqualValues(t, "121.95", got[0].Price)
	require.Empty(t, got[0].High)
	require.Nil(t, got[0].Volume)
	require.EqualValues(t, "121.1", got[1].Low)
	require.Equal(t, volume, *got[1].Volume)

	from := day("2026-11-30")
	got, err = store.ListPrices(ctx, domain.PriceFilter{From: &from})
	require.NoError(t, err)
	require.Len(t, got, 1)

	latest, err := store.LatestPrice(ctx, asset.ID)
	require.NoError(t, err)
	require.True(t, latest.Date.Equal(day("2026-11-30")))
	require.False(t, latest.CarriedForward)
}

func TestUpsertPricesRejects(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)
	deposit := register(t, store, accrualInstrument("CDB", domain.ClassBankFixed, domain.AccrualTerms{
		IndexName: domain.IndexCDI, IndexPercent: "100", IssueDate: day("2026-01-02"),
	}))

	good := domain.Price{InstrumentID: asset.ID, Date: day("2026-11-27"), Price: "10"}

	// one invalid price stores none of the batch
	_, err := store.UpsertPrices(ctx, []domain.Price{good, {InstrumentID: asset.ID, Date: day("2026-11-30"), Price: "0"}})
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	got, err := store.ListPrices(ctx, domain.PriceFilter{})
	require.NoError(t, err)
	require.Empty(t, got)

	_, err = store.UpsertPrices(ctx, []domain.Price{{InstrumentID: 999, Date: day("2026-11-27"), Price: "10"}})
	require.ErrorIs(t, err, domain.ErrInstrumentNotFound)

	_, err = store.UpsertPrices(ctx, []domain.Price{{InstrumentID: deposit.ID, Date: day("2026-11-27"), Price: "10"}})
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	latest, err := store.LatestPrice(ctx, asset.ID)
	require.NoError(t, err)
	require.Nil(t, latest)
}

func TestPricedInstruments(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)

	fund := register(t, store, domain.Instrument{
		Class: domain.ClassFund, Name: "Fund", ValuationMethod: domain.MethodMarked, TaxCategory: "fund",
		TaxBasis: domain.TaxBasisAssumed, CNPJ: "00.832.435/0001-00", Subclass: "CFKON1794851758",
	})
	unheld := register(t, store, domain.Instrument{
		Class: domain.ClassListed, Name: "Unheld", ValuationMethod: domain.MethodMarked, TaxCategory: "etf",
		TaxBasis: domain.TaxBasisAssumed, Ticker: "WXYZ11",
	})
	keyless := register(t, store, domain.Instrument{
		Class: domain.ClassPensionPlan, Name: "Plan", ValuationMethod: domain.MethodManual, TaxCategory: "plan",
		TaxBasis: domain.TaxBasisUnknown,
	})

	record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-03-02"))
	record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))
	record(t, store, event(fund.ID, "PURCHASE", "5", "-500", "2026-02-02"))

	got, err := store.PricedInstruments(ctx)
	require.NoError(t, err)
	require.Len(t, got, 2, "unheld %d and keyless %d are not priced", unheld.ID, keyless.ID)

	require.Equal(t, asset.ID, got[0].ID)
	require.Equal(t, "ABCD11", got[0].Ticker)
	require.True(t, got[0].FirstHeld.Equal(day("2026-01-02")))
	require.Equal(t, fund.ID, got[1].ID)
	require.Equal(t, "00832435000100", got[1].CNPJ)
	require.Equal(t, "CFKON1794851758", got[1].Subclass)
	require.Empty(t, got[1].Ticker)
}
