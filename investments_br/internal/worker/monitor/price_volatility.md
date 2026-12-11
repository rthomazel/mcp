# Constants

minVolatilityMoves = 20, the fewest moves a volatility is taken from. defaultLookback = "3mo". The window and interval default to one day.

# Types

## PriceVolatility

1. store MonitorStore
2. instruments InstrumentStore
3. events EventStore
4. fx FX

Watches an instrument's price move over a window against its usual moves. Specified in spc/monitors/price-volatility.spec.md.

# Functions

## NewPriceVolatility(store MonitorStore, instruments InstrumentStore, events EventStore, fx FX) \*PriceVolatility

Build the monitor.

## PriceVolatility.Name() string

The event type without its prefix: price.volatility.

## PriceVolatility.ValidateParams(params Params) error

Require `instruments`, a list of distinct entries each with an instrument id, a positive `variation_std_dev` and an optional direction; accept a window, an interval and a look-back, which defaults to three months or the window when longer and may not be shorter than the window. Any other key is refused.

## PriceVolatility.Run(ctx Context, params Params) error

For each entry:

1. Read the instrument; if it is not registered, log a warning and go on.
2. Read its move on the latest price date.
3. If there is no price, fewer than the minimum moves or no volatility, log at info level and go on.
4. Find the watched side the variation reaches; if none, go on.
5. If the move is less than monitors.MinVolatilityMovePercent away from zero, log at info level and go on.
6. If the instrument's last event is less than the interval before the price date, go on.
7. Record a price volatility event with the figures, the close and the rate of the price date, and as subject the instrument id, the date and the side, joined by at signs.

#### Errors

- Return the failures of every entry joined; one entry's failure does not stop the others.
