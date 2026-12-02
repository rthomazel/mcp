# Types

## PriceTarget

1. Date Date, the latest price date of the instrument
2. Low Decimal, the day's low, or the price when none is stored
3. High Decimal, the day's high, or the price when none is stored
4. Close Decimal, the price
5. Reached bool, whether the target lies within the range, ends included

## MonitorStore

The read side the market monitors use, implemented by the Postgres store.

## PriceTargetData

The payload of the price target event: the instrument id and name, the target price, the date, low, high and close of the day, the target's note and the display currency rate when there is one. Amounts are BRL.

# Functions

## MonitorStore.GetPriceTarget(ctx Context, instrumentID int, price Decimal) (\*PriceTarget, error)

Return the instrument's range on its latest price date, or nil when it has no price.

#### Errors

- Return ErrInvalidInput for a price that is not positive.

## PriceVolatility

1. Date Date, the latest price date
2. StartDate Date, the last price date on or before the window start
3. MovePercent Decimal, the price change over the window
4. Close Decimal, the latest price
5. Moves int, how many moves of the look-back the volatility comes from
6. VolatilityPercent \*Decimal, the sample standard deviation of those moves; nil when there are fewer than two or it is zero
7. Variation \*Decimal, the move over the volatility, signed; nil without volatility
8. AtLeastUp, AtLeastDown bool, whether the variation reaches the threshold in each direction

## PriceVolatilityData

The payload of the price volatility event: the instrument id and name, the date, direction, window and look-back, the start date, move, variation, threshold, volatility, moves, the close and the display currency rate when there is one.

## MonitorStore.GetPriceVolatility(ctx Context, instrumentID int, window Duration, lookback Duration, threshold Decimal) (\*PriceVolatility, error)

Return the instrument's move over the window on its latest price date against the volatility of its moves of the same length over the look-back, or nil when it has no price on or before the window start.

#### Errors

- Return ErrInvalidInput for a threshold that is not positive.
