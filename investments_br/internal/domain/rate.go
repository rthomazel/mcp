package domain

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/listing"
)

// DataTypeRates is the data type of the updates log rows of the rates ingestion.
const DataTypeRates = "rates"

// UpdateDataTypes are the data types the updates log of this server accepts.
var UpdateDataTypes = []string{DataTypeRates, DataTypePrices, DataTypeSnapshots}

// RateIndexes are the indexes whose history the server stores.
var RateIndexes = []string{IndexCDI, IndexSelic, IndexIPCA}

// Rate is the value of an index on a date. CDI and SELIC are the percent per business day on that
// day. IPCA is the percent of the month, dated its first day.
type Rate struct {
	IndexName string
	Date      decimal.Date
	Value     decimal.Decimal
}

// RateFilter selects rates to list.
type RateFilter struct {
	IndexName string // empty for every index
	From      *decimal.Date
	To        *decimal.Date
	Limit     int // zero means the default, capped at the maximum
}

// RateGaps are the dates in a range where a stored series differs from the calendar.
type RateGaps struct {
	IndexName string
	From, To  decimal.Date
	// Missing are the business days (CDI, SELIC) or the first days of the months (IPCA) with no rate.
	Missing []decimal.Date
	// Unexpected are the dates with a rate that are not business days, which points at the calendar.
	Unexpected []decimal.Date
}

// RateProvider is the source of index rate history.
type RateProvider interface {
	// Name identifies the provider in the updates log.
	Name() string
	// FetchRates returns the rates of index from the first date to the last, inclusive, ascending.
	// A range with no published rate returns none.
	FetchRates(ctx context.Context, index string, from, to decimal.Date) ([]Rate, error)
}

// RateStore holds the index rate history and the business calendar it is read against.
type RateStore interface {
	// UpsertRates validates and stores rates, replacing the ones for the same index and date. It
	// returns how many rows were inserted or changed. Returns ErrInvalidInput.
	UpsertRates(ctx context.Context, rates []Rate) (int, error)
	// ListRates returns rates matching filter, newest first. Returns ErrInvalidInput.
	ListRates(ctx context.Context, filter RateFilter) ([]Rate, error)
	// LatestRateDate returns the date of the newest stored rate of index, nil when there is none.
	LatestRateDate(ctx context.Context, index string) (*decimal.Date, error)
	// RateGaps compares the stored rates of index in the range with the calendar. Returns ErrInvalidInput.
	RateGaps(ctx context.Context, index string, from, to decimal.Date) (RateGaps, error)
	// EnsureCalendar stores the business days of every year from the first date's year to the last
	// date's year that is not stored yet.
	EnsureCalendar(ctx context.Context, from, to decimal.Date) error
}

// IsDailyIndex reports whether the index has a rate for every business day, as opposed to every month.
func IsDailyIndex(index string) bool { return index == IndexCDI || index == IndexSelic }

// Normalize upper-cases the index name and trims the value.
func (r Rate) Normalize() Rate {
	r.IndexName = upper(r.IndexName)
	r.Value = decimal.Decimal(strings.TrimSpace(string(r.Value)))

	return r
}

// Validate checks a normalized rate: a known index, a date, a decimal value, and for IPCA a first day of the month.
func (r Rate) Validate() error {
	if !slices.Contains(RateIndexes, r.IndexName) {
		return fmt.Errorf("%w: unknown rate index %q", ErrInvalidInput, r.IndexName)
	}

	if r.Date.IsZero() {
		return fmt.Errorf("%w: rate date is required", ErrInvalidInput)
	}

	if _, err := decimal.Parse(string(r.Value)); err != nil {
		return fmt.Errorf("rate value: %w", err)
	}

	if r.IndexName == IndexIPCA && r.Date.Day() != 1 {
		return fmt.Errorf("%w: an IPCA rate is dated the first day of its month, got %s", ErrInvalidInput, r.Date.Format(time.DateOnly))
	}

	return nil
}

// Normalize applies the list limit and upper-cases the index name.
func (f RateFilter) Normalize() (RateFilter, error) {
	if err := listing.ValidateLimit(f.Limit); err != nil {
		return f, err
	}

	f.Limit = listing.ResolveLimit(f.Limit)
	f.IndexName = upper(f.IndexName)

	if f.IndexName != "" && !slices.Contains(RateIndexes, f.IndexName) {
		return f, fmt.Errorf("%w: unknown rate index %q", ErrInvalidInput, f.IndexName)
	}

	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return f, fmt.Errorf("%w: from is after to", ErrInvalidInput)
	}

	return f, nil
}
