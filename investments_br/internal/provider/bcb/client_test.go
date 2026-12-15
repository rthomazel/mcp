package bcb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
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

type asked struct{ path, from, to string }

func server(t *testing.T, status int, body string) (*Client, func() []asked) {
	t.Helper()

	var (
		mutex    sync.Mutex
		requests []asked
	)

	handler := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		requests = append(requests, asked{r.URL.Path, r.URL.Query().Get("dataInicial"), r.URL.Query().Get("dataFinal")})
		mutex.Unlock()

		require.Equal(t, "json", r.URL.Query().Get("formato"))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(handler.Close)

	client := NewClient(handler.URL)
	client.backoff = time.Millisecond

	return client, func() []asked {
		mutex.Lock()
		defer mutex.Unlock()

		return requests
	}
}

func TestFetchRates(t *testing.T) {
	client, requests := server(t, http.StatusOK, `[{"data":"25/11/2026","valor":"0.050788"},{"data":"26/11/2026","valor":"0.050788"}]`)

	rates, err := client.FetchRates(context.Background(), domain.IndexCDI, day("2026-11-20"), day("2026-11-30"))
	require.NoError(t, err)
	require.Equal(t, []domain.Rate{
		{IndexName: "CDI", Date: day("2026-11-25"), Value: "0.050788"},
		{IndexName: "CDI", Date: day("2026-11-26"), Value: "0.050788"},
	}, rates)
	require.Equal(t, []asked{{"/dados/serie/bcdata.sgs.12/dados", "20/11/2026", "30/11/2026"}}, requests())
	require.Equal(t, "bcb", client.Name())
}

func TestFetchRatesSeries(t *testing.T) {
	for index, path := range map[string]string{
		domain.IndexCDI: "/dados/serie/bcdata.sgs.12/dados", domain.IndexSelic: "/dados/serie/bcdata.sgs.11/dados",
		domain.IndexIPCA: "/dados/serie/bcdata.sgs.433/dados",
	} {
		client, requests := server(t, http.StatusOK, `[]`)

		_, err := client.FetchRates(context.Background(), index, day("2026-01-01"), day("2026-01-31"))
		require.NoError(t, err)
		require.Equal(t, path, requests()[0].path, index)
	}
}

func TestFetchRatesWindows(t *testing.T) {
	client, requests := server(t, http.StatusOK, `[]`)

	_, err := client.FetchRates(context.Background(), domain.IndexCDI, day("2005-01-01"), day("2026-01-01"))
	require.NoError(t, err)
	require.Equal(t, []asked{
		{"/dados/serie/bcdata.sgs.12/dados", "01/01/2005", "31/12/2014"},
		{"/dados/serie/bcdata.sgs.12/dados", "01/01/2015", "31/12/2024"},
		{"/dados/serie/bcdata.sgs.12/dados", "01/01/2025", "01/01/2026"},
	}, requests(), "no window is longer than ten years")
}

func TestFetchRatesNothingPublished(t *testing.T) {
	client, _ := server(t, http.StatusNotFound, `{"error":"no data"}`)

	rates, err := client.FetchRates(context.Background(), domain.IndexCDI, day("2026-12-01"), day("2026-12-05"))
	require.NoError(t, err, "the API answers 404 for a range with no value")
	require.Empty(t, rates)
}

func TestFetchRatesFailures(t *testing.T) {
	ctx := context.Background()

	client, _ := server(t, http.StatusInternalServerError, "boom")
	_, err := client.FetchRates(ctx, domain.IndexCDI, day("2026-01-01"), day("2026-01-02"))
	require.ErrorContains(t, err, "status 500: boom")

	for name, body := range map[string]string{
		"not json":    `<html>`,
		"bad date":    `[{"data":"2026-01-01","valor":"1"}]`,
		"bad value":   `[{"data":"01/01/2026","valor":"1,5"}]`,
		"empty value": `[{"data":"01/01/2026","valor":""}]`,
	} {
		client, _ := server(t, http.StatusOK, body)
		_, err := client.FetchRates(ctx, domain.IndexCDI, day("2026-01-01"), day("2026-01-02"))
		require.Error(t, err, name)
	}

	_, err = client.FetchRates(ctx, "DI", day("2026-01-01"), day("2026-01-02"))
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	unreachable := NewClient("http://127.0.0.1:1")
	unreachable.backoff = time.Millisecond
	_, err = unreachable.FetchRates(ctx, domain.IndexCDI, day("2026-01-01"), day("2026-01-02"))
	require.Error(t, err)
}

func flaky(t *testing.T, failures int, status int, failBody string) (*Client, func() int) {
	t.Helper()

	var calls atomic.Int32

	handler := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if int(calls.Add(1)) <= failures {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(failBody))

			return
		}

		_, _ = w.Write([]byte(`[{"data":"25/11/2026","valor":"0.050788"}]`))
	}))
	t.Cleanup(handler.Close)

	client := NewClient(handler.URL)
	client.backoff = time.Millisecond

	return client, func() int { return int(calls.Load()) }
}

func TestFetchRatesRetries(t *testing.T) {
	ctx := context.Background()

	for name, failure := range map[string]struct {
		status int
		body   string
	}{
		"outage page": {http.StatusServiceUnavailable, "<html>"},
		"throttled":   {http.StatusTooManyRequests, "slow down"},
		"html as 200": {http.StatusOK, "<html>"},
	} {
		client, calls := flaky(t, retries, failure.status, failure.body)
		rates, err := client.FetchRates(ctx, domain.IndexCDI, day("2026-11-20"), day("2026-11-30"))
		require.NoError(t, err, name)
		require.Len(t, rates, 1, name)
		require.Equal(t, retries+1, calls(), name)
	}

	client, calls := flaky(t, retries+1, http.StatusServiceUnavailable, "down")
	_, err := client.FetchRates(ctx, domain.IndexCDI, day("2026-11-20"), day("2026-11-30"))
	require.ErrorContains(t, err, "status 503: down")
	require.Equal(t, retries+1, calls(), "gives up after the last retry")

	client, calls = flaky(t, 1, http.StatusBadRequest, "bad range")
	_, err = client.FetchRates(ctx, domain.IndexCDI, day("2026-11-20"), day("2026-11-30"))
	require.ErrorContains(t, err, "status 400")
	require.Equal(t, 1, calls(), "a client error is not retried")

	client, _ = flaky(t, retries, http.StatusServiceUnavailable, "down")
	client.backoff = time.Hour

	cancelled, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()

	_, err = client.FetchRates(cancelled, domain.IndexCDI, day("2026-11-20"), day("2026-11-30"))
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
