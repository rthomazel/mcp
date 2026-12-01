package brapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

func day(value string) time.Time {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}

	return parsed
}

type request struct{ path, rangeParam, auth string }

func server(t *testing.T, token string, status int, body string) (*Client, func() []request) {
	t.Helper()

	var (
		mutex    sync.Mutex
		requests []request
	)

	handler := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		requests = append(requests, request{r.URL.Path, r.URL.Query().Get("range"), r.Header.Get("Authorization")})
		mutex.Unlock()

		require.Equal(t, "1d", r.URL.Query().Get("interval"))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(handler.Close)

	client, err := NewClient(handler.URL, token)
	require.NoError(t, err)

	client.clock = func() time.Time { return day("2026-12-01") }

	return client, func() []request {
		mutex.Lock()
		defer mutex.Unlock()

		return requests
	}
}

// 1793674800 is 2026-11-03 at midnight in São Paulo; the rows are a day apart.
const history = `{"results":[{"symbol":"IMAB11","historicalDataPrice":[
 {"date":1793674800,"open":null,"high":117.71,"low":116.98,"close":117.7,"volume":104293,"adjustedClose":117.7},
 {"date":1793761200,"open":null,"high":118.87,"low":117.87,"close":118.06,"volume":182375,"adjustedClose":118.06},
 {"date":1793847600,"open":null,"high":null,"low":null,"close":null,"volume":null,"adjustedClose":null},
 {"date":1793934000,"open":null,"high":118.62,"low":118.1,"close":118.55,"volume":104607,"adjustedClose":118.55}]}]}`

func TestFetchPrices(t *testing.T) {
	client, requests := server(t, "secret", http.StatusOK, history)

	got, err := client.FetchPrices(context.Background(), "imab11", day("2026-11-04"), day("2026-11-30"))
	require.NoError(t, err)

	volume, last := int64(182375), int64(104607)
	require.Equal(t, []domain.PricePoint{
		{Date: day("2026-11-04"), Price: "118.06", High: "118.87", Low: "117.87", Volume: &volume},
		{Date: day("2026-11-06"), Price: "118.55", High: "118.62", Low: "118.1", Volume: &last},
	}, got, "the row before the range and the day without a close are left out")

	require.Equal(t, []request{{"/api/quote/imab11", "1mo", "Bearer secret"}}, requests())
}

func TestRangeFor(t *testing.T) {
	client, _ := server(t, "", http.StatusOK, history)

	for from, want := range map[string]string{
		"2026-11-30": "5d", "2026-11-10": "1mo", "2026-10-01": "3mo", "2026-06-15": "6mo",
		"2026-01-02": "1y", "2025-06-01": "2y", "2022-01-01": "5y", "2018-01-01": "10y", "2010-01-01": "max",
	} {
		require.Equal(t, want, client.rangeFor(day(from)), from)
	}
}

func TestFetchPricesErrors(t *testing.T) {
	ctx := context.Background()

	client, requests := server(t, "", http.StatusForbidden, `{"message":"range not allowed"}`)
	_, err := client.FetchPrices(ctx, "IMAB11", day("2020-01-01"), day("2026-11-30"))
	require.ErrorContains(t, err, "status 403")
	require.Empty(t, requests()[0].auth)

	client, _ = server(t, "", http.StatusOK, `{"results":[],"message":"not found"}`)
	_, err = client.FetchPrices(ctx, "NOPE", day("2026-11-01"), day("2026-11-30"))
	require.ErrorContains(t, err, "no result")

	client, _ = server(t, "", http.StatusOK, `{"results":[{"historicalDataPrice":[{"date":1793761200,"close":1.5e400}]}]}`)
	_, err = client.FetchPrices(ctx, "IMAB11", day("2026-11-01"), day("2026-11-30"))
	require.Error(t, err)
}
