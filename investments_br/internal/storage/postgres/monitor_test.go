package postgres

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

func TestGetPriceTarget(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)

	none, err := store.GetPriceTarget(ctx, asset.ID, "125.5")
	require.NoError(t, err)
	require.Nil(t, none, "no price stored")

	_, err = store.UpsertPrices(ctx, []domain.Price{
		{InstrumentID: asset.ID, Date: day("2026-11-27"), Price: "130", High: "131", Low: "129"},
		{InstrumentID: asset.ID, Date: day("2026-11-30"), Price: "125", High: "126", Low: "124"},
	})
	require.NoError(t, err)

	got, err := store.GetPriceTarget(ctx, asset.ID, "125.50")
	require.NoError(t, err)
	require.True(t, got.Reached)
	require.True(t, got.Date.Equal(day("2026-11-30")), "the latest price date is judged")
	require.EqualValues(t, "124", got.Low)
	require.EqualValues(t, "126", got.High)
	require.EqualValues(t, "125", got.Close)

	for price, reached := range map[string]bool{"124": true, "126": true, "123.99": false, "126.01": false, "130": false} {
		got, err := store.GetPriceTarget(ctx, asset.ID, decimal.Decimal(price))
		require.NoError(t, err)
		require.Equal(t, reached, got.Reached, price)
	}

	// a day entered by hand has no range and is judged on its price
	_, err = store.UpsertPrices(ctx, []domain.Price{{InstrumentID: asset.ID, Date: day("2026-12-01"), Price: "127"}})
	require.NoError(t, err)

	got, err = store.GetPriceTarget(ctx, asset.ID, "127")
	require.NoError(t, err)
	require.True(t, got.Reached)

	got, err = store.GetPriceTarget(ctx, asset.ID, "126.5")
	require.NoError(t, err)
	require.False(t, got.Reached)

	_, err = store.GetPriceTarget(ctx, asset.ID, "0")
	require.ErrorIs(t, err, domain.ErrInvalidInput)
}
