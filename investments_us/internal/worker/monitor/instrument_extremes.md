# Constants

heldInstrumentsKey = "held_instruments", the setting that adds the held instruments to a selection.

# Types

## Selection

1. Held bool, when the held instruments are added to the listed tickers
2. Tickers []string, upper case, in the order written; none when only the holdings are watched

## InstrumentDrawdown

1. store domain.MonitorStore, for the drawdown state of an instrument and the held tickers
2. events domain.EventStore, where the events are recorded

The monitor for instrument adjusted closes falling to a multiple of the increment below their all-time highs. The instrument counterpart of PortfolioDrawdown, with the same levels, crossings and increment.

## InstrumentATH

1. store domain.MonitorStore, for the high state of an instrument and the held tickers
2. events domain.EventStore, where the events are recorded and the last announced high is read

The monitor for instrument adjusted closes reaching new all-time highs. The instrument counterpart of PortfolioATH: an instrument's first price is not a new high, and instruments are spaced by the interval independently.

## InstrumentRecovery

1. store domain.MonitorStore, for the recovery state of an instrument and the held tickers
2. events domain.EventStore, where the events are recorded

The instrument counterpart of PortfolioRecovery over adjusted closes. Specified in spc/monitors/instrument-recovery.spec.md.

# Functions

## NewInstrumentDrawdown(store, events) \*InstrumentDrawdown and NewInstrumentATH(store, events) \*InstrumentATH

Build the monitors.

## Name() string

The event types without their prefix: instrument.drawdown and instrument.ath.

## ValidateParams(params Params) error

The drawdown requires a positive `increment_pct`, with extremes.DrawdownSettings, and `instruments`; the high requires `instruments` and accepts an `interval`, with extremes.HighSettings. `held_instruments` is true or false, false by default, and `instruments` is a non-empty list of distinct tickers, required unless `held_instruments` is true, both read with selectionFrom; the former word `held` is refused. Any other key is refused.

## Run(ctx Context, params Params) error

1. Read the settings as ValidateParams does.
2. Resolve the selection to tickers with tickersOf.
3. For each ticker judge it, collecting failures.
4. Return the failures joined, nil when there are none.

#### Errors

- **1, 2.** return the wrapped error.
- **3.** a failing instrument does not stop the others: its error names the ticker.

### InstrumentDrawdown judge

1. Read the state through store.GetInstrumentDrawdownState.
2. if the ticker is not registered, log a warning and return nil.
3. For the deepest level, the last of the state, record an instrument drawdown event with extremes.RecordDeepest, with the ticker and an at sign as subject prefix and an InstrumentDrawdownData built from the state and that level as its payload. The shallower levels are not announced: they would only repeat the same drawdown, which is what a new instrument would otherwise flood the channel with.
4. if the state has no levels, which includes an instrument with no price on the latest price date, log at info level.

Recording is idempotent per subject, so repeating the run, or a later run in the same stay, records nothing; the level of a stay that was cleared and entered again has a new crossing date and so a new subject. The monitor holds no state beyond the outbox.

### InstrumentATH judge

1. Read the state through store.GetInstrumentHighState.
2. if the ticker is not registered, log a warning and return nil.
3. Record an instrument ATH event with extremes.RecordHigh, with the ticker and an at sign as subject prefix, so the interval is measured from the last event of that ticker, and an InstrumentATHData built from the state and the last date as its payload.
4. With a new high within the interval, log at info level.

## tickersOf(ctx Context, store domain.MonitorStore, selection Selection) ([]string, error)

1. Start from the listed tickers.
2. if the selection is not Held, return them.
3. List the held tickers through store.ListHeldTickers.
4. Append each held ticker that is not already listed, so an instrument both listed and held is watched once, and return the tickers.

#### Errors

- **3.** if listing fails, return the wrapped error.

The held tickers are read at each run, so an instrument bought later is watched from its next run and one sold is not.

## selectionFrom(params Params) (Selection, error)

1. Read held_instruments with Params.Boolean; it is false when missing.
2. Read the instruments setting with Params.Instruments.
3. if held_instruments is false and instruments is missing, return an error naming both settings.
4. Return the selection.

#### Errors

- **1.** return the error of Params.Boolean, for a value that is not true or false.

---

- **2.** return the error of Params.Instruments, for the former word held or any other text, an empty list, a repeated ticker or a ticker that is not text.

---

- **3.** return an error naming the settings.

## NewInstrumentRecovery(store, events) *InstrumentRecovery

Build the monitor. Name is instrument.recovery; ValidateParams and Run are as InstrumentDrawdown, reading the state through store.GetInstrumentRecoveryState and recording with extremes.RecordRecovery, with the ticker and an at sign as the subject prefix.
