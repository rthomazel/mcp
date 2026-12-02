# Constants

DataTypeRates = "rates", the data type of the updates log rows of the rates ingestion.

UpdateDataTypes = [DataTypeRates, DataTypePrices, DataTypeSnapshots], the data types the updates log of this server accepts.

RateIndexes = [CDI, SELIC, IPCA], the indexes whose history the server stores.

# Types

## Rate

1. IndexName string
2. Date Date
3. Value Decimal, the exact text the source gives

The value of an index on a date. CDI and SELIC are the percent per business day, on that day. IPCA is the percent of the month, dated its first day.

## RateFilter

1. IndexName string, empty for every index
2. From \*Date, inclusive
3. To \*Date, inclusive
4. Limit int, zero meaning the default, capped at the maximum of pkg/listing

## RateGaps

1. IndexName string
2. From Date
3. To Date
4. Missing []Date, the business days (CDI, SELIC) or first days of months (IPCA) with no rate
5. Unexpected []Date, the dates with a rate that are not business days

## RateProvider

The source of index rate history: Name() string, for the updates log, and FetchRates(ctx, index, from, to) ([]Rate, error), the rates from the first date to the last, inclusive, ascending; a range with no published rate returns none.

## RateStore

The persistence interface of the rates and the calendar, implemented by internal/storage/postgres: UpsertRates, ListRates, LatestRateDate, RateGaps and EnsureCalendar; their behavior is in the storage model.

# Functions

## IsDailyIndex(index string) bool

True for CDI and SELIC, which have a rate for every business day; false for IPCA, which has one for every month.

## Rate.Normalize() Rate

Upper-case the index name and trim the value.

## Rate.Validate() error

1. if the index is not one of RateIndexes, return ErrInvalidInput.
2. if the date is zero, return ErrInvalidInput.
3. if the value is not a decimal number, return ErrInvalidInput.
4. if the index is IPCA and the date is not the first of its month, return ErrInvalidInput.
5. Return nil.

Call Normalize first; Validate does not normalize.

## RateFilter.Normalize() (RateFilter, error)

Reject a negative limit, apply the limit default and cap, upper-case the index name.

#### Errors

- if the limit is negative, the index is set and unknown, or from is after to, return ErrInvalidInput.
