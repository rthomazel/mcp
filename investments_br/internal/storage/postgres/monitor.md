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

1. Take every stored price of the instrument as the series daily_value, so the high is the all-time one.
2. Read the state with extremes.ReadDrawdown over it, which refuses an increment that is not positive and works out in the database the levels as pkg/extremes describes.

#### Errors

- **2.** return ErrInvalidInput for an increment that is not positive, else the wrapped database error.

A rebound to a shallower day ends a stay, so a new fall below the level is a new crossing with its own date.

## Store.GetInstrumentHighState(ctx Context, instrumentID int) (\*HighState, error)

Read the latest price against the highest earlier one with extremes.ReadHigh over the same series; nil when there is no price.

#### Errors

- Return the wrapped database error.

## Store.GetPortfolioDrawdownState(ctx Context, increment Decimal) (DrawdownState, error)

As the instrument's, over the series of the portfolio: for each snapshot day the sum of the gross value of every holding but the liabilities. A day on which an asset has no gross value is absent, since its total would be short, so the latest complete day is judged. A snapshot flagged incomplete for another reason, such as a stale price, still counts.

#### Errors

- Return ErrInvalidInput for an increment that is not positive, else the wrapped database error.

The series moves with deposits, redemptions and the accrual of fixed income as well as the market; nothing here removes them.

## Store.GetPortfolioHighState(ctx Context) (\*HighState, error)

As the instrument's, over the same series; nil when there is no complete day.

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

## Store.GetPerformance(ctx Context, instrumentID int, benchmark Benchmark, window Duration, threshold Decimal) (\*Performance, error)

1. Refuse a threshold that is not positive.
2. Take the instrument's latest price and its last price on or before the window start, counted back from the latest date; with either missing, return nil.
3. Work out its return with PercentChange.
4. Work out the benchmark's return over the same dates: for an instrument, its last prices on or before the start date and the latest date, nil when it has none; for an index, the growth of the curve over the business days of the window, with the calendar ensured, as the valuation works it out.
5. Compare the spread with the threshold with NewPerformance.

#### Errors

- **1.** return ErrInvalidInput.
- **4.** return ErrInstrumentNotFound for a benchmark instrument that is not registered, and ErrMissingRates, with how many figures, when the index lacks any the window needs.
- **2-5.** return the wrapped error for any other failure.

## Store.benchmarkReturn(ctx Context, benchmark Benchmark, start Date, end Date) (Decimal, bool, error)

The benchmark's percent change from the start date to the end date, and whether it could be worked out.

## Store.priceAt(ctx Context, instrumentID int, date Date) (Date, Decimal, bool, error)

The instrument's last price on or before the date, with its date.

## Store.loadCurve(ctx Context, index string, percent Decimal, from Date, to Date) (Curve, error)

Read the business days from the first date to the last and the rates of the index they need; shared by the valuation of accrual holdings.

## Store.GetInstrumentRecoveryState(ctx Context, instrumentID int, increment Decimal) (RecoveryState, error) and Store.GetPortfolioRecoveryState(ctx Context, increment Decimal) (RecoveryState, error)

Read the recovery view with extremes.ReadRecovery over the same series as the drawdown state of the instrument and of the portfolio, so the levels agree. ErrInvalidInput for an increment that is not positive, else the wrapped database error. Zero state without a price or a complete snapshot day.
