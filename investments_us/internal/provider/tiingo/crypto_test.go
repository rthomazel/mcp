package tiingo

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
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

func btc() domain.Instrument {
	return domain.Instrument{Symbol: "BTCUSD", Exchange: domain.ExchangeCrypto, InstrumentType: domain.InstrumentCrypto}
}

// cryptoClient serves handler and pins the clock to noon UTC on 2026-12-06, so the open day is that date.
func cryptoClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client := NewClient("secret-key", server.URL)
	client.clock = func() time.Time { return utc(2026, 12, 6).Add(12 * time.Hour) }

	return client
}

func cryptoBar(date time.Time, closePrice string) string {
	return fmt.Sprintf(`{"date":%q,"open":1.5,"high":2.5,"low":1,"close":%s,"volume":12.5,"volumeNotional":99,"tradesDone":7}`,
		date.Format("2006-01-02T15:04:05+00:00"), closePrice)
}

func cryptoBody(bars ...string) string {
	return `[{"ticker":"btcusd","baseCurrency":"btc","quoteCurrency":"usd","priceData":[` + strings.Join(bars, ",") + `]}]`
}

// daily serves one bar per day in the requested window.
func daily(w http.ResponseWriter, r *http.Request) {
	start, _ := time.Parse(time.DateOnly, r.URL.Query().Get("startDate"))
	end, _ := time.Parse(time.DateOnly, r.URL.Query().Get("endDate"))

	var bars []string
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		bars = append(bars, cryptoBar(day, "100"))
	}

	_, _ = w.Write([]byte(cryptoBody(bars...)))
}

func TestFetchCryptoRequest(t *testing.T) {
	var got *http.Request

	client := cryptoClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(context.Background())

		_, _ = w.Write([]byte(cryptoBody(cryptoBar(utc(2026, 12, 4), "45432.60374385636"))))
	})

	from := utc(2026, 12, 4)
	bars, err := client.FetchPrices(context.Background(), btc(), &from)
	require.NoError(t, err)
	require.Len(t, bars, 1)

	assert.Equal(t, cryptoPath, got.URL.Path)
	assert.Equal(t, "btcusd", got.URL.Query().Get("tickers"), "the ticker is the lower-case pair")
	assert.Equal(t, "2026-12-04", got.URL.Query().Get("startDate"))
	assert.Equal(t, "2026-12-06", got.URL.Query().Get("endDate"))
	assert.Equal(t, "1day", got.URL.Query().Get("resampleFreq"))
	assert.Equal(t, "Token secret-key", got.Header.Get("Authorization"))
	assert.NotContains(t, got.URL.String(), "secret-key")
}

func TestFetchCryptoKeepsTheExactPriceText(t *testing.T) {
	client := cryptoClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(cryptoBody(cryptoBar(utc(2026, 12, 4), "43611.645223708874"))))
	})

	from := utc(2026, 12, 4)
	bars, err := client.FetchPrices(context.Background(), btc(), &from)
	require.NoError(t, err)
	require.Len(t, bars, 1)

	assert.Equal(t, utc(2026, 12, 4), bars[0].Date)
	assert.Equal(t, domain.Decimal("43611.645223708874"), bars[0].Close)
	assert.Equal(t, bars[0].Close, bars[0].AdjustedClose, "crypto has no adjustments")
	assert.Equal(t, domain.Decimal("1.5"), bars[0].Open)
	assert.Zero(t, bars[0].Volume, "volume is not used")
}

func TestFetchCryptoDropsTheOpenDay(t *testing.T) {
	client := cryptoClient(t, daily)

	from := utc(2026, 12, 4)
	bars, err := client.FetchPrices(context.Background(), btc(), &from)
	require.NoError(t, err)

	require.Len(t, bars, 2)
	assert.Equal(t, utc(2026, 12, 4), bars[0].Date)
	assert.Equal(t, utc(2026, 12, 5), bars[1].Date, "2026-12-06 is still open")
}

func TestFetchCryptoReadsAFullHistoryInWindows(t *testing.T) {
	var spans []int

	client := cryptoClient(t, func(w http.ResponseWriter, r *http.Request) {
		start, _ := time.Parse(time.DateOnly, r.URL.Query().Get("startDate"))
		end, _ := time.Parse(time.DateOnly, r.URL.Query().Get("endDate"))
		spans = append(spans, int(end.Sub(start).Hours()/24)+1)

		daily(w, r)
	})

	bars, err := client.FetchPrices(context.Background(), btc(), nil)
	require.NoError(t, err)

	require.Len(t, spans, 2, "2010 to today needs two windows")

	for _, span := range spans {
		assert.LessOrEqual(t, span, cryptoWindowDays, "no window may reach the provider's 5000 day cut-off")
	}

	require.NotEmpty(t, bars)
	assert.Equal(t, utc(2010, 1, 1), bars[0].Date)
	assert.Equal(t, utc(2026, 12, 5), bars[len(bars)-1].Date)

	// Windows neither overlap nor leave a gap.
	for i := 1; i < len(bars); i++ {
		assert.Equal(t, bars[i-1].Date.AddDate(0, 0, 1), bars[i].Date)
	}
}

func TestFetchCryptoUnknownPair(t *testing.T) {
	client := cryptoClient(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("[]")) })

	_, err := client.FetchPrices(context.Background(), btc(), nil)
	require.ErrorIs(t, err, domain.ErrSymbolNotFound)

	// With a start date an empty answer only means no completed day since then.
	from := utc(2026, 12, 6)
	bars, err := client.FetchPrices(context.Background(), btc(), &from)
	require.NoError(t, err)
	assert.Empty(t, bars)
	assert.NotNil(t, bars)
}

func TestFetchCryptoFailures(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
		is     error
		text   string
	}{
		"rate limited":       {http.StatusTooManyRequests, "", domain.ErrRateLimited, ""},
		"server error":       {http.StatusInternalServerError, "boom", nil, "status 500"},
		"not json":           {http.StatusOK, "<html>", nil, "decoding"},
		"exponent price":     {http.StatusOK, cryptoBody(cryptoBar(utc(2026, 12, 4), "1e-05")), nil, "record 1"},
		"zero close":         {http.StatusOK, cryptoBody(cryptoBar(utc(2026, 12, 4), "0")), nil, "must be positive"},
		"bad date":           {http.StatusOK, cryptoBody(`{"date":"yesterday","open":1,"high":1,"low":1,"close":1}`), nil, "parsing date"},
		"dates out of order": {http.StatusOK, cryptoBody(cryptoBar(utc(2026, 12, 5), "1"), cryptoBar(utc(2026, 12, 4), "1")), nil, "not after the previous"},
	} {
		t.Run(name, func(t *testing.T) {
			client := cryptoClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})

			from := utc(2026, 12, 1)
			bars, err := client.FetchPrices(context.Background(), btc(), &from)
			require.Error(t, err)
			assert.Nil(t, bars, "one bad row fails the whole fetch")

			if tc.is != nil {
				require.ErrorIs(t, err, tc.is)
			}

			assert.Contains(t, err.Error(), tc.text)
			assert.NotContains(t, err.Error(), "secret-key")
		})
	}
}

func TestFetchRoutesByInstrumentType(t *testing.T) {
	var paths []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)

		if r.URL.Path == cryptoPath {
			_, _ = w.Write([]byte("[]"))

			return
		}

		_, _ = w.Write([]byte(csvHeader))
	}))
	defer server.Close()

	client := NewClient("k", server.URL)
	now := time.Now().UTC()
	from := utc(now.Year(), now.Month(), now.Day())

	_, err := client.FetchPrices(context.Background(), stock("VOO"), &from)
	require.NoError(t, err)
	_, err = client.FetchPrices(context.Background(), btc(), &from)
	require.NoError(t, err)

	assert.Equal(t, []string{"/tiingo/daily/VOO/prices", cryptoPath}, paths)
}
