# Types

## PortfolioDrawdown

1. store domain.MonitorStore, for the drawdown state
2. events domain.EventStore, where the events are recorded

Watches the stocks value, securities without crypto, falling to multiples of an increment below its all-time high. Specified in spc/monitors/portfolio-extremes.spec.md.

## PortfolioATH

1. store domain.MonitorStore, for the high state
2. events domain.EventStore, where the events are recorded and the last one is read

Watches the stocks value reaching a new all-time high, at most once in each interval.

## PortfolioRecovery

1. store domain.MonitorStore, for the recovery state
2. events domain.EventStore, where the events are recorded

Watches the stocks value rising back above levels of an earlier drawdown. Specified in spc/monitors/portfolio-recovery.spec.md.

# Functions

## NewPortfolioDrawdown(store, events) \*PortfolioDrawdown and NewPortfolioATH(store, events) \*PortfolioATH

Build the monitors.

## Name() string

The event types without their prefix: portfolio.drawdown and portfolio.ath, the keys of their entries in the monitors configuration.

## ValidateParams(params Params) error

The drawdown requires a positive `increment_pct` with extremes.DrawdownSettings; the high accepts an `interval` with extremes.HighSettings. Any other key is refused.

## PortfolioDrawdown.Run(ctx Context, params Params) error

1. Read the increment as ValidateParams does.
2. Read the state through store.GetDrawdownState.
3. For the deepest level, the last of the state, record a portfolio drawdown event with extremes.RecordDeepest, with the state and the level as its payload and the level and its crossing date as subject. The shallower levels are not announced.
4. With no level crossed, log at info level.

#### Errors

- **1, 2.** return the wrapped error.
- **3.** if recording fails, return the wrapped error; the level is recorded by the next run.

Recording is idempotent per subject, so repeating the run, or a later run in the same stay, records nothing, and the level of a stay that was cleared and entered again has a new crossing date and so a new subject. The state is computed by the store from stored snapshots, so the monitor holds no state beyond the outbox.

## PortfolioATH.Run(ctx Context, params Params) error

1. Read the interval as ValidateParams does.
2. Read the state through store.GetHighState.
3. Record a portfolio ATH event with extremes.RecordHigh, with the state and the date of the last announced high as its payload and the date as subject.
4. With no new high, or one within the interval of the last, log at info level.

#### Errors

- **1, 2.** return the wrapped error.
- **3.** return the error of RecordHigh.

## NewPortfolioRecovery(store, events) *PortfolioRecovery

Build the monitor. Name is portfolio.recovery and ValidateParams requires a positive `increment_pct` with extremes.DrawdownSettings, refusing any other key.

## PortfolioRecovery.Run(ctx Context, params Params) error

1. Read the increment as ValidateParams does.
2. Read the state through store.GetRecoveryState.
3. Record a portfolio recovery event with extremes.RecordRecovery, with the state as its payload and the level and recovery date as subject.
4. With nothing recovered, log at info level.

#### Errors

- **1, 2.** return the wrapped error.
- **3.** return the wrapped error; the level is recorded by the next run.

Idempotent per subject, no state beyond the outbox, as PortfolioDrawdown.
