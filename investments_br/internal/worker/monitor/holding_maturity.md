# Types

## HoldingMaturity

1. valuations ValuationStore
2. instruments InstrumentStore
3. events EventStore
4. fx FX
5. today Today

Watches held holdings approaching the maturity date of their terms. Specified in spc/monitors/holding-maturity.spec.md.

# Functions

## NewHoldingMaturity(valuations ValuationStore, instruments InstrumentStore, events EventStore, fx FX, today Today) \*HoldingMaturity

Build the monitor.

## HoldingMaturity.Name() string

The event type without its prefix: holding.maturity.

## HoldingMaturity.ValidateParams(params Params) error

Accept `days`, a non-empty list of distinct whole numbers from zero (default 30, 7 and 0), and `held_instruments` and `instruments` (default the held ones); refuse any other key.

## HoldingMaturity.Run(ctx Context, params Params) error

1. Value every holding today and list the instruments.
2. For each selected holding that is held and has a maturity date, and each step that is at least the days remaining, record a holding maturity event with the name, the dates, the days remaining (negative when past), the gross and net values and the rate of today, and as subject the instrument id, an at sign and the step.

#### Errors

- Return the failures joined; one holding's failure does not stop the others.

A step is announced once however long the condition holds; a holding past maturity and still held announces every step.
