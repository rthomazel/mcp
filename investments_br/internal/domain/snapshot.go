package domain

import (
	"context"
	"fmt"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/listing"
)

// DataTypeSnapshots is the data type of the updates log rows of the snapshot job.
const DataTypeSnapshots = "snapshots"

// Snapshot is the valuation of a holding on a business day, as it was calculated then.
type Snapshot struct {
	BusinessDay  decimal.Date
	InstrumentID int
	// Method is the valuation method the holding had that day.
	Method         string
	Units          decimal.Decimal // empty for holdings not valued by units
	GrossValue     decimal.Decimal // empty when there was no source value
	EstimatedTax   decimal.Decimal // empty when the net was withheld
	NetValue       decimal.Decimal // empty when the net was withheld
	NetWithheld    string          // why, empty when the net was worked out
	MarketValue    decimal.Decimal // empty for none
	ValueDate      decimal.Date
	CarriedForward bool
	// Incomplete lists why the value could not be trusted as it stood, empty when it could.
	Incomplete []string
}

// SnapshotFilter selects snapshots to list.
type SnapshotFilter struct {
	InstrumentID int // zero for every instrument
	From         *decimal.Date
	To           *decimal.Date
	Limit        int // zero means the default, capped at the maximum
}

// SnapshotStore holds the daily snapshots.
type SnapshotStore interface {
	// SaveSnapshots stores the valuations of a business day as snapshots, replacing the rows of the same
	// holding and business day that differ, and returns how many rows were inserted or changed. Returns ErrInvalidInput.
	SaveSnapshots(ctx context.Context, businessDay decimal.Date, valuations []Valuation) (int, error)
	// ListSnapshots returns snapshots matching filter, newest first. Returns ErrInvalidInput.
	ListSnapshots(ctx context.Context, filter SnapshotFilter) ([]Snapshot, error)
	// LatestSnapshotDate returns the date of the newest snapshot, nil when there is none.
	LatestSnapshotDate(ctx context.Context) (*decimal.Date, error)
	// FirstLotDate returns the effective date of the first lot of any holding, nil when there is none.
	FirstLotDate(ctx context.Context) (*decimal.Date, error)
}

// SnapshotOf is the snapshot of a valuation. A value date the valuation does not have is the business day itself.
func SnapshotOf(valuation Valuation) Snapshot {
	snapshot := Snapshot{
		BusinessDay: valuation.Date, InstrumentID: valuation.InstrumentID, Method: valuation.Method, Units: valuation.Units,
		GrossValue: valuation.GrossValue, EstimatedTax: valuation.EstimatedTax, NetValue: valuation.NetValue,
		NetWithheld: valuation.NetWithheld, MarketValue: valuation.MarketValue, ValueDate: valuation.ValueDate,
		CarriedForward: valuation.CarriedForward, Incomplete: valuation.Incomplete,
	}

	if snapshot.ValueDate.IsZero() {
		snapshot.ValueDate = valuation.Date
	}

	return snapshot
}

// Validate checks the snapshot on its own: the holding, a business day, and a value date not after it.
func (s Snapshot) Validate() error {
	switch {
	case s.InstrumentID < 1:
		return fmt.Errorf("%w: instrument id is required", ErrInvalidInput)
	case s.BusinessDay.IsZero() || !IsBusinessDay(s.BusinessDay):
		return fmt.Errorf("%w: a snapshot is of a business day, got %s", ErrInvalidInput, s.BusinessDay.Format("2006-01-02"))
	case s.ValueDate.After(s.BusinessDay):
		return fmt.Errorf("%w: the value date is after the business day", ErrInvalidInput)
	}

	return nil
}

// Normalize applies the list limit.
func (f SnapshotFilter) Normalize() (SnapshotFilter, error) {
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
