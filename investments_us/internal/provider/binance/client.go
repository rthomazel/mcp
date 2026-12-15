package binance

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

const (
	defaultBaseURL = "https://api.binance.com"
	providerName   = "binance"
	klinesPath     = "/api/v3/klines"
	// candlesPerRequest is the most candles the endpoint returns at once.
	candlesPerRequest = 1000
	requestTimeout    = 30 * time.Second
	maxBody           = 8 << 20
	maxErrorBodyBytes = 200
	quoteSuffix       = "USD"
	// the oldest candle asked for when the whole history is wanted
	earliestDate = "2017-01-01"
	// a candle row: open time in ms, then open, high, low, close as text, then fields not used
	candleFields = 5
)

var _ domain.PriceProvider = (*Client)(nil)

// Client fetches daily crypto candles from Binance. The endpoint needs no key.
type Client struct {
	httpClient *http.Client
	baseURL    string
	clock      func() time.Time // decides the current UTC day
}

// NewClient builds a Client; an empty baseURL means the public API.
func NewClient(baseURL string) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	return &Client{httpClient: &http.Client{Timeout: requestTimeout}, baseURL: baseURL, clock: time.Now}
}

// Name returns the provider name.
func (c *Client) Name() string {
	return providerName
}

// FetchPrices returns the completed UTC days of the instrument's USDT pair from the date
// inclusive, or the whole history when from is nil. USDT stands for USD.
func (c *Client) FetchPrices(ctx context.Context, instrument domain.Instrument, from *domain.Date) ([]domain.PriceBar, error) {
	pair, ok := pairOf(instrument)
	if !ok {
		return nil, fmt.Errorf("%w: %s has no Binance pair", domain.ErrSymbolNotFound, instrument.Symbol)
	}

	start, _ := time.Parse(time.DateOnly, earliestDate)
	if from != nil {
		start = from.UTC()
	}

	now := c.clock().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	bars := []domain.PriceBar{}

	for !start.After(today) {
		window, err := c.fetchWindow(ctx, pair, start, today)
		if err != nil {
			return nil, err
		}

		bars = append(bars, window...)

		if len(window) < candlesPerRequest {
			break
		}

		start = window[len(window)-1].Date.AddDate(0, 0, 1)
	}

	// an unknown pair is an error above; a listed one has candles for its whole history
	if len(bars) == 0 && from == nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrSymbolNotFound, instrument.Symbol)
	}

	return bars, nil
}

// pairOf maps a crypto USD pair such as BNBUSD to its Binance pair, BNBUSDT.
func pairOf(instrument domain.Instrument) (string, bool) {
	if instrument.InstrumentType != domain.InstrumentCrypto {
		return "", false
	}

	base, ok := strings.CutSuffix(strings.ToUpper(instrument.Symbol), quoteSuffix)
	if !ok || base == "" {
		return "", false
	}

	return base + quoteSuffix + "T", true
}

// fetchWindow reads up to candlesPerRequest daily candles from start, keeping the completed days.
func (c *Client) fetchWindow(ctx context.Context, pair string, start, today time.Time) ([]domain.PriceBar, error) {
	query := url.Values{
		"symbol": {pair}, "interval": {"1d"}, "limit": {strconv.Itoa(candlesPerRequest)},
		"startTime": {strconv.FormatInt(start.UnixMilli(), 10)},
	}

	body, err := c.get(ctx, c.baseURL+klinesPath+"?"+query.Encode(), pair)
	if err != nil {
		return nil, err
	}

	return parseCandles(body, today)
}

func (c *Client) get(ctx context.Context, endpoint, pair string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err // drop the URL, keep the cause
		}

		return nil, fmt.Errorf("requesting candles for %s: %w", pair, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("reading candles for %s: %w", pair, err)
	}

	return body, checkResponse(resp.StatusCode, body, pair)
}

// checkResponse maps failures. Binance answers an unlisted pair with status 400 and code -1121,
// and throttles with 429, or 418 once banned.
func checkResponse(status int, body []byte, pair string) error {
	switch {
	case status == http.StatusOK:
		return nil
	case status == http.StatusTooManyRequests || status == http.StatusTeapot:
		return domain.ErrRateLimited
	case status == http.StatusBadRequest && bytes.Contains(body, []byte(`"code":-1121`)):
		return fmt.Errorf("%w: %s", domain.ErrSymbolNotFound, pair)
	}

	return fmt.Errorf("provider returned status %d: %s", status, truncate(body))
}

func truncate(body []byte) string {
	text := strings.TrimSpace(string(body))
	if len(text) > maxErrorBodyBytes {
		text = text[:maxErrorBodyBytes]
	}

	return text
}

// parseCandles reads the rows of a klines body and skips the day that is not over, so a stored
// day is always final. One bad row fails the whole fetch.
func parseCandles(body []byte, today domain.Date) ([]domain.PriceBar, error) {
	var rows [][]json.RawMessage
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("decoding body: %w", err)
	}

	bars := make([]domain.PriceBar, 0, len(rows))

	for position, row := range rows {
		bar, err := parseCandle(row)
		if err != nil {
			return nil, fmt.Errorf("record %d: %w", position+1, err)
		}

		if !bar.Date.Before(today) {
			continue
		}

		if len(bars) > 0 && !bar.Date.After(bars[len(bars)-1].Date) {
			return nil, fmt.Errorf("record %d: date %s is not after the previous date", position+1, bar.Date.Format(time.DateOnly))
		}

		bars = append(bars, bar)
	}

	return bars, nil
}

func parseCandle(row []json.RawMessage) (domain.PriceBar, error) {
	if len(row) < candleFields {
		return domain.PriceBar{}, fmt.Errorf("%d fields, want at least %d", len(row), candleFields)
	}

	var openTime int64
	if err := json.Unmarshal(row[0], &openTime); err != nil {
		return domain.PriceBar{}, fmt.Errorf("parsing open time: %w", err)
	}

	prices := [4]string{}

	for i := range prices {
		if err := json.Unmarshal(row[i+1], &prices[i]); err != nil {
			return domain.PriceBar{}, fmt.Errorf("parsing price %d: %w", i+1, err)
		}
	}

	stamp := time.UnixMilli(openTime).UTC()
	closePrice := domain.Decimal(prices[3])
	bar := domain.PriceBar{
		Date: time.Date(stamp.Year(), stamp.Month(), stamp.Day(), 0, 0, 0, 0, time.UTC),
		Open: domain.Decimal(prices[0]), High: domain.Decimal(prices[1]), Low: domain.Decimal(prices[2]),
		Close: closePrice, AdjustedClose: closePrice,
	}

	return bar, bar.Validate()
}
