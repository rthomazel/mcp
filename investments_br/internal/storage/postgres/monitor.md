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

## Store.GetInstrumentDrawdownState(ctx Context, instrumentID int, increment Decimal) (DrawdownState, error)

1. Refuse an increment that is not positive.
2. Take every stored price of the instrument as the series, so the high is the all-time one.
3. Work out in the database the drawdown of the latest price from the running peak, how many levels of the increment it is at or below, capped at 100, and for each level the first date after the latest day that was shallower than it. Levels are compared by cross multiplication so no division rounds them.

#### Errors

- **1.** return ErrInvalidInput.
- **2, 3.** return the wrapped database error.

A rebound to a shallower day ends a stay, so a new fall below the level is a new crossing with its own date.

## Store.GetInstrumentHighState(ctx Context, instrumentID int) (\*HighState, error)

Compare the latest price with the highest earlier one, the earliest date winning a tie, and give the increase in percent; nil when there is no price.

#### Errors

- Return the wrapped database error.

## Store.ListHeldInstrumentIDs(ctx Context) ([]int, error)

List the marked instruments that have a price and a snapshot row on the latest snapshot date, by id.

#### Errors

- Return the wrapped database error.

## Store.GetMarketMovement(ctx Context, window Duration, threshold Decimal) (\*MarketMovement, error)

1. Refuse a threshold that is not positive.
2. Take the latest snapshot date; with none, return nil.
3. Count the window back from it to the start, and read in the database the marked value on the last snapshot date on or before the start and on the latest, and the market movement of each step after the start, which leaves out units bought or sold on the later day and holdings opened or closed on it.
4. Compare the movement with the threshold by cross multiplication, never when the start value is zero.
5. Read the movement of each instrument and keep the three largest gains and the three largest losses.

#### Errors

- **1.** return ErrInvalidInput.
- **2-5.** return the wrapped database error.

A holding with no units or no gross value on a day has no movement that day; a carried-forward price moves nothing.
