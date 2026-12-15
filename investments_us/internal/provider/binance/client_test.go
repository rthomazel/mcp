package binance

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

func utc(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func bnb() domain.Instrument {
	return domain.Instrument{Symbol: "BNBUSD", Exchange: domain.ExchangeCrypto, InstrumentType: domain.InstrumentCrypto}
}

// client serves handler and pins the clock to noon UTC on 2026-12-06, so the open day is that date.
func client(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	c := NewClient(server.URL)
	c.clock = func() time.Time { return utc(2026, 12, 6).Add(12 * time.Hour) }

	return c
}

func candle(day time.Time, closePrice string) string {
	return fmt.Sprintf(`[%d,"1.5","2.5","1.0",%q,"99.5",%d,"1",5,"1","1","0"]`,
		day.UnixMilli(), closePrice, day.Add(24*time.Hour-time.Millisecond).UnixMilli())
}

// daily serves one candle per day from startTime through the open day, at most limit.
func daily(w http.ResponseWriter, r *http.Request) {
	millis, _ := strconv.ParseInt(r.URL.Query().Get("startTime"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	var rows []string

	for day := time.UnixMilli(millis).UTC(); !day.After(utc(2026, 12, 6)) && len(rows) < limit; day = day.AddDate(0, 0, 1) {
		rows = append(rows, candle(day, "3.25"))
	}

	_, _ = w.Write([]byte("[" + strings.Join(rows, ",") + "]"))
}

func TestFetchPricesFromDate(t *testing.T) {
	var query map[string][]string

	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.Query()

		daily(w, r)
	})

	from := utc(2026, 12, 3)
	bars, err := c.FetchPrices(t.Context(), bnb(), &from)
	require.NoError(t, err)

	require.Len(t, bars, 3, "the open day, 2026-12-06, is left out")
	assert.Equal(t, utc(2026, 12, 3), bars[0].Date)
	assert.Equal(t, utc(2026, 12, 5), bars[2].Date)
	assert.Equal(t, domain.PriceBar{
		Date: utc(2026, 12, 3), Open: "1.5", High: "2.5", Low: "1.0", Close: "3.25", AdjustedClose: "3.25",
	}, bars[0], "adjusted close is the close, volume is not kept")
	assert.Equal(t, []string{"BNBUSDT"}, query["symbol"], "USDT stands for USD")
	assert.Equal(t, []string{"1d"}, query["interval"])
}

func TestFetchPricesInWindows(t *testing.T) {
	requests := 0
	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		requests++

		daily(w, r)
	})

	bars, err := c.FetchPrices(t.Context(), bnb(), nil)
	require.NoError(t, err)

	days := int(utc(2026, 12, 6).Sub(utc(2017, 1, 1)).Hours() / 24)
	require.Len(t, bars, days, "from 2017-01-01 through the last completed day")
	assert.Equal(t, days/candlesPerRequest+1, requests, "a full window asks again")

	for i := 1; i < len(bars); i++ {
		require.True(t, bars[i].Date.After(bars[i-1].Date), "ascending without a repeat")
	}
}

func TestFetchPricesPairs(t *testing.T) {
	c := client(t, daily)
	from := utc(2026, 12, 5)

	for _, symbol := range []string{"BNBUSDT", "USD", "BNB"} {
		instrument := bnb()
		instrument.Symbol = symbol

		_, err := c.FetchPrices(t.Context(), instrument, &from)
		require.ErrorIs(t, err, domain.ErrSymbolNotFound, symbol)
	}

	equity := bnb()
	equity.InstrumentType = domain.InstrumentETF

	_, err := c.FetchPrices(t.Context(), equity, &from)
	require.ErrorIs(t, err, domain.ErrSymbolNotFound, "only crypto has a pair")
}

func TestFetchPricesFailures(t *testing.T) {
	from := utc(2026, 12, 5)

	for name, test := range map[string]struct {
		status int
		body   string
		is     error
	}{
		"unlisted pair": {http.StatusBadRequest, `{"code":-1121,"msg":"Invalid symbol."}`, domain.ErrSymbolNotFound},
		"throttled":     {http.StatusTooManyRequests, `slow down`, domain.ErrRateLimited},
		"banned":        {http.StatusTeapot, `banned`, domain.ErrRateLimited},
	} {
		c := client(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(test.status)
			_, _ = w.Write([]byte(test.body))
		})

		_, err := c.FetchPrices(t.Context(), bnb(), &from)
		require.ErrorIs(t, err, test.is, name)
	}

	c := client(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	})

	_, err := c.FetchPrices(t.Context(), bnb(), &from)
	require.ErrorContains(t, err, "status 500: boom")

	for name, body := range map[string]string{
		"not json":      `<html>`,
		"short row":     `[[1,"1","2"]]`,
		"bad price":     `[[1767312000000,"1","2","1","x","9"]]`,
		"zero close":    `[[1767312000000,"1","2","1","0","9"]]`,
		"repeated date": "[" + candle(utc(2026, 12, 2), "1") + "," + candle(utc(2026, 12, 2), "1") + "]",
	} {
		c := client(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) })

		_, err := c.FetchPrices(t.Context(), bnb(), &from)
		require.Error(t, err, name)
	}
}

func TestFetchPricesNothingYet(t *testing.T) {
	c := client(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`[]`)) })

	from := utc(2026, 12, 5)
	bars, err := c.FetchPrices(t.Context(), bnb(), &from)
	require.NoError(t, err, "no candle from a date is not an error")
	assert.Empty(t, bars)

	_, err = c.FetchPrices(t.Context(), bnb(), nil)
	require.ErrorIs(t, err, domain.ErrSymbolNotFound, "a whole history is never empty")
}
