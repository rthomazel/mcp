# Constants

benchmarkKey = "benchmark", spreadKey = "spread_pct". The window defaults to 30 days and the interval to 7 days.

# Types

## InstrumentPerformance

1. store MonitorStore
2. instruments InstrumentStore
3. events EventStore
4. fx FX

Watches instruments under- and outperforming a benchmark over a window. Specified in spc/monitors/instrument-performance.spec.md.

# Functions

## NewInstrumentPerformance(store, instruments, events, fx) \*InstrumentPerformance

Build the monitor.

## InstrumentPerformance.Name() string

The event type without its prefix: instrument.performance.

## InstrumentPerformance.ValidateParams(params Params) error

Require `instruments`, a list of distinct entries each with an instrument id, a `benchmark` that is CDI, SELIC, IPCA or another instrument's id, never the instrument itself, a positive `spread_pct` and an optional direction; accept a window and an interval. Any other key is refused.

## InstrumentPerformance.Run(ctx Context, params Params) error

For each entry:

1. Read the instrument; if it is not registered, log a warning and go on.
2. Read its performance; with no price, missing rates or a benchmark that is not registered, log and go on.
3. Find the watched side the spread reaches; if none, go on.
4. If the instrument's last event is less than the interval before the price date, log and go on.
5. Record an instrument performance event with the returns, the spread, the benchmark's name and the rate of the price date, and as subject the instrument id, the date and the side.

#### Errors

- Return the failures of every entry joined; one entry's failure does not stop the others.
