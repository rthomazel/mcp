package domain

import (
	"context"
	"fmt"
	"strings"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/listing"
)

// DataTypePrices is the data type of the updates log rows of the price ingestion.
const DataTypePrices = "prices"

// Price is the price of a marked instrument on a date: the unadjusted close of a listed instrument,
// the quota of a fund. High, Low and Volume are the day's, when the source gives them.
type Price struct {
	InstrumentID int
	Date         decimal.Date
	Price        decimal.Decimal
	High         decimal.Decimal // empty when unknown
	Low          decimal.Decimal // empty when unknown
	Volume       *int64          // nil when unknown
	// CarriedForward marks a fund quota equal to the day before's.
	CarriedForward bool
}

// PricePoint is a price as a source gives it, before it is tied to an instrument.
type PricePoint struct {
	Date   decimal.Date
	Price  decimal.Decimal
	High   decimal.Decimal
	Low    decimal.Decimal
	Volume *int64
}

// FundKey is the key a fund is looked up by in the CVM files: a class can have subclasses with quotas of their own.
type FundKey struct {
	CNPJ     string // the digits only
	Subclass string // empty when the class has none
}

// FundQuota is the quota of a fund on a date.
type FundQuota struct {
	Fund  FundKey
	Date  decimal.Date
	Quota decimal.Decimal
}

// PricedInstrument is a marked instrument that has been held and has a key to look its price up by.
type PricedInstrument struct {
	ID        int
	Name      string
	Ticker    string // listed instruments
	CNPJ      string // funds, with the subclass
	Subclass  string
	FirstHeld decimal.Date // the date of its first lot
}

// PriceFilter selects prices to list.
type PriceFilter struct {
	InstrumentID int // zero for every instrument
	From         *decimal.Date
	To           *decimal.Date
	Limit        int // zero means the default, capped at the maximum
}

// QuoteProvider is the source of the daily prices of listed instruments.
type QuoteProvider interface {
	// Name identifies the provider in the updates log.
	Name() string
	// FetchPrices returns the prices of the ticker from the first date to the last, inclusive, ascending.
	// A date with no price is left out.
	FetchPrices(ctx context.Context, ticker string, from, to decimal.Date) ([]PricePoint, error)
}

// QuotaProvider is the source of the daily quotas of funds.
type QuotaProvider interface {
	// Name identifies the provider in the updates log.
	Name() string
	// FetchQuotas returns the quotas of the funds from the first date to the last, inclusive, ascending
	// by date. A fund or date with no quota is left out.
	FetchQuotas(ctx context.Context, funds []FundKey, from, to decimal.Date) ([]FundQuota, error)
}

// PriceStore holds the price history.
type PriceStore interface {
	// UpsertPrices validates and stores prices, replacing the ones for the same instrument and date.
	// It returns how many rows were inserted or changed. Returns ErrInvalidInput or ErrInstrumentNotFound.
	UpsertPrices(ctx context.Context, prices []Price) (int, error)
	// ListPrices returns prices matching filter, newest first. Returns ErrInvalidInput.
	ListPrices(ctx context.Context, filter PriceFilter) ([]Price, error)
	// LatestPrice returns the newest stored price of the instrument, nil when there is none.
	LatestPrice(ctx context.Context, instrumentID int) (*Price, error)
	// PricedInstruments returns the instruments the price job loads, ordered by id.
	PricedInstruments(ctx context.Context) ([]PricedInstrument, error)
}

// Normalize trims the amounts.
func (p Price) Normalize() Price {
	p.Price = decimal.Decimal(strings.TrimSpace(string(p.Price)))
	p.High = decimal.Decimal(strings.TrimSpace(string(p.High)))
	p.Low = decimal.Decimal(strings.TrimSpace(string(p.Low)))

	return p
}

// Validate checks a normalized price on its own: the instrument, the date, a price over zero, a high
// at or over the price, a low at or under it and a volume of zero or more.
func (p Price) Validate() error {
	if p.InstrumentID < 1 {
		return fmt.Errorf("%w: instrument id is required", ErrInvalidInput)
	}

	if p.Date.IsZero() {
		return fmt.Errorf("%w: price date is required", ErrInvalidInput)
	}

	if err := positive("price", p.Price, true); err != nil {
		return err
	}

	if p.High != "" {
		if _, err := decimal.Parse(string(p.High)); err != nil {
			return fmt.Errorf("high: %w", err)
		}

		if p.High.Compare(p.Price) < 0 {
			return fmt.Errorf("%w: high is under the price", ErrInvalidInput)
		}
	}

	if p.Low != "" {
		if _, err := decimal.Parse(string(p.Low)); err != nil {
			return fmt.Errorf("low: %w", err)
		}

		if p.Low.Compare(p.Price) > 0 {
			return fmt.Errorf("%w: low is over the price", ErrInvalidInput)
		}
	}

	if p.Volume != nil && *p.Volume < 0 {
		return fmt.Errorf("%w: volume is negative", ErrInvalidInput)
	}

	return nil
}

// Normalize applies the list limit.
func (f PriceFilter) Normalize() (PriceFilter, error) {
	if err := listing.ValidateLimit(f.Limit); err != nil {
		return f, err
	}

	f.Limit = listing.ResolveLimit(f.Limit)

	if f.InstrumentID < 0 {
		return f, fmt.Errorf("%w: instrument id must be positive", ErrInvalidInput)
	}

	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return f, fmt.Errorf("%w: from is after to", ErrInvalidInput)
	}

	return f, nil
}
