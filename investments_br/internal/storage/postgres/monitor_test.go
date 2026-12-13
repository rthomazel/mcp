package postgres

import (
	"context"
	"strconv"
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
	require.EqualValues(t, "89", state.Value)
	require.EqualValues(t, "-11", state.DrawdownPercent)
	require.True(t, state.HighDate.Equal(day("2026-11-02")))
	require.EqualValues(t, "100", state.HighValue)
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
	require.EqualValues(t, "100", high.Previous.Value)

	held, err := store.ListHeldInstrumentIDs(ctx)
	require.NoError(t, err)
	require.Empty(t, held, "nothing is on a snapshot")
}

func TestGetMarketMovement(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	listed := etf(t, store)
	quota := fund(t, store, "FUND_EQUITY", domain.TaxBasisAssumed)

	none, err := store.GetMarketMovement(ctx, duration.Duration{Days: 1}, "2")
	require.NoError(t, err)
	require.Nil(t, none, "no snapshots")

	insert := func(date string, id int, units, gross string) {
		_, err := store.db.ExecContext(ctx, `INSERT INTO snapshots (date, instrument_id, valuation_method, units, gross_value, value_date)
VALUES ($1, $2, 'MARKED', $3::numeric, $4::numeric, $1)`, date, id, units, gross)
		require.NoError(t, err)
	}

	// the listed instrument rises 10%, then 5 more units are bought at the same price; the fund loses 5%
	insert("2026-11-02", listed.ID, "10", "1000")
	insert("2026-11-03", listed.ID, "10", "1100")
	insert("2026-11-04", listed.ID, "15", "1650")
	insert("2026-11-02", quota.ID, "100", "1000")
	insert("2026-11-03", quota.ID, "100", "950")
	insert("2026-11-04", quota.ID, "100", "950")

	got, err := store.GetMarketMovement(ctx, duration.Duration{Days: 2}, "2")
	require.NoError(t, err)
	require.NotNil(t, got)
	require.True(t, got.StartDate.Equal(day("2026-11-02")))
	require.True(t, got.EndDate.Equal(day("2026-11-04")))
	require.EqualValues(t, "2000", got.StartValue)
	require.EqualValues(t, "2600", got.EndValue)
	require.EqualValues(t, "50", got.Market)
	require.EqualValues(t, "550", got.Trades, "the units bought are trades, not market")
	require.EqualValues(t, "2.5", *got.MarketPercent)
	require.True(t, got.AtLeastUp)
	require.False(t, got.AtLeastDown)
	require.Len(t, got.Gainers, 1)
	require.Equal(t, listed.ID, got.Gainers[0].InstrumentID)
	require.EqualValues(t, "100", got.Gainers[0].Movement)
	require.Len(t, got.Losers, 1)
	require.EqualValues(t, "-50", got.Losers[0].Movement)

	above, err := store.GetMarketMovement(ctx, duration.Duration{Days: 2}, "3")
	require.NoError(t, err)
	require.False(t, above.AtLeastUp, "2.5% is below a threshold of 3")

	_, err = store.GetMarketMovement(ctx, duration.Duration{Days: 2}, "0")
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	short, err := store.GetMarketMovement(ctx, duration.Duration{Days: 30}, "2")
	require.NoError(t, err)
	require.Nil(t, short, "no snapshot on or before the window start")
}

func TestGetAllocationDrift(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	listed := etf(t, store)
	quota := fund(t, store, "FUND_EQUITY", domain.TaxBasisAssumed)

	pointer := func(text string) *decimal.Decimal {
		value := decimal.Decimal(text)

		return &value
	}

	groups := []domain.AllocationGroup{
		{Name: "listed", Classes: []string{domain.ClassListed}, MaxPercent: pointer("65")},
		{Name: "funds", Instruments: []int{quota.ID}, MinPercent: pointer("25"), MaxPercent: pointer("90")},
		{Name: "bonds", Classes: []string{domain.ClassBankFixed}, MinPercent: pointer("5")},
	}

	none, err := store.GetAllocationDrift(ctx, groups)
	require.NoError(t, err)
	require.Nil(t, none, "no snapshots")

	insert := func(date string, id int, gross string) {
		_, err := store.db.ExecContext(ctx, `INSERT INTO snapshots (date, instrument_id, valuation_method, units, gross_value, value_date)
VALUES ($1, $2, 'MARKED', 1, $3::numeric, $1)`, date, id, gross)
		require.NoError(t, err)
	}

	insert("2026-11-02", listed.ID, "600")
	insert("2026-11-02", quota.ID, "400")
	insert("2026-11-03", listed.ID, "700")
	insert("2026-11-03", quota.ID, "300")
	insert("2026-11-04", listed.ID, "800")
	insert("2026-11-04", quota.ID, "200")

	got, err := store.GetAllocationDrift(ctx, groups)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.True(t, got.Date.Equal(day("2026-11-04")))
	require.Len(t, got.Groups, 3)

	above := got.Groups[0]
	require.Equal(t, "listed", above.Name)
	require.EqualValues(t, "80", above.AllocationPercent)
	require.Equal(t, domain.SideAbove, above.Side)
	require.True(t, above.StayStart.Equal(day("2026-11-03")), "the day before was inside the band")
	require.Len(t, above.Members, 1)
	require.Equal(t, listed.ID, above.Members[0].InstrumentID)
	require.EqualValues(t, "800", above.Members[0].Value)

	below := got.Groups[1]
	require.Equal(t, domain.SideBelow, below.Side)
	require.EqualValues(t, "20", below.AllocationPercent)
	require.True(t, below.StayStart.Equal(day("2026-11-04")))

	missing := got.Groups[2]
	require.Equal(t, domain.SideBelow, missing.Side, "a group with a minimum and no holdings is below it")
	require.EqualValues(t, "0", missing.AllocationPercent)
	require.Empty(t, missing.Members)
	require.Equal(t, []string{"class BANK_FIXED"}, got.Unmatched)

	_, err = store.GetAllocationDrift(ctx, []domain.AllocationGroup{
		{Name: "a", Classes: []string{domain.ClassListed}, MaxPercent: pointer("50")},
		{Name: "b", Instruments: []int{listed.ID}, MaxPercent: pointer("50")},
	})
	require.ErrorIs(t, err, domain.ErrInvalidInput, "a holding in two groups")

	// an asset with no gross value on the latest day leaves the day out of the series
	_, err = store.db.ExecContext(ctx, `INSERT INTO snapshots (date, instrument_id, valuation_method, units, gross_value, value_date)
VALUES ('2026-11-05', $1, 'MARKED', 1, NULL, '2026-11-05')`, listed.ID)
	require.NoError(t, err)

	got, err = store.GetAllocationDrift(ctx, groups)
	require.NoError(t, err)
	require.True(t, got.Date.Equal(day("2026-11-04")), "the incomplete day is skipped")
}

func TestGetPerformance(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)
	other := fund(t, store, "FUND_EQUITY", domain.TaxBasisAssumed)

	seedRates(t, store, "CDI", "0.05", "2026-01-01", "2026-03-31")

	none, err := store.GetPerformance(ctx, asset.ID, domain.Benchmark{Index: "CDI"}, duration.Duration{Days: 28}, "2")
	require.NoError(t, err)
	require.Nil(t, none, "no price stored")

	_, err = store.UpsertPrices(ctx, []domain.Price{
		{InstrumentID: asset.ID, Date: day("2026-01-28"), Price: "100"},
		{InstrumentID: asset.ID, Date: day("2026-01-30"), Price: "100"},
		{InstrumentID: asset.ID, Date: day("2026-03-02"), Price: "105"},
		{InstrumentID: other.ID, Date: day("2026-01-29"), Price: "200"},
		{InstrumentID: other.ID, Date: day("2026-03-02"), Price: "204"},
	})
	require.NoError(t, err)

	t.Run("against an index", func(t *testing.T) {
		got, err := store.GetPerformance(ctx, asset.ID, domain.Benchmark{Index: "CDI"}, duration.Duration{Days: 30}, "2")
		require.NoError(t, err)
		require.NotNil(t, got)
		require.True(t, got.Date.Equal(day("2026-03-02")))
		require.True(t, got.StartDate.Equal(day("2026-01-30")), "the last price on or before the window start")
		require.EqualValues(t, "5", got.Return)
		require.EqualValues(t, "105", got.Close)

		// about 0.05% a day over the business days of the window
		bench := mustFloat(t, got.BenchmarkReturn)
		require.InDelta(t, 1.0, bench, 0.3)
		require.InDelta(t, 5-bench, mustFloat(t, got.Spread), 0.000001)
		require.True(t, got.AtLeastUp, "the spread is above 2 points")
		require.False(t, got.AtLeastDown)
	})

	t.Run("against another instrument over the same dates", func(t *testing.T) {
		got, err := store.GetPerformance(ctx, asset.ID, domain.Benchmark{InstrumentID: other.ID}, duration.Duration{Days: 30}, "2")
		require.NoError(t, err)
		require.EqualValues(t, "2", got.BenchmarkReturn, "200 to 204, its prices on or before the same dates")
		require.EqualValues(t, "3", got.Spread)
		require.True(t, got.AtLeastUp)

		below, err := store.GetPerformance(ctx, other.ID, domain.Benchmark{InstrumentID: asset.ID}, duration.Duration{Days: 30}, "2")
		require.NoError(t, err)
		require.EqualValues(t, "-3", below.Spread)
		require.True(t, below.AtLeastDown)
	})

	t.Run("not judged", func(t *testing.T) {
		got, err := store.GetPerformance(ctx, asset.ID, domain.Benchmark{Index: "CDI"}, duration.Duration{Days: 365}, "2")
		require.NoError(t, err)
		require.Nil(t, got, "no price on or before the window start")

		_, err = store.GetPerformance(ctx, asset.ID, domain.Benchmark{Index: "IPCA"}, duration.Duration{Days: 30}, "2")
		require.ErrorIs(t, err, domain.ErrMissingRates, "no IPCA figures")

		_, err = store.GetPerformance(ctx, asset.ID, domain.Benchmark{InstrumentID: 999}, duration.Duration{Days: 30}, "2")
		require.ErrorIs(t, err, domain.ErrInstrumentNotFound)

		_, err = store.GetPerformance(ctx, asset.ID, domain.Benchmark{Index: "CDI"}, duration.Duration{Days: 30}, "0")
		require.ErrorIs(t, err, domain.ErrInvalidInput)
	})
}

func mustFloat(t *testing.T, value decimal.Decimal) float64 {
	t.Helper()

	number, err := strconv.ParseFloat(string(value), 64)
	require.NoError(t, err)

	return number
}

// snapshotRow stores a snapshot row directly, with no gross value for an empty string.
func snapshotRow(t *testing.T, store *Store, date string, instrumentID int, method, gross string) {
	t.Helper()

	var value any
	if gross != "" {
		value = gross
	}

	_, err := store.db.ExecContext(context.Background(),
		`INSERT INTO snapshots (date, instrument_id, valuation_method, gross_value, value_date) VALUES ($1, $2, $3, $4, $1)`,
		date, instrumentID, method, value)
	require.NoError(t, err)
}

func TestPortfolioExtremes(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)
	deposit := register(t, store, accrualInstrument("CDB", domain.ClassBankFixed, domain.AccrualTerms{
		IndexName: "CDI", IndexPercent: "100", IssueDate: day("2026-01-05"),
	}))
	debt := register(t, store, accrualInstrument("Credit line", domain.ClassLiability, domain.AccrualTerms{
		IndexName: "CDI", IndexPercent: "100", IssueDate: day("2026-01-05"),
	}))

	state, err := store.GetPortfolioDrawdownState(ctx, "5")
	require.NoError(t, err)
	require.Empty(t, state.Levels, "no snapshot")
	require.True(t, state.Date.IsZero())

	high, err := store.GetPortfolioHighState(ctx)
	require.NoError(t, err)
	require.Nil(t, high)

	// the assets are 100 (60 listed and 40 deposit), then 94, 89, a rebound to 98 and 89 again; the debt of -50 is
	// left out, and 2026-11-05 has no gross value for the deposit, so the day is absent rather than short
	rows := []struct{ date, listed, cash string }{
		{"2026-11-02", "60", "40"},
		{"2026-11-03", "58", "39"},
		{"2026-11-04", "56", "38"},
		{"2026-11-05", "30", ""},
		{"2026-11-06", "58", "40"},
		{"2026-11-09", "53", "36"},
	}

	for _, row := range rows {
		snapshotRow(t, store, row.date, asset.ID, domain.MethodMarked, row.listed)
		snapshotRow(t, store, row.date, deposit.ID, domain.MethodAccrual, row.cash)
		snapshotRow(t, store, row.date, debt.ID, domain.MethodAccrual, "-50")
	}

	state, err = store.GetPortfolioDrawdownState(ctx, "5")
	require.NoError(t, err)
	require.True(t, state.Date.Equal(day("2026-11-09")))
	require.EqualValues(t, "89", state.Value)
	require.EqualValues(t, "-11", state.DrawdownPercent)
	require.True(t, state.HighDate.Equal(day("2026-11-02")))
	require.EqualValues(t, "100", state.HighValue)
	require.Len(t, state.Levels, 2)
	require.EqualValues(t, "-5", state.Levels[0].Level)
	require.True(t, state.Levels[0].CrossedOn.Equal(day("2026-11-09")), "the rebound to -2 ended the first stay, and 2026-11-05 is absent")
	require.EqualValues(t, "-10", state.Levels[1].Level)

	_, err = store.GetPortfolioDrawdownState(ctx, "0")
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	high, err = store.GetPortfolioHighState(ctx)
	require.NoError(t, err)
	require.False(t, high.NewHigh)
	require.True(t, high.Previous.Date.Equal(day("2026-11-02")))
	require.EqualValues(t, "100", high.Previous.Value)

	snapshotRow(t, store, "2026-11-10", asset.ID, domain.MethodMarked, "75")
	snapshotRow(t, store, "2026-11-10", deposit.ID, domain.MethodAccrual, "35")
	snapshotRow(t, store, "2026-11-10", debt.ID, domain.MethodAccrual, "-50")

	high, err = store.GetPortfolioHighState(ctx)
	require.NoError(t, err)
	require.True(t, high.NewHigh)
	require.EqualValues(t, "10", high.IncreasePercent)
}

func TestInstrumentRecovery(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)

	state, err := store.GetInstrumentRecoveryState(ctx, asset.ID, "3")
	require.NoError(t, err)
	require.Empty(t, state.Level, "no price stored")

	// 100 on the high, a low of 89 on the 4th (-11%), then 93 on the 5th (-7%): recovered above -9 since the 5th.
	prices := []domain.Price{}

	for date, close := range map[string]string{"2026-11-02": "100", "2026-11-03": "95", "2026-11-04": "89", "2026-11-05": "93"} {
		prices = append(prices, domain.Price{InstrumentID: asset.ID, Date: day(date), Price: decimal.Decimal(close)})
	}

	_, err = store.UpsertPrices(ctx, prices)
	require.NoError(t, err)

	state, err = store.GetInstrumentRecoveryState(ctx, asset.ID, "3")
	require.NoError(t, err)
	require.EqualValues(t, "-9", state.Level)
	require.True(t, state.RecoveredOn.Equal(day("2026-11-05")))
	require.True(t, state.LowDate.Equal(day("2026-11-04")))

	_, err = store.GetInstrumentRecoveryState(ctx, asset.ID, "0")
	require.ErrorIs(t, err, domain.ErrInvalidInput)
}
