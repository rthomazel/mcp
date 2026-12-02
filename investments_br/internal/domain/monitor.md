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

The payload of the price target event: the instrument id and name, the target price, the date, low, high and close of the day, the target's note and the display currency rate when there is one. Amounts are reais.

# Functions

## MonitorStore.GetPriceTarget(ctx Context, instrumentID int, price Decimal) (\*PriceTarget, error)

Return the instrument's range on its latest price date, or nil when it has no price.

#### Errors

- Return ErrInvalidInput for a price that is not positive.
