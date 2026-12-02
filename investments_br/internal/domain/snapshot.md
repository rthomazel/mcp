# Constants

DataTypeSnapshots = "snapshots", the data type of the updates log rows of the snapshot job.

# Types

## Snapshot

1. BusinessDay Date
2. InstrumentID int
3. Method string, the valuation method the holding had that day
4. Units Decimal, empty for holdings not valued by units
5. GrossValue Decimal, empty when there was no source value
6. EstimatedTax Decimal, empty when the net was withheld
7. NetValue Decimal, empty when the net was withheld
8. NetWithheld string, why, empty when the net was worked out
9. MarketValue Decimal, empty for none
10. ValueDate Date
11. CarriedForward bool
12. Incomplete []string, why the value could not be trusted as it stood

The valuation of a holding on a business day, as it was calculated then.

## SnapshotFilter

1. InstrumentID int, zero for every instrument
2. From \*Date, inclusive
3. To \*Date, inclusive
4. Limit int, zero meaning the default, capped at the maximum of pkg/listing

## SnapshotStore

The persistence interface of the snapshots, implemented by internal/storage/postgres: SaveSnapshots, ListSnapshots, LatestSnapshotDate and FirstLotDate; their behavior is in the storage model.

# Functions

## SnapshotOf(valuation Valuation) Snapshot

Copy the valuation into a snapshot; a value date the valuation does not have is the valuation's date, which is the business day.

## Snapshot.Validate() error

1. The instrument id is 1 or more.
2. The business day is set and is a business day of the calendar.
3. The value date is not after the business day.

#### Errors

- ErrInvalidInput, wrapping the reason.

## SnapshotFilter.Normalize() (SnapshotFilter, error)

Apply the list limit (default and cap of pkg/listing).

#### Errors

- ErrInvalidInput, for a negative limit or instrument id and a range that is reversed.
