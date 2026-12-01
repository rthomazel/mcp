# Functions

## Store.UpsertPrices(ctx, prices []Price) (int, error)

1. Normalize and validate every price; stop at the first invalid one, storing nothing.
2. In one transaction, check each distinct instrument exists and is MARKED, then insert each price; for an instrument and date already stored, replace the row only when a column differs.
3. Return how many rows were inserted or changed.

#### Errors

- **1.** return the validation error.
- **2.** ErrInstrumentNotFound for an unknown instrument; ErrInvalidInput for one that is not MARKED; wrap a database error.

## Store.ListPrices(ctx, filter PriceFilter) ([]Price, error)

Normalize the filter, then read the prices of the instrument (any when zero) between the dates, newest date first, then by instrument id, up to the limit. An empty result is an empty list, not nil.

#### Errors

- ErrInvalidInput, for a negative limit or instrument id and a range that is reversed.

## Store.LatestPrice(ctx, instrumentID int) (\*Price, error)

Return the newest stored price of the instrument, nil when there is none.

## Store.PricedInstruments(ctx) ([]PricedInstrument, error)

List the MARKED instruments that have a ticker or a CNPJ and at least one lot, with the effective date of the earliest opening event among their lots, by id. An instrument never held, or with no key, is not listed.
