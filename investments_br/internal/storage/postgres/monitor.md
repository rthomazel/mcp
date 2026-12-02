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
