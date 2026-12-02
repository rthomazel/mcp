package postgres

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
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

func TestGetPriceVolatility(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)

	none, err := store.GetPriceVolatility(ctx, asset.ID, duration.Duration{Days: 1}, duration.Duration{Months: 3}, "2")
	require.NoError(t, err)
	require.Nil(t, none, "no price stored")

	// 100 daily closes alternating around 100, then a jump on the last day
	start := day("2026-08-03")
	prices := []domain.Price{}

	for i := 0; i < 100; i++ {
		close := "100"
		if i%2 == 1 {
			close = "101"
		}

		prices = append(prices, domain.Price{InstrumentID: asset.ID, Date: start.AddDate(0, 0, i), Price: decimal.Decimal(close)})
	}

	prices = append(prices, domain.Price{InstrumentID: asset.ID, Date: start.AddDate(0, 0, 100), Price: "110"})
	_, err = store.UpsertPrices(ctx, prices)
	require.NoError(t, err)

	got, err := store.GetPriceVolatility(ctx, asset.ID, duration.Duration{Days: 1}, duration.Duration{Months: 3}, "2")
	require.NoError(t, err)
	require.NotNil(t, got)
	require.True(t, got.Date.Equal(start.AddDate(0, 0, 100)), "the latest price date is judged")
	require.True(t, got.StartDate.Equal(start.AddDate(0, 0, 99)))
	require.Greater(t, got.Moves, 20)
	require.NotNil(t, got.VolatilityPercent)
	require.True(t, got.AtLeastUp)
	require.False(t, got.AtLeastDown)
	require.EqualValues(t, "110", got.Close)

	big, err := store.GetPriceVolatility(ctx, asset.ID, duration.Duration{Days: 1}, duration.Duration{Months: 3}, "1000")
	require.NoError(t, err)
	require.False(t, big.AtLeastUp, "the move is below a threshold of 1000 deviations")

	_, err = store.GetPriceVolatility(ctx, asset.ID, duration.Duration{Days: 1}, duration.Duration{Months: 3}, "0")
	require.ErrorIs(t, err, domain.ErrInvalidInput)
}

func TestInstrumentExtremes(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)

	state, err := store.GetInstrumentDrawdownState(ctx, asset.ID, "5")
	require.NoError(t, err)
	require.Empty(t, state.Levels, "no price stored")

	high, err := store.GetInstrumentHighState(ctx, asset.ID)
	require.NoError(t, err)
	require.Nil(t, high)

	// 100 on the high, down to 94 (-6%) and 89 (-11%, the second level), a rebound to 98 (-2%) and a fall to 89 again
	closes := map[string]string{
		"2026-11-02": "100", "2026-11-03": "97", "2026-11-04": "94", "2026-11-05": "89", "2026-11-06": "98", "2026-11-09": "89",
	}
	prices := []domain.Price{}

	for date, close := range closes {
		prices = append(prices, domain.Price{InstrumentID: asset.ID, Date: day(date), Price: decimal.Decimal(close)})
	}

	_, err = store.UpsertPrices(ctx, prices)
	require.NoError(t, err)

	state, err = store.GetInstrumentDrawdownState(ctx, asset.ID, "5")
	require.NoError(t, err)
	require.True(t, state.Date.Equal(day("2026-11-09")))
	require.EqualValues(t, "89", state.Close)
	require.EqualValues(t, "-11", state.DrawdownPercent)
	require.True(t, state.HighDate.Equal(day("2026-11-02")))
	require.EqualValues(t, "100", state.HighClose)
	require.Len(t, state.Levels, 2)
	require.EqualValues(t, "-5", state.Levels[0].Level)
	require.True(t, state.Levels[0].CrossedOn.Equal(day("2026-11-09")), "the rebound to -2 ended the first stay, a new one began")
	require.EqualValues(t, "-10", state.Levels[1].Level)
	require.True(t, state.Levels[1].CrossedOn.Equal(day("2026-11-09")))

	_, err = store.GetInstrumentDrawdownState(ctx, asset.ID, "0")
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	high, err = store.GetInstrumentHighState(ctx, asset.ID)
	require.NoError(t, err)
	require.False(t, high.NewHigh)
	require.True(t, high.Previous.Date.Equal(day("2026-11-02")))

	_, err = store.UpsertPrices(ctx, []domain.Price{{InstrumentID: asset.ID, Date: day("2026-11-10"), Price: "110"}})
	require.NoError(t, err)

	high, err = store.GetInstrumentHighState(ctx, asset.ID)
	require.NoError(t, err)
	require.True(t, high.NewHigh)
	require.EqualValues(t, "10", high.IncreasePercent)
	require.EqualValues(t, "100", high.Previous.Close)

	held, err := store.ListHeldInstrumentIDs(ctx)
	require.NoError(t, err)
	require.Empty(t, held, "nothing is on a snapshot")
}
