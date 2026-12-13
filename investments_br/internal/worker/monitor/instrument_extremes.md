# Types

## InstrumentDrawdown

1. store MonitorStore
2. instruments InstrumentStore
3. events EventStore
4. fx FX

Watches instrument prices falling to multiples of an increment below their all-time highs. Specified in spc/monitors/instrument-extremes.spec.md.

## InstrumentATH

The same fields. Watches instrument prices reaching new all-time highs.

# Functions

## NewInstrumentDrawdown(store, instruments, events, fx) \*InstrumentDrawdown and NewInstrumentATH(store, instruments, events, fx) \*InstrumentATH

Build the monitors.

## Name() string

The event types without their prefix: instrument.drawdown and instrument.ath.

## ValidateParams(params Params) error

The drawdown requires a positive `increment_pct` and `instruments`; the high requires `instruments` and accepts an `interval`; both read them with extremes.DrawdownSettings and extremes.HighSettings. `instruments` is `held` or a non-empty list of distinct instrument ids. Any other key is refused.

## InstrumentDrawdown.Run(ctx Context, params Params) error

For each selected instrument:

1. Read it; if it is not registered, log a warning and go on.
2. Read its drawdown state; with no level crossed, log at info level and go on.
3. For the deepest level, the last of the state, record an instrument drawdown event with the state, the level and the rate of the price date, and as subject the instrument id, the level and the crossing date, joined by at signs. The shallower levels are not announced.

#### Errors

- Return the failures of every instrument joined.

## InstrumentATH.Run(ctx Context, params Params) error

For each selected instrument:

1. Read it; if it is not registered, log a warning and go on.
2. Read its high state; with no price or no new high, go on.
3. If its last event is less than the interval before the price date, log and go on.
4. Record an instrument all-time high event with the figures and the date of the last event, and as subject the instrument id and the date.

#### Errors

- Return the failures of every instrument joined.

## idsOf(ctx Context, store MonitorStore, selection IDSelection) ([]int, error)

The listed ids, or for `held` the ids the store lists.

## selectionFrom(params Params) (IDSelection, error)

Read the required `instruments` setting.

## InstrumentRecovery

Fields store and events, as InstrumentDrawdown. NewInstrumentRecovery(store, events) builds it; Name is instrument.recovery; ValidateParams requires `increment_pct` and `instruments`. Run judges each selected instrument through store.GetInstrumentRecoveryState and records with extremes.RecordRecovery and the instrument id and an at sign as prefix, joining the failures as InstrumentDrawdown.Run does.
