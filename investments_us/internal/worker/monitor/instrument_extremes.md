# Types

## InstrumentDrawdown

1. store domain.MonitorStore, for the drawdown state of an instrument and the held tickers
2. events domain.EventStore, where the events are recorded

The monitor for instrument adjusted closes falling to a multiple of the increment below their all-time highs. The instrument counterpart of PortfolioDrawdown, with the same levels, crossings and increment.

## InstrumentATH

1. store domain.MonitorStore, for the high state of an instrument and the held tickers
2. events domain.EventStore, where the events are recorded and the last announced high is read

The monitor for instrument adjusted closes reaching new all-time highs. The instrument counterpart of PortfolioATH: an instrument's first price is not a new high, and instruments are spaced by the interval independently.

# Functions

## NewInstrumentDrawdown(store domain.MonitorStore, events domain.EventStore) *InstrumentDrawdown

Build the monitor.

## InstrumentDrawdown.Name() string

Return domain.Events.InstrumentDrawdown without domain.NotificationPrefix, instrument.drawdown, the key of its entry in the monitors configuration.

## InstrumentDrawdown.ValidateParams(params Params) error

1. Reject any setting other than incrementKey and instrumentsKey with Params.Unknown.
2. Read the increment with incrementFrom.
3. Read the instruments with selectionFrom.
4. Return nil.

#### Errors

- **1.** return an error naming the unknown setting.

---

- **2.** return an error naming the increment setting when it is missing, does not parse or is not positive.

---

- **3.** return an error naming the instruments setting when it is missing or invalid.

## InstrumentDrawdown.Run(ctx Context, params Params) error

1. Read the settings as ValidateParams does.
2. Resolve the selection to tickers with tickersOf.
3. For each ticker judge it, collecting failures.
4. Return the failures joined, nil when there are none.

#### Errors

- **1.** return the wrapped error.

---

- **2.** return the wrapped error.

---

- **3.** a failing instrument does not stop the others: its error names the ticker.

### judge

1. Read the state through store.GetInstrumentDrawdownState.
2. if the ticker is not registered, log a warning and return nil.
3. if the state has no levels, which includes an instrument with no price on the latest price date, log at info level and return nil.
4. Take the deepest level, the last of the state, and record an instrument drawdown event through events.Record, with the ticker, an at sign and drawdownSubject as its subject and an InstrumentDrawdownData built from the state and that level as its payload. The shallower levels are not announced: they would only repeat the same drawdown, which is what a new instrument would otherwise flood the channel with.

Recording is idempotent per subject, so repeating the run, or a later run in the same stay, records nothing; the level of a stay that was cleared and entered again has a new crossing date and so a new subject. The monitor holds no state beyond the outbox.

## NewInstrumentATH(store domain.MonitorStore, events domain.EventStore) *InstrumentATH

Build the monitor.

## InstrumentATH.Name() string

Return domain.Events.InstrumentATH without domain.NotificationPrefix, instrument.ath, the key of its entry in the monitors configuration.

## InstrumentATH.ValidateParams(params Params) error

1. Reject any setting other than intervalKey and instrumentsKey with Params.Unknown.
2. Read the interval with Params.DurationOr and athDefaultInterval.
3. Read the instruments with selectionFrom.
4. Return nil.

#### Errors

- **1.** return an error naming the unknown setting.

---

- **2.** return an error naming the interval setting when it is not a valid duration, which includes a bare number.

---

- **3.** return an error naming the instruments setting when it is missing or invalid.

## InstrumentATH.Run(ctx Context, params Params) error

1. Read the settings as ValidateParams does.
2. Resolve the selection to tickers with tickersOf.
3. For each ticker judge it, collecting failures.
4. Return the failures joined, nil when there are none.

#### Errors

- **1.** return the wrapped error.

---

- **2.** return the wrapped error.

---

- **3.** a failing instrument does not stop the others: its error names the ticker.

### judge

1. Read the state through store.GetInstrumentHighState.
2. if the ticker is not registered, log a warning and return nil.
3. if there is no state or the latest date is not a new high, return nil.
4. Read the date of the last instrument ATH event of the ticker with lastEventDate, over the subject prefix of the ticker and an at sign.
5. if that date is within the interval before the latest date, by withinInterval, log at info level and return nil.
6. Record an instrument ATH event through events.Record, with the ticker, an at sign and the date as its subject and an InstrumentATHData as its payload.

The interval is measured from the date of the last announced event, so the monitor holds no state beyond the outbox.

## tickersOf(ctx Context, store domain.MonitorStore, selection Selection) ([]string, error)

1. if the selection is a list, return its tickers.
2. List the held tickers through store.ListHeldTickers and return them.

#### Errors

- **2.** if listing fails, return the wrapped error.

The held selection is read at each run, so an instrument bought later is watched from its next run and one sold is not.

## selectionFrom(params Params) (Selection, error)

1. Read the instruments setting with Params.Instruments.
2. if it is missing, return an error naming it.
3. Return it.

#### Errors

- **1.** return the error of Params.Instruments, for a word other than held, an empty list, a repeated ticker or a ticker that is not text.

---

- **2.** return an error naming the setting.
