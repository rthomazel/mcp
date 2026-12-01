# Functions

## Store.UpsertRates(ctx, rates []Rate) (int, error)

1. Normalize and validate every rate; stop at the first invalid one, storing nothing.
2. In one transaction, insert each rate; for an index and date already stored, replace the value only when it differs.
3. Return how many rows were inserted or changed.

#### Errors

- **1.** return the validation error.
- **2.** wrap a database error.

## Store.ListRates(ctx, filter RateFilter) ([]Rate, error)

Normalize the filter, then read the rates of the index (any when empty) between the dates, newest date first, then by index name, up to the limit. An empty result is an empty list, not nil.

#### Errors

- ErrInvalidInput, for an unknown index, a negative limit or a range that is reversed.

## Store.LatestRateDate(ctx, index string) (\*Date, error)

Return the date of the newest stored rate of the index, nil when there is none.

## Store.RateGaps(ctx, index string, from, to Date) (RateGaps, error)

1. Check the index is known and the range is not reversed.
2. For IPCA, list the months of the range, by their first day, with no rate.
3. For CDI and SELIC, ensure the calendar covers the range, list the business days in the range with no rate as missing, and the rates in the range dated on a day that is not a business day as unexpected.

The range is inclusive. The caller chooses its end: the rate of the last business day is published the next morning, and IPCA of a month in the weeks after it, so a range ending today lists them as missing.

#### Errors

- ErrInvalidInput, for an unknown or empty index and a reversed range.
