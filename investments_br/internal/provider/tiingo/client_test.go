package tiingo

import (
	"context"
	"net/http"
	"net/http/httptest"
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

func server(t *testing.T, bodies map[string]string, seen *http.Request) *Client {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			*seen = *r
		}

		for pair, body := range bodies {
			if r.URL.Path == "/tiingo/fx/"+pair+"/prices" {
				_, _ = w.Write([]byte(body))

				return
			}
		}

		http.Error(w, "no", http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	return NewClient("secret-key", srv.URL)
}

const (
	usdbrl = `[{"date":"2026-11-26T00:00:00.000Z","ticker":"usdbrl","close":5.651798},{"date":"2026-11-27T00:00:00.000Z","ticker":"usdbrl","close":5.559104},{"date":"2026-11-29T00:00:00.000Z","ticker":"usdbrl","close":5.559099}]`
	eurusd = `[{"date":"2026-11-27T00:00:00.000Z","ticker":"eurusd","close":1.0856},{"date":"2026-11-26T00:00:00.000Z","ticker":"eurusd","close":1.09}]`
)

func TestFetchRateUSD(t *testing.T) {
	var seen http.Request

	client := server(t, map[string]string{"usdbrl": usdbrl}, &seen)

	rate, err := client.FetchRate(context.Background(), "usd", day("2026-11-30"))
	require.NoError(t, err)
	require.Equal(t, domain.FXRate{Currency: "USD", Rate: "5.559099", Date: day("2026-11-29")}, rate)

	require.Equal(t, "Token secret-key", seen.Header.Get("Authorization"))
	require.Equal(t, "2026-11-30", seen.URL.Query().Get("endDate"))
	require.Equal(t, "2026-11-20", seen.URL.Query().Get("startDate"))
	require.NotContains(t, seen.URL.String(), "secret-key")
}

func TestFetchRateEUR(t *testing.T) {
	client := server(t, map[string]string{"usdbrl": usdbrl, "eurusd": eurusd}, nil)

	rate, err := client.FetchRate(context.Background(), "EUR", day("2026-11-30"))
	require.NoError(t, err)
	require.Equal(t, "EUR", rate.Currency)
	require.Equal(t, day("2026-11-27"), rate.Date, "the latest day both pairs have")
	require.EqualValues(t, "6.0349633024", rate.Rate, "5.559104 times 1.0856")
}

func TestFetchRatesUSD(t *testing.T) {
	var seen http.Request

	client := server(t, map[string]string{"usdbrl": usdbrl}, &seen)

	rates, err := client.FetchRates(context.Background(), "usd", day("2026-11-20"), day("2026-11-30"))
	require.NoError(t, err)
	require.Equal(t, []domain.FXRate{
		{Currency: "USD", Rate: "5.651798", Date: day("2026-11-26")},
		{Currency: "USD", Rate: "5.559104", Date: day("2026-11-27")},
		{Currency: "USD", Rate: "5.559099", Date: day("2026-11-29")},
	}, rates, "oldest first")

	require.Equal(t, "2026-11-20", seen.URL.Query().Get("startDate"), "the range as asked, one request")
	require.Equal(t, "2026-11-30", seen.URL.Query().Get("endDate"))
}

func TestFetchRatesEUR(t *testing.T) {
	client := server(t, map[string]string{"usdbrl": usdbrl, "eurusd": eurusd}, nil)

	rates, err := client.FetchRates(context.Background(), "EUR", day("2026-11-20"), day("2026-11-30"))
	require.NoError(t, err)
	require.Len(t, rates, 2, "only the days both pairs have")
	require.Equal(t, day("2026-11-26"), rates[0].Date)
	require.EqualValues(t, "6.16045982", rates[0].Rate, "5.651798 times 1.09")
	require.EqualValues(t, "6.0349633024", rates[1].Rate)
}

func TestFetchRatesRefusesOtherCurrencies(t *testing.T) {
	_, err := server(t, nil, nil).FetchRates(context.Background(), "GBP", day("2026-11-20"), day("2026-11-30"))
	require.ErrorIs(t, err, domain.ErrInvalidInput)
}

func TestFetchRateFailures(t *testing.T) {
	ctx := context.Background()

	_, err := server(t, map[string]string{"usdbrl": `[]`}, nil).FetchRate(ctx, "USD", day("2026-11-30"))
	require.ErrorContains(t, err, "no usdbrl rate")

	_, err = server(t, nil, nil).FetchRate(ctx, "USD", day("2026-11-30"))
	require.ErrorContains(t, err, "404")
	require.NotContains(t, err.Error(), "secret-key")

	_, err = server(t, map[string]string{"usdbrl": `not json`}, nil).FetchRate(ctx, "USD", day("2026-11-30"))
	require.ErrorContains(t, err, "parsing")

	_, err = server(t, nil, nil).FetchRate(ctx, "GBP", day("2026-11-30"))
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	_, err = server(t, map[string]string{"usdbrl": usdbrl, "eurusd": `[]`}, nil).FetchRate(ctx, "EUR", day("2026-11-30"))
	require.ErrorContains(t, err, "one day")
}
