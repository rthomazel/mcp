# Constants

incrementKey = "increment_pct", the one setting of the drawdown.

intervalKey = "interval", the one setting of the high. athDefaultInterval = "15d", its default; both are in keys.go.

# Types

## PortfolioDrawdown

1. store domain.MonitorStore, for the drawdown state
2. events domain.EventStore, where the events are recorded

The monitor for the stocks value, securities without crypto, falling to a multiple of the increment below its all-time high.

## PortfolioATH

1. store domain.MonitorStore, for the high state
2. events domain.EventStore, where the events are recorded and the last one is read

The monitor for the stocks value, securities without crypto, reaching a new all-time high, at most once in each interval.

# Functions

## NewPortfolioDrawdown(store domain.MonitorStore, events domain.EventStore) *PortfolioDrawdown

Build the monitor.

## PortfolioDrawdown.Name() string

Return domain.Events.PortfolioDrawdown without domain.NotificationPrefix, portfolio.drawdown, the key of its entry in the monitors configuration.

## PortfolioDrawdown.ValidateParams(params Params) error

1. Reject any setting other than incrementKey with Params.Unknown.
2. Read the increment setting with Params.Decimal.
3. Return nil.

#### Errors

- **1.** return an error naming the unknown setting.

---

- **2.** if the setting is missing, does not parse or is not positive by Decimal.Sign, return an error naming it.

## PortfolioDrawdown.Run(ctx Context, params Params) error

1. Parse the increment setting.
2. Read the state through store.GetDrawdownState.
3. if the state has no levels, log at info level and return nil.
4. Take the deepest level, the last of the state, and record a portfolio drawdown event through events.Record, with drawdownSubject as its subject and a PortfolioDrawdownData built from the state and that level as its payload. The shallower levels are not announced: they would only repeat the same drawdown.
5. Log at info level the deepest level and whether it was recorded or already announced.
6. Return nil.

#### Errors

- **1.** if parsing fails, return the wrapped error.

---

- **2.** if reading fails, return the wrapped error.

---

- **4.** if recording fails, return the wrapped error; the level is recorded by the next run.

Recording is idempotent per subject, so repeating the run, or a later run in the same stay, records nothing, and the level of a stay that was cleared and entered again have a new crossing date and so a new subject. The state is computed by the store from stored snapshots, so the monitor holds no state beyond the outbox.

## drawdownSubject(level Decimal, crossedOn Date) string

Return the level, an at sign and the crossing date as YYYY-MM-DD, for example -6@2026-11-10.

## NewPortfolioATH(store domain.MonitorStore, events domain.EventStore) *PortfolioATH

Build the monitor.

## PortfolioATH.Name() string

Return domain.Events.PortfolioATH without domain.NotificationPrefix, portfolio.ath.

## PortfolioATH.ValidateParams(params Params) error

1. Reject any setting other than intervalKey with Params.Unknown.
2. Read the interval with Params.DurationOr and athDefaultInterval.
3. Return nil.

#### Errors

- **2.** return the duration error naming the setting and the text.

## PortfolioATH.Run(ctx Context, params Params) error

1. Read the interval as in ValidateParams.
2. Read the state through store.GetHighState.
3. if there is no state or it is not a new high, log at info level and return nil.
4. Read the date of the last portfolio ATH event with lastEventDate.
5. if withinInterval holds for it, log at info level and return nil.
6. Record a portfolio ATH event through events.Record, with the date formatted YYYY-MM-DD as its subject and a PortfolioATHData built from the state and the last date as its payload.
7. Return nil.

#### Errors

- **1.** if reading fails, return the error.

---

- **2.** if reading fails, return the wrapped error.

---

- **4.** return the error of lastEventDate.

---

- **6.** if encoding or recording fails, return the wrapped error.

A date is judged once because the date is the subject, so repeating the run, or a weekend, records nothing. A new high the interval suppresses is not announced later: only the date that is the new high when judged can be. State has Previous whenever it is a new high.
