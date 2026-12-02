# Constants

reasonSeparator = newline, which joins the reasons of an incomplete snapshot in its column.

# Functions

## Store.SaveSnapshots(ctx, businessDay Date, valuations []Valuation) (int, error)

1. Check every valuation is of the business day and turn it into a snapshot; validate each (a business day, a holding, a value date not after it); stop at the first invalid one, storing nothing.
2. In one transaction, insert each snapshot; for a holding and business day already stored, replace the row only when a column differs.
3. Return how many rows were inserted or changed.

#### Errors

- **1.** ErrInvalidInput.
- **2.** wrap a database error.

## Store.ListSnapshots(ctx, filter SnapshotFilter) ([]Snapshot, error)

Normalize the filter, then read the snapshots of the holding (any when zero) between the dates, newest date first, then by instrument id, up to the limit, splitting the reasons of the incomplete column. An empty result is an empty list, not nil.

#### Errors

- ErrInvalidInput, for a negative limit or instrument id and a range that is reversed.

## Store.LatestSnapshotDate(ctx) (\*Date, error)

The date of the newest snapshot, nil when there is none.

## Store.FirstLotDate(ctx) (\*Date, error)

The earliest effective date among the opening events of all lots, nil when there is no lot.

## Store.oneDate(ctx, query, action) (\*Date, error)

Run a query that gives one date or null; null is nil.
