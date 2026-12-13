# Types

## PortfolioDrawdown

1. store MonitorStore
2. events EventStore
3. fx FX

Watches the gross value of the assets falling to multiples of an increment below its all-time high. Specified in spc/monitors/portfolio-extremes.spec.md.

## PortfolioATH

The same fields. Watches the gross value of the assets reaching new all-time highs.

# Functions

## NewPortfolioDrawdown(store, events, fx) \*PortfolioDrawdown and NewPortfolioATH(store, events, fx) \*PortfolioATH

Build the monitors.

## Name() string

The event types without their prefix: portfolio.drawdown and portfolio.ath.

## ValidateParams(params Params) error

The drawdown requires a positive `increment_pct`; the high accepts an `interval`, 15 days by default. Any other key is refused, so neither takes `instruments`.

## PortfolioDrawdown.Run(ctx Context, params Params) error

1. Read the drawdown state of the portfolio; with no level crossed, log at info level and go on.
2. For the deepest level, the last of the state, record a portfolio drawdown event with the state, the level and the rate of the day, and as subject the level and the crossing date, joined by an at sign. The shallower levels are not announced.

#### Errors

- **1.** return the wrapped store error.
- **2.** return the wrapped error of encoding or recording.

## PortfolioATH.Run(ctx Context, params Params) error

1. Read the high state of the portfolio; with no complete day or no new high, log at info level and go on.
2. If the last event is less than the interval before the day, log and go on.
3. Record a portfolio all-time high event with the figures, including the increase over the previous high in BRL, and the date of the last event, and as subject the date.

#### Errors

- **1.** return the wrapped store error.
- **2, 3.** return the wrapped error of reading, encoding or recording.

## PortfolioRecovery

Fields store and events, as PortfolioDrawdown. NewPortfolioRecovery(store, events) builds it; Name is portfolio.recovery and ValidateParams requires a positive `increment_pct`. Run reads store.GetPortfolioRecoveryState and records with extremes.RecordRecovery, an empty prefix, the state as payload; nothing recovered is logged at info level. Errors as PortfolioDrawdown.Run.
