# Functions

## Store.GetPriceTarget(ctx Context, instrumentID int, price Decimal) (\*PriceTarget, error)

1. Refuse a price that is not positive.
2. Read the instrument's newest price with its low and high, which default to the price when none is stored.
3. Compare the target with the range in the database, ends included.
4. If the instrument has no price, return nil.

#### Errors

- **1.** return ErrInvalidInput.
- **2, 3.** return the wrapped database error.

The latest date is the instrument's own, so a price is judged however long ago it was stored; the monitor's interval rules limit repeats, not this query. The prices are unadjusted.

## Store.GetPriceVolatility(ctx Context, instrumentID int, window Duration, lookback Duration, threshold Decimal) (\*PriceVolatility, error)

1. Refuse a threshold that is not positive.
2. Take the instrument's prices; the move of a date is the change from the last price date on or before that date counted back by the window.
3. Judge the move of the latest price date; the volatility is the sample standard deviation of the moves of the dates after the look-back start and before the latest date, and the variation is the move over it.
4. Compare the move with the threshold times the volatility in the database, so no division rounds it, and never when the volatility is zero.
5. If there is no price on or before the window start, return nil.

#### Errors

- **1.** return ErrInvalidInput.
- **2-4.** return the wrapped database error.

The prices are unadjusted, so a split looks like a move.
