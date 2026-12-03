# Constants

variationKey = "variation_pct". The window and interval default to one day.

# Types

## PortfolioMovement

1. store MonitorStore
2. events EventStore
3. fx FX

Watches the value of the marked holdings moving over a window because of prices alone. Specified in spc/monitors/portfolio-movement.spec.md.

# Functions

## NewPortfolioMovement(store MonitorStore, events EventStore, fx FX) \*PortfolioMovement

Build the monitor.

## PortfolioMovement.Name() string

The event type without its prefix: portfolio.movement.

## PortfolioMovement.ValidateParams(params Params) error

Require a positive `variation_pct`; accept a direction, a window and an interval. Any other key is refused.

## PortfolioMovement.Run(ctx Context, params Params) error

1. Read the market movement over the window.
2. If there are not enough snapshots, log and return.
3. Find the watched side the movement reaches; if none, log and return.
4. If the last event is less than the interval before the latest date, log and return.
5. Record a portfolio movement event with the figures and the rate of the latest date, and as subject the date, an at sign and the side.

#### Errors

- **1, 4.** return the wrapped error.
- **5.** return the wrapped error for encoding or recording.
