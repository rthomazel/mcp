package handlers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

func TestAddInstrumentRegistersACryptoPair(t *testing.T) {
	store := &fakeStore{}
	provider := &fakeProvider{history: map[string][]domain.PriceBar{"BTCUSD": {newBar(2), newBar(3)}}}

	result, err := newHandler(store, provider).HandleAddInstrument(context.Background(), request(map[string]any{
		"symbol": "btcusd", "exchange": "crypto", "name": "Bitcoin", "instrument_type": "crypto",
	}))

	body := decode(t, result, err).(map[string]any)
	assert.Equal(t, "BTCUSD", body["symbol"])
	assert.Equal(t, "CRYPTO", body["exchange"])
	assert.Equal(t, "CRYPTO", body["instrument_type"])
	assert.Len(t, store.upserted[1], 2)
}

func TestAddInstrumentRejectsACryptoPairOnAnExchange(t *testing.T) {
	store := &fakeStore{}

	result, err := newHandler(store, &fakeProvider{}).HandleAddInstrument(context.Background(), request(map[string]any{
		"symbol": "BTCUSD", "exchange": "NYSE", "name": "Bitcoin", "instrument_type": "CRYPTO",
	}))

	assert.Contains(t, toolError(t, result, err), "exchange of a crypto instrument must be CRYPTO")
	assert.Empty(t, store.instruments)
}

func TestGetPortfolioReportsTheStocksAndCryptoSplit(t *testing.T) {
	securities, stocks, crypto := domain.Decimal("34000"), domain.Decimal("4000"), domain.Decimal("30000")
	equity, stocksEquity := domain.Decimal("40000"), domain.Decimal("10000")
	store := &fakeStore{
		instruments: twoInstruments(),
		portfolio: domain.Portfolio{
			Date: day(3), Complete: true, SecuritiesValueUSD: &securities, StocksValueUSD: &stocks, CryptoValueUSD: &crypto,
			AccountEquityUSD: &equity, StocksEquityUSD: &stocksEquity,
		},
	}

	result, err := newHandler(store, &fakeProvider{}).HandleGetPortfolio(context.Background(), request(nil))

	body := decode(t, result, err).(map[string]any)
	assert.Equal(t, "34000", body["securities_value_usd"])
	assert.Equal(t, "4000", body["stocks_value_usd"])
	assert.Equal(t, "30000", body["crypto_value_usd"])
	assert.Equal(t, "40000", body["account_equity_usd"])
	assert.Equal(t, "10000", body["stocks_equity_usd"])
}

func TestGetPortfolioIncompleteHasNoSplit(t *testing.T) {
	store := &fakeStore{instruments: twoInstruments(), portfolio: domain.Portfolio{Date: day(3)}}

	result, err := newHandler(store, &fakeProvider{}).HandleGetPortfolio(context.Background(), request(nil))

	body := decode(t, result, err).(map[string]any)
	for _, key := range []string{"stocks_value_usd", "crypto_value_usd", "stocks_equity_usd"} {
		assert.Contains(t, body, key)
		assert.Nil(t, body[key], key)
	}
}

func TestGetValueHistoryCarriesTheStocksSplitOnlyWhenPresent(t *testing.T) {
	stocksValue, stocksEquity := domain.Decimal("100"), domain.Decimal("130")
	summary := &domain.SeriesSummary{Latest: domain.Extreme{Date: day(3), ValueUSD: "100"}}
	store := &cashStore{history: domain.ValueHistory{
		From: day(1), To: day(3), WindowDays: 1,
		Points: []domain.ValuePoint{
			{Date: day(2), SecuritiesValueUSD: "1100", StocksValueUSD: &stocksValue, StocksEquityUSD: &stocksEquity},
			{Date: day(3), SecuritiesValueUSD: "1100"},
		},
		Securities: summary, Stocks: summary,
	}}

	result, err := cashHandler(store).HandleGetValueHistory(context.Background(), request(nil))
	body := decode(t, result, err).(map[string]any)

	points := body["points"].([]any)
	require.Len(t, points, 2)
	assert.Equal(t, "100", points[0].(map[string]any)["stocks_value_usd"])
	assert.Equal(t, "130", points[0].(map[string]any)["stocks_equity_usd"])
	assert.NotContains(t, points[1].(map[string]any), "stocks_value_usd", "absent stocks figures are left out of every point")
	assert.NotNil(t, body["stocks"])
	assert.Nil(t, body["stocks_equity"])
}
