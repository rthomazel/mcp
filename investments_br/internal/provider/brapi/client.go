package brapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	defaultBaseURL = "https://brapi.dev"
	maxBody        = 32 << 20
	// zone is where the exchange's days are counted: a row's date is midnight there.
	zone = "America/Sao_Paulo"
)

// ranges are the history ranges the API accepts, shortest first, with the days each reaches back.
var ranges = []struct {
	name string
	days int
}{
	{"5d", 5}, {"1mo", 31}, {"3mo", 93}, {"6mo", 186}, {"1y", 366}, {"2y", 731}, {"5y", 1827}, {"10y", 3653},
}

// Client reads daily prices from brapi. It implements domain.QuoteProvider.
type Client struct {
	http     *http.Client
	baseURL  string
	token    string
	location *time.Location
	clock    func() time.Time
}

var _ domain.QuoteProvider = (*Client)(nil)

// NewClient builds a client for the API at baseURL, brapi's when empty, sending token as a bearer token
// when it is not empty.
func NewClient(baseURL, token string) (*Client, error) {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	location, err := time.LoadLocation(zone)
	if err != nil {
		return nil, fmt.Errorf("loading zone %s: %w", zone, err)
	}

	return &Client{
		http: &http.Client{Timeout: 60 * time.Second}, baseURL: baseURL, token: token, location: location, clock: time.Now,
	}, nil
}

// Name identifies the provider in the updates log.
func (c *Client) Name() string { return "brapi" }

type response struct {
	Results []struct {
		History []row `json:"historicalDataPrice"`
	} `json:"results"`
	Message string `json:"message"`
}

// row is one day as the API sends it; the amounts stay as the text the source wrote.
type row struct {
	Date   int64        `json:"date"`
	High   *json.Number `json:"high"`
	Low    *json.Number `json:"low"`
	Close  *json.Number `json:"close"`
	Volume *json.Number `json:"volume"`
}

// FetchPrices returns the daily closes of the ticker from the first date to the last, inclusive,
// ascending, asking once for the shortest range that reaches back to the first date. Days with no
// close are left out.
func (c *Client) FetchPrices(ctx context.Context, ticker string, from, to decimal.Date) ([]domain.PricePoint, error) {
	query := url.Values{"interval": {"1d"}, "range": {c.rangeFor(from)}}
	address := fmt.Sprintf("%s/api/quote/%s?%s", c.baseURL, url.PathEscape(ticker), query.Encode())

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}

	reply, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("requesting %s prices: %w", ticker, err)
	}
	defer func() { _ = reply.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(reply.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("reading %s prices: %w", ticker, err)
	}

	if reply.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("requesting %s prices: status %d: %.200s", ticker, reply.StatusCode, body)
	}

	var parsed response
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("decoding %s prices: %w", ticker, err)
	}

	if len(parsed.Results) == 0 {
		return nil, fmt.Errorf("requesting %s prices: no result: %.200s", ticker, parsed.Message)
	}

	return c.points(ticker, parsed.Results[0].History, from, to)
}

// rangeFor is the shortest range that reaches back to the date, counted from today.
func (c *Client) rangeFor(from decimal.Date) string {
	age := int(c.clock().Sub(from).Hours() / 24)

	for _, candidate := range ranges {
		if age <= candidate.days {
			return candidate.name
		}
	}

	return "max"
}

func (c *Client) points(ticker string, history []row, from, to decimal.Date) ([]domain.PricePoint, error) {
	points := make([]domain.PricePoint, 0, len(history))

	for _, item := range history {
		moment := time.Unix(item.Date, 0).In(c.location)
		date := time.Date(moment.Year(), moment.Month(), moment.Day(), 0, 0, 0, 0, time.UTC)

		if item.Close == nil || date.Before(from) || date.After(to) {
			continue
		}

		point := domain.PricePoint{Date: date}

		var err error
		if point.Price, err = decimal.Parse(item.Close.String()); err != nil {
			return nil, fmt.Errorf("%s close on %s: %w", ticker, date.Format(time.DateOnly), err)
		}

		if item.High != nil {
			point.High = decimal.Decimal(item.High.String())
		}

		if item.Low != nil {
			point.Low = decimal.Decimal(item.Low.String())
		}

		if item.Volume != nil {
			volume, err := item.Volume.Int64()
			if err != nil {
				return nil, fmt.Errorf("%s volume on %s: %w", ticker, date.Format(time.DateOnly), err)
			}

			point.Volume = &volume
		}

		points = append(points, point)
	}

	return points, nil
}
