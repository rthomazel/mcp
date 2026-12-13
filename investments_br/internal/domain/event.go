package domain

import (
	"context"
	"fmt"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/notify"
	"github.com/rthomazel/mcp/pkg/outbox"
)

// EventTypes names the event types, dot-separated lowercase words.
type EventTypes struct {
	NotificationFailed string
	SnapshotIncomplete string
	DataRunFailed      string
	PriceTarget        string
	PriceVolatility    string
	InstrumentDrawdown string
	InstrumentATH      string
	PortfolioMovement  string
	PortfolioDrawdown  string
	PortfolioATH       string
	TaxBandStep        string
	AllocationDrift    string
	InstrumentPerf     string
	HoldingMaturity    string
	HoldingCouponDue   string
	ReportStale        string
	InstrumentRecovery string
	PortfolioRecovery  string
}

// Events holds the event type names.
var Events = EventTypes{
	NotificationFailed: "notification.failed",
	SnapshotIncomplete: "notification.snapshot.incomplete",
	DataRunFailed:      "notification.data.run_failed",
	PriceTarget:        "notification.price.target",
	PriceVolatility:    "notification.price.volatility",
	InstrumentDrawdown: "notification.instrument.drawdown",
	InstrumentATH:      "notification.instrument.ath",
	PortfolioMovement:  "notification.portfolio.movement",
	PortfolioDrawdown:  "notification.portfolio.drawdown",
	PortfolioATH:       "notification.portfolio.ath",
	TaxBandStep:        "notification.tax.band_step",
	AllocationDrift:    "notification.allocation.drift",
	InstrumentPerf:     "notification.instrument.performance",
	HoldingMaturity:    "notification.holding.maturity",
	HoldingCouponDue:   "notification.holding.coupon_due",
	ReportStale:        "notification.report.stale",
	InstrumentRecovery: "notification.instrument.recovery",
	PortfolioRecovery:  "notification.portfolio.recovery",
}

// NotificationPrefix starts the type of every event that produces a notification.
const NotificationPrefix = notify.Prefix

// The outbox, shared with the other servers, see pkg/outbox.
type (
	Event                  = outbox.Event
	DraftEvent             = outbox.Draft
	EventPolicy            = outbox.Policy
	EventStore             = outbox.Store
	NotificationFailedData = outbox.FailedData
)

var (
	// ErrEventNotFound and ErrEventNotRemovable come from the outbox, shown to the caller as they are.
	ErrEventNotFound     = outbox.ErrEventNotFound
	ErrEventNotRemovable = outbox.ErrEventNotRemovable
)

// Foreign currencies.
const (
	CurrencyUSD  = "USD"
	CurrencyEUR  = "EUR"
	CurrencyNone = "NONE"
)

// FXRate is the rate of a foreign currency kept in an event: BRL per one unit of the currency, on a date.
type FXRate struct {
	Currency string          `json:"currency"`
	Rate     decimal.Decimal `json:"rate"`
	Date     decimal.Date    `json:"date"`
}

// FXProvider is the source of the rates of the foreign currencies.
type FXProvider interface {
	// Name is the provider name, for logs.
	Name() string
	// FetchRate returns the rate of currency, USD or EUR, on the latest day on or before date that has one.
	// Returns ErrInvalidInput for another currency.
	FetchRate(ctx context.Context, currency string, date decimal.Date) (FXRate, error)
}

// FXRangeProvider is an FXProvider that can give the rates of a range of days in one request.
type FXRangeProvider interface {
	FXProvider
	// FetchRates returns the rates of currency on each day from the first to the last, inclusive, that has one, oldest
	// first. Returns ErrInvalidInput for another currency.
	FetchRates(ctx context.Context, currency string, from, to decimal.Date) ([]FXRate, error)
}

// SnapshotIncompleteData is the payload of Events.SnapshotIncomplete.
type SnapshotIncompleteData struct {
	Date decimal.Date `json:"date"`
}

// DataRunFailedData is the payload of Events.DataRunFailed. It carries the run as the updates log has it.
type DataRunFailedData struct {
	DataType       string        `json:"data_type"`
	Status         string        `json:"status"`
	StartedAt      string        `json:"started_at"`
	RecordsUpdated int           `json:"records_updated"`
	DateFrom       *decimal.Date `json:"date_from,omitempty"`
	DateTo         *decimal.Date `json:"date_to,omitempty"`
	Provider       string        `json:"provider,omitempty"`
	ErrorMessage   string        `json:"error_message,omitempty"`
}

// ToCurrency converts BRL to a foreign currency: the BRL over the rate, BRL per unit. For display only.
// Returns ErrInvalidInput for a rate that is not above zero or an amount that is not a number.
func ToCurrency(brl, rate decimal.Decimal) (Amount, error) {
	amount, err := NewAmount(brl)
	if err != nil {
		return Amount{}, err
	}

	perUnit, err := NewAmount(rate)
	if err != nil {
		return Amount{}, err
	}

	if perUnit.Sign() <= 0 {
		return Amount{}, fmt.Errorf("%w: the rate %q must be above zero", ErrInvalidInput, rate)
	}

	one, _ := NewAmount("1")

	return amount.Ratio(one, perUnit), nil
}
