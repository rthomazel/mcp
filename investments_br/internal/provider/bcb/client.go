package bcb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	defaultBaseURL = "https://api.bcb.gov.br"
	// windowYears is the longest range one request may ask for, in years.
	windowYears = 10
	dateLayout  = "02/01/2006"
	maxBody     = 8 << 20
	// retries is how many times a failed request is made again; the wait doubles from retryBackoff.
	retries      = 5
	retryBackoff = 2 * time.Second
)

// errTransient marks a failure worth asking again: the API is down or answered a page instead of data.
var errTransient = errors.New("transient failure")

// series are the codes of the time series of each index.
var series = map[string]int{domain.IndexCDI: 12, domain.IndexSelic: 11, domain.IndexIPCA: 433}

// Client reads rates from the Central Bank. It implements domain.RateProvider.
type Client struct {
	http    *http.Client
	baseURL string
	backoff time.Duration // wait before the first retry, a test sets it short
}

var _ domain.RateProvider = (*Client)(nil)

// NewClient builds a client for the API at baseURL, the Central Bank's when empty.
func NewClient(baseURL string) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	return &Client{http: &http.Client{Timeout: 30 * time.Second}, baseURL: baseURL, backoff: retryBackoff}
}

// Name identifies the provider in the updates log.
func (c *Client) Name() string { return "bcb" }

// point is one row of a series as the API sends it.
type point struct {
	Date  string `json:"data"`
	Value string `json:"valor"`
}

// FetchRates returns the rates of index from the first date to the last, inclusive, ascending,
// asking in windows the API accepts.
func (c *Client) FetchRates(ctx context.Context, index string, from, to decimal.Date) ([]domain.Rate, error) {
	code, ok := series[index]
	if !ok {
		return nil, fmt.Errorf("%w: no series for index %q", domain.ErrInvalidInput, index)
	}

	var rates []domain.Rate

	for start := from; !start.After(to); {
		end := start.AddDate(windowYears, 0, -1)
		if end.After(to) {
			end = to
		}

		window, err := c.fetchWindow(ctx, index, code, start, end)
		if err != nil {
			return nil, err
		}

		rates = append(rates, window...)
		start = end.AddDate(0, 0, 1)
	}

	return rates, nil
}

// fetchWindow asks for one window, again after a wait while the failure is transient, up to retries times.
func (c *Client) fetchWindow(ctx context.Context, index string, code int, from, to time.Time) ([]domain.Rate, error) {
	wait := c.backoff

	for attempt := 0; ; attempt++ {
		rates, err := c.requestWindow(ctx, index, code, from, to)
		if err == nil || !errors.Is(err, errTransient) || attempt == retries || ctx.Err() != nil {
			return rates, err
		}

		slog.Warn("requesting rates failed, retrying", "index", index, "attempt", attempt+1, "backoff", wait, "err", err)

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting to retry %s rates: %w", index, ctx.Err())
		case <-time.After(wait):
		}

		wait *= 2
	}
}

func (c *Client) requestWindow(ctx context.Context, index string, code int, from, to time.Time) ([]domain.Rate, error) {
	query := url.Values{"formato": {"json"}, "dataInicial": {from.Format(dateLayout)}, "dataFinal": {to.Format(dateLayout)}}
	address := fmt.Sprintf("%s/dados/serie/bcdata.sgs.%d/dados?%s", c.baseURL, code, query.Encode())

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("requesting %s rates: %w: %w", index, errTransient, err)
	}
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("reading %s rates: %w: %w", index, errTransient, err)
	}

	switch {
	case response.StatusCode == http.StatusNotFound:
		// the API answers a range with no published value with 404
		return nil, nil
	case response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= http.StatusInternalServerError:
		return nil, fmt.Errorf("requesting %s rates: %w: status %d: %.200s", index, errTransient, response.StatusCode, body)
	case response.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("requesting %s rates: status %d: %.200s", index, response.StatusCode, body)
	}

	var points []point
	if err := json.Unmarshal(body, &points); err != nil {
		return nil, fmt.Errorf("decoding %s rates: %w: %w", index, errTransient, err)
	}

	rates := make([]domain.Rate, 0, len(points))

	for _, item := range points {
		date, err := time.Parse(dateLayout, item.Date)
		if err != nil {
			return nil, fmt.Errorf("parsing %s rate date %q: %w", index, item.Date, err)
		}

		value, err := decimal.Parse(item.Value)
		if err != nil {
			return nil, fmt.Errorf("parsing %s rate on %s: %w", index, item.Date, err)
		}

		rates = append(rates, domain.Rate{IndexName: index, Date: date, Value: value})
	}

	return rates, nil
}
