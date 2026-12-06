package postgres

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

func registerCrypto(t *testing.T, store *Stores, symbol string) domain.Instrument {
	t.Helper()

	instrument, err := store.RegisterInstrument(context.Background(), domain.Instrument{
		Symbol: symbol, Exchange: domain.ExchangeCrypto, Name: symbol, Currency: "USD", InstrumentType: domain.InstrumentCrypto,
	})
	require.NoError(t, err)

	return instrument
}

func TestInstrumentTypeCrypto(t *testing.T) {
	store := newTestStore(t)

	btc := registerCrypto(t, store, "BTCUSD")
	assert.Equal(t, domain.InstrumentCrypto, btc.InstrumentType)

	_, err := store.DB().Exec(
		`INSERT INTO instruments (symbol, exchange, name, currency, instrument_type) VALUES ('ETHUSD', 'NYSE', 'x', 'USD', 'CRYPTO')`)
	require.Error(t, err, "a crypto instrument must be on the CRYPTO exchange")
}

func TestPositionsCarryTheInstrumentType(t *testing.T) {
	store := newTestStore(t)
	voo := registerETF(t, store, "VOO")
	btc := registerCrypto(t, store, "BTCUSD")

	_, err := record(t, store, voo.ID, domain.EventBuy, "1", "-1", date(2026, 5, 1))
	require.NoError(t, err)
	_, err = record(t, store, btc.ID, domain.EventBuy, "0.25", "-1", date(2026, 5, 1))
	require.NoError(t, err)

	result, err := store.GetPositions(context.Background(), nil)
	require.NoError(t, err)
	require.Len(t, result.Positions, 2)
	assert.Equal(t, "BTCUSD", result.Positions[0].Symbol)
	assert.Equal(t, domain.InstrumentCrypto, result.Positions[0].InstrumentType)
	assert.Equal(t, domain.InstrumentETF, result.Positions[1].InstrumentType)
}

func TestSessionDateIgnoresCryptoPrices(t *testing.T) {
	store := newTestStore(t)
	voo := registerETF(t, store, "VOO")
	btc := registerCrypto(t, store, "BTCUSD")
	ctx := context.Background()

	_, err := record(t, store, voo.ID, domain.EventBuy, "1", "-100", date(2026, 5, 1))
	require.NoError(t, err)
	_, err = record(t, store, btc.ID, domain.EventBuy, "1", "-100", date(2026, 5, 1))
	require.NoError(t, err)

	// 2026-05-15 is a Friday; crypto also has the weekend.
	for _, day := range []int{14, 15} {
		insertPrice(t, store, voo.ID, date(2026, 5, day), "100")
	}

	for _, day := range []int{14, 15, 16, 17} {
		insertPrice(t, store, btc.ID, date(2026, 5, day), "50000")
	}

	latest, err := store.Prices.LatestSessionDate(ctx)
	require.NoError(t, err)
	require.NotNil(t, latest)
	assert.Equal(t, date(2026, 5, 15), *latest)

	// A rebuild covers session dates only, so the crypto weekend is neither valued nor reported incomplete.
	result, err := store.Snapshots.Rebuild(ctx, date(2026, 5, 14), date(2026, 5, 17), "test")
	require.NoError(t, err)
	assert.Equal(t, 2, result.Dates)
	assert.Equal(t, 4, result.Rows)
}

func TestCryptoStillHasASessionDateWithoutOtherPrices(t *testing.T) {
	store := newTestStore(t)
	btc := registerCrypto(t, store, "BTCUSD")

	insertPrice(t, store, btc.ID, date(2026, 5, 16), "50000")

	latest, err := store.Prices.LatestSessionDate(context.Background())
	require.NoError(t, err)
	assert.Nil(t, latest, "a crypto-only store has no session date")
}

func TestPortfolioSplitsStocksAndCryptoAndCryptoNeverMovesCash(t *testing.T) {
	store := newTestStore(t)
	voo := registerETF(t, store, "VOO")
	btc := registerCrypto(t, store, "BTCUSD")
	ctx := context.Background()
	ref := date(2026, 5, 16) // a Saturday: stocks use Friday's price, crypto Saturday's

	mustRecordCash(t, store, domain.CashOpeningBalance, "10000", date(2026, 5, 1))
	_, err := record(t, store, voo.ID, domain.EventBuy, "10", "-4000", date(2026, 5, 2))
	require.NoError(t, err)
	_, err = record(t, store, btc.ID, domain.EventBuy, "0.5", "-20000", date(2026, 5, 2))
	require.NoError(t, err)

	insertPrice(t, store, voo.ID, date(2026, 5, 15), "400")
	insertPrice(t, store, btc.ID, date(2026, 5, 15), "50000")
	insertPrice(t, store, btc.ID, date(2026, 5, 16), "60000")

	portfolio, err := store.GetPortfolio(ctx, &ref)
	require.NoError(t, err)
	require.True(t, portfolio.Complete)

	assert.Equal(t, "34000", string(*portfolio.SecuritiesValueUSD))
	assert.Equal(t, "4000", string(*portfolio.StocksValueUSD))
	assert.Equal(t, "30000", string(*portfolio.CryptoValueUSD))

	// The crypto buy's cash is outside the portfolio cash: 10000 - 4000.
	require.NotNil(t, portfolio.Cash.BalanceUSD)
	assert.Equal(t, "6000", string(*portfolio.Cash.BalanceUSD))
	assert.Equal(t, "40000", string(*portfolio.AccountEquityUSD))
	assert.Equal(t, "10000", string(*portfolio.StocksEquityUSD))

	// The crypto cash still sets the cost basis.
	for _, holding := range portfolio.Holdings {
		if holding.Symbol == "BTCUSD" {
			assert.Equal(t, "20000", string(holding.CostUSD))
			assert.Equal(t, "10000", string(*holding.UnrealizedPnLUSD))
			assert.Equal(t, date(2026, 5, 16), *holding.PriceDate)
		}
	}
}

func TestPortfolioWithoutCryptoHasZeroCryptoValue(t *testing.T) {
	store := newTestStore(t)
	voo := registerETF(t, store, "VOO")
	ref := date(2026, 5, 15)

	_, err := record(t, store, voo.ID, domain.EventBuy, "10", "-4000", date(2026, 5, 2))
	require.NoError(t, err)
	insertPrice(t, store, voo.ID, date(2026, 5, 15), "400")

	portfolio, err := store.GetPortfolio(context.Background(), &ref)
	require.NoError(t, err)
	assert.Equal(t, "4000", string(*portfolio.StocksValueUSD))
	assert.Equal(t, "0", string(*portfolio.CryptoValueUSD))
	assert.Nil(t, portfolio.StocksEquityUSD, "no cash, no equity")
}

func TestIncompletePortfolioWithholdsTheSplit(t *testing.T) {
	store := newTestStore(t)
	voo := registerETF(t, store, "VOO")
	btc := registerCrypto(t, store, "BTCUSD")
	ref := date(2026, 5, 15)

	_, err := record(t, store, voo.ID, domain.EventBuy, "10", "-4000", date(2026, 5, 2))
	require.NoError(t, err)
	_, err = record(t, store, btc.ID, domain.EventBuy, "1", "-1", date(2026, 5, 2))
	require.NoError(t, err)
	insertPrice(t, store, voo.ID, date(2026, 5, 15), "400") // BTC has no price

	portfolio, err := store.GetPortfolio(context.Background(), &ref)
	require.NoError(t, err)
	assert.False(t, portfolio.Complete)
	assert.Nil(t, portfolio.SecuritiesValueUSD)
	assert.Nil(t, portfolio.StocksValueUSD)
	assert.Nil(t, portfolio.CryptoValueUSD)
}

// cryptoSeries seeds snapshots for VOO and BTCUSD over three session dates, VOO rising and BTC collapsing.
func cryptoSeries(t *testing.T, store *Stores) (voo, btc domain.Instrument) {
	t.Helper()

	voo, btc = registerETF(t, store, "VOO"), registerCrypto(t, store, "BTCUSD")

	for day, prices := range map[int][2]string{12: {"100", "1000"}, 13: {"110", "500"}, 14: {"120", "250"}} {
		seedPosition(t, store, voo.ID, date(2026, 1, day), "1", prices[0])
		seedPosition(t, store, btc.ID, date(2026, 1, day), "1", prices[1])
	}

	return voo, btc
}

func TestPortfolioMonitorsJudgeStocksOnly(t *testing.T) {
	store := newTestStore(t)
	cryptoSeries(t, store)
	ctx := context.Background()

	high, err := store.Monitors.GetHighState(ctx)
	require.NoError(t, err)
	require.NotNil(t, high)
	assert.Equal(t, "120", string(high.ValueUSD))
	assert.True(t, high.NewHigh, "the stocks rise although crypto collapses")

	state, err := store.Monitors.GetDrawdownState(ctx, "5")
	require.NoError(t, err)
	assert.Equal(t, "120", string(state.ValueUSD))
	assert.Equal(t, "0", string(state.DrawdownPercent))

	movement, err := store.Monitors.GetMarketMovement(ctx, window(t, "1d"), "1")
	require.NoError(t, err)
	require.NotNil(t, movement)
	assert.Equal(t, "120", string(movement.EndValueUSD))
	assert.Equal(t, "110", string(movement.StartValueUSD))
	assert.Equal(t, "10", string(movement.MarketUSD))
	require.Len(t, movement.Gainers, 1)
	assert.Equal(t, "VOO", movement.Gainers[0].Symbol)
	assert.Empty(t, movement.Losers, "crypto is not a contributor")
}

func TestAllocationDriftLeavesCryptoOut(t *testing.T) {
	store := newTestStore(t)
	cryptoSeries(t, store)

	drift, err := store.Monitors.GetAllocationDrift(context.Background(), []domain.AllocationGroup{
		{Name: "us", Tickers: []string{"VOO", "BTCUSD"}, MaxPercent: decimalOf("90")},
	})
	require.NoError(t, err)
	require.NotNil(t, drift)
	require.Len(t, drift.Groups, 1)

	// VOO is all of the stocks value, so it is above the band; BTCUSD is not a member.
	assert.Equal(t, "above", string(drift.Groups[0].Side))
	assert.Equal(t, "100", string(drift.Groups[0].AllocationPercent))
	assert.Equal(t, []string{"BTCUSD"}, drift.Unregistered)
}

func TestValueHistoryStocksSplitAppearsOnlyWithCrypto(t *testing.T) {
	store := newTestStore(t)
	voo := registerETF(t, store, "VOO")
	ctx := context.Background()

	seedPosition(t, store, voo.ID, date(2026, 1, 12), "1", "100")

	history, err := store.GetValueHistory(ctx, domain.HistoryFilter{})
	require.NoError(t, err)
	assert.Nil(t, history.Stocks)
	assert.Nil(t, history.StocksEquity)
	assert.Nil(t, history.Points[0].StocksValueUSD)

	btc := registerCrypto(t, store, "BTCUSD")
	seedPosition(t, store, btc.ID, date(2026, 1, 13), "1", "1000")
	seedPosition(t, store, voo.ID, date(2026, 1, 13), "1", "110")

	history, err = store.GetValueHistory(ctx, domain.HistoryFilter{})
	require.NoError(t, err)
	require.Len(t, history.Points, 2)
	assert.Equal(t, "1110", string(history.Points[1].SecuritiesValueUSD))
	require.NotNil(t, history.Points[1].StocksValueUSD)
	assert.Equal(t, "110", string(*history.Points[1].StocksValueUSD))
	require.NotNil(t, history.Stocks)
	assert.Equal(t, "110", string(history.Stocks.Latest.ValueUSD))
	assert.Equal(t, "1110", string(history.Securities.Latest.ValueUSD))
	assert.Nil(t, history.StocksEquity, "no cash snapshots, no equity")
}

func TestInstrumentMonitorsResolveCrypto(t *testing.T) {
	store := newTestStore(t)
	voo := registerETF(t, store, "VOO")
	btc := registerCrypto(t, store, "BTCUSD")

	insertPrice(t, store, voo.ID, date(2026, 5, 15), "400")
	insertPrice(t, store, btc.ID, date(2026, 5, 15), "50000")
	insertPrice(t, store, btc.ID, date(2026, 5, 16), "99999") // a weekend price is not the judged date

	target, err := store.Monitors.GetPriceTarget(context.Background(), "BTCUSD", "50000")
	require.NoError(t, err)
	require.NotNil(t, target)
	assert.Equal(t, date(2026, 5, 15), target.Date)
	assert.True(t, target.Reached)
}
