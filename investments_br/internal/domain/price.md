# Constants

DataTypePrices = "prices", the data type of the updates log rows of the price ingestion.

# Types

## Price

1. InstrumentID int
2. Date Date
3. Price Decimal, the unadjusted close of a listed instrument or the quota of a fund
4. High Decimal, empty when unknown
5. Low Decimal, empty when unknown
6. Volume \*int64, nil when unknown
7. CarriedForward bool, a fund quota equal to the day before's

The price of a marked instrument on a date.

## PricePoint

1. Date Date
2. Price Decimal
3. High Decimal
4. Low Decimal
5. Volume \*int64

A price as a source gives it, before it is tied to an instrument.

## FundKey

1. CNPJ string, the digits only
2. Subclass string, empty when the class has none

The key a fund is looked up by in the CVM files.

## FundQuota

1. Fund FundKey
2. Date Date
3. Quota Decimal

## PricedInstrument

1. ID int
2. Name string
3. Ticker string, for listed instruments
4. CNPJ string, for funds
5. Subclass string
6. FirstHeld Date, the date of its first lot

A marked instrument that has been held and has a key to look its price up by.

## PriceFilter

1. InstrumentID int, zero for every instrument
2. From \*Date, inclusive
3. To \*Date, inclusive
4. Limit int, zero meaning the default, capped at the maximum of pkg/listing

## QuoteProvider

The source of the daily prices of listed instruments: Name() string, for the updates log, and FetchPrices(ctx, ticker, from, to) ([]PricePoint, error), the prices from the first date to the last, inclusive, ascending; a date with no price is left out.

## QuotaProvider

The source of the daily quotas of funds: Name() string, and FetchQuotas(ctx, funds []FundKey, from, to) ([]FundQuota, error), the quotas of the funds from the first date to the last, inclusive, ascending by date; a fund or date with no quota is left out.

## PriceStore

The persistence interface of the prices, implemented by internal/storage/postgres: UpsertPrices, ListPrices, LatestPrice and PricedInstruments; their behavior is in the storage model.

# Functions

## Price.Normalize() Price

Trim the price, high and low.

## Price.Validate() error

Check a normalized price on its own:

1. The instrument id is 1 or more and the date is set.
2. The price is a decimal over zero.
3. A high, when set, is a decimal at or over the price; a low, when set, is a decimal at or under it.
4. A volume, when set, is zero or more.

#### Errors

- ErrInvalidInput, wrapping the reason.

## PriceFilter.Normalize() (PriceFilter, error)

Apply the list limit (default and cap of pkg/listing).

#### Errors

- ErrInvalidInput, for a negative limit or instrument id and a range that is reversed.
