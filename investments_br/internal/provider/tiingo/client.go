package tiingo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	defaultBaseURL = "https://api.tiingo.com"
	providerName   = "tiingo"
	requestTimeout = 30 * time.Second
	// lookback is how many days before the date the request reaches, so a weekend or holiday finds the day before.
	lookback = 10
	maxBody  = 1 << 20

	pairUSDBRL = "usdbrl"
	pairEURUSD = "eurusd"
)

// Client fetches foreign exchange rates from Tiingo. The API key travels only in the Authorization header and
// never appears in a URL, log or error.
type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

// NewClient builds a Client; an empty baseURL means the public API.
func NewClient(apiKey, baseURL string) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	return &Client{httpClient: &http.Client{Timeout: requestTimeout}, baseURL: baseURL, apiKey: apiKey}
}

// Name returns the provider name.
func (c *Client) Name() string { return providerName }

// FetchRate returns the BRL per unit of currency on the latest day on or before date that has a rate. USD is the
// USD/BRL close. Tiingo has no EUR/BRL, so EUR is that close times the EUR/USD close of the same day.
func (c *Client) FetchRate(ctx context.Context, currency string, date decimal.Date) (domain.FXRate, error) {
	switch strings.ToUpper(strings.TrimSpace(currency)) {
	case domain.CurrencyUSD:
		closes, err := c.closes(ctx, pairUSDBRL, date)
		if err != nil {
			return domain.FXRate{}, err
		}

		day, ok := latest(closes, nil)
		if !ok {
			return domain.FXRate{}, fmt.Errorf("tiingo has no %s rate up to %s", pairUSDBRL, date.Format(time.DateOnly))
		}

		return domain.FXRate{Currency: domain.CurrencyUSD, Rate: closes[day], Date: day}, nil
	case domain.CurrencyEUR:
		return c.eurRate(ctx, date)
	default:
		return domain.FXRate{}, fmt.Errorf("%w: foreign currency %q is not USD or EUR", domain.ErrInvalidInput, currency)
	}
}

// FetchRates returns the rates of currency on every day from the first to the last, inclusive, that has one, in one
// request per pair: USD is the USD/BRL close and EUR that close times the EUR/USD close of the same day.
func (c *Client) FetchRates(ctx context.Context, currency string, from, to decimal.Date) ([]domain.FXRate, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))

	switch currency {
	case domain.CurrencyUSD, domain.CurrencyEUR:
	default:
		return nil, fmt.Errorf("%w: foreign currency %q is not USD or EUR", domain.ErrInvalidInput, currency)
	}

	dollars, err := c.closesBetween(ctx, pairUSDBRL, from, to)
	if err != nil {
		return nil, err
	}

	var euros map[time.Time]decimal.Decimal

	if currency == domain.CurrencyEUR {
		if euros, err = c.closesBetween(ctx, pairEURUSD, from, to); err != nil {
			return nil, err
		}
	}

	days := make([]time.Time, 0, len(dollars))

	for day := range dollars {
		if _, ok := euros[day]; currency == domain.CurrencyEUR && !ok {
			continue
		}

		days = append(days, day)
	}

	slices.SortFunc(days, func(a, b time.Time) int { return a.Compare(b) })

	rates := make([]domain.FXRate, 0, len(days))

	for _, day := range days {
		rate := dollars[day]

		if currency == domain.CurrencyEUR {
			usdbrl, err := domain.NewAmount(dollars[day])
			if err != nil {
				return nil, err
			}

			product, err := usdbrl.Times(euros[day])
			if err != nil {
				return nil, err
			}

			rate = product.Text()
		}

		rates = append(rates, domain.FXRate{Currency: currency, Rate: rate, Date: day})
	}

	return rates, nil
}

func (c *Client) eurRate(ctx context.Context, date decimal.Date) (domain.FXRate, error) {
	dollars, err := c.closes(ctx, pairUSDBRL, date)
	if err != nil {
		return domain.FXRate{}, err
	}

	euros, err := c.closes(ctx, pairEURUSD, date)
	if err != nil {
		return domain.FXRate{}, err
	}

	day, ok := latest(dollars, euros)
	if !ok {
		return domain.FXRate{}, fmt.Errorf("tiingo has no %s and %s rate on one day up to %s", pairUSDBRL, pairEURUSD, date.Format(time.DateOnly))
	}

	usdbrl, err := domain.NewAmount(dollars[day])
	if err != nil {
		return domain.FXRate{}, err
	}

	rate, err := usdbrl.Times(euros[day])
	if err != nil {
		return domain.FXRate{}, err
	}

	return domain.FXRate{Currency: domain.CurrencyEUR, Rate: rate.Text(), Date: day}, nil
}

// latest returns the newest day of a that is also in b, when b is given.
func latest(a, b map[time.Time]decimal.Decimal) (time.Time, bool) {
	var newest time.Time

	found := false

	for day := range a {
		if b != nil {
			if _, ok := b[day]; !ok {
				continue
			}
		}

		if !found || day.After(newest) {
			newest, found = day, true
		}
	}

	return newest, found
}

type fxBar struct {
	Date  string      `json:"date"`
	Close json.Number `json:"close"`
}

// closes returns the daily closes of a pair up to date, by day.
func (c *Client) closes(ctx context.Context, pair string, date decimal.Date) (map[time.Time]decimal.Decimal, error) {
	return c.closesBetween(ctx, pair, date.AddDate(0, 0, -lookback), date)
}

// closesBetween returns the daily closes of a pair from the first day to the last, inclusive, by day.
func (c *Client) closesBetween(ctx context.Context, pair string, from, to decimal.Date) (map[time.Time]decimal.Decimal, error) {
	query := url.Values{
		"startDate":    {from.Format(time.DateOnly)},
		"endDate":      {to.Format(time.DateOnly)},
		"resampleFreq": {"1day"},
	}
	endpoint := fmt.Sprintf("%s/tiingo/fx/%s/prices?%s", c.baseURL, pair, query.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	req.Header.Set("Authorization", "Token "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err // drop the URL, keep the cause
		}

		return nil, fmt.Errorf("requesting %s: %w", pair, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", pair, err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tiingo answered %d for %s", resp.StatusCode, pair)
	}

	return parseCloses(pair, body)
}

func parseCloses(pair string, body []byte) (map[time.Time]decimal.Decimal, error) {
	var bars []fxBar
	if err := json.Unmarshal(body, &bars); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", pair, err)
	}

	closes := make(map[time.Time]decimal.Decimal, len(bars))

	for _, bar := range bars {
		day, err := time.Parse(time.DateOnly, bar.Date[:min(len(bar.Date), len(time.DateOnly))])
		if err != nil {
			return nil, fmt.Errorf("parsing %s date %q: %w", pair, bar.Date, err)
		}

		if bar.Close == "" {
			continue
		}

		closes[day] = decimal.Decimal(bar.Close.String())
	}

	return closes, nil
}
