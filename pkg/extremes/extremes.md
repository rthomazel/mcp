# Constants

MaxLevels = 100, the most levels one drawdown state reports.

# Types

## Point

A value on a date: Date, Value.

## Level

1. Level Decimal, a negative percent that is a multiple of the increment, for example "-6"
2. CrossedOn Date, the first date of the current stay at or below the level

The day after the most recent date whose drawdown was shallower than the level. A drawdown of zero is shallower than every level, so a crossing always exists.

## DrawdownState

1. Date Date, the latest date of the series
2. Value Decimal, the value on Date
3. DrawdownPercent Decimal, the latest value as a percent of the all-time high minus one hundred, zero or negative
4. HighDate Date, the all-time high through Date, the earliest date winning a tie
5. HighValue Decimal, the value on HighDate
6. Levels []Level, every level the drawdown is at or below, shallowest first, capped at MaxLevels

No levels means the drawdown is shallower than the first, or the series is empty. A change in value, not a return, over whatever series the caller reads.

## HighState

1. Date Date, the latest date of the series
2. Value Decimal, the value on Date
3. Previous *Point, the highest value on an earlier date, the earliest date winning a tie, nil for the first value
4. NewHigh bool, the value is strictly greater than every earlier one; false without Previous
5. Increase Decimal, Value minus the previous high; empty without Previous
6. IncreasePercent Decimal, as a percent of the previous high; empty without Previous or when it is zero

A value equal to the previous high is not a new high.

## State

1. Date Date, the latest date of the series
2. Value Decimal, the value on Date
3. DrawdownPercent Decimal, the latest value as a percent of the all-time high minus one hundred, zero or negative
4. HighDate Date, the all-time high through Date, the earliest date winning a tie
5. HighValue Decimal, the value on HighDate
6. LowDate Date, the lowest value from HighDate through Date, the earliest date winning a tie
7. LowValue Decimal, the value on LowDate
8. LowPercent Decimal, LowValue as a percent of HighValue minus one hundred, zero or negative
9. Previous *Point, the highest value on an earlier date, the earliest date winning a tie, nil for the first value
10. NewHigh bool, the value is strictly greater than every earlier one; false without Previous
11. Increase Decimal, Value minus the previous high; empty without Previous
12. IncreasePercent Decimal, as a percent of the previous high; empty without Previous or when it is zero
13. Levels []Level, every level the value is at or below, shallowest first, capped at MaxLevels
14. RecoveredLevel Decimal, the shallowest level the low reached and the value is back above; empty when none
15. RecoveredOn Date, the day after the most recent date at or below RecoveredLevel

Everything the three monitors judge about a series, read at once so that they agree on where the value stands. A level is reached when LowPercent is at or below it and recovered when the value is above it. RecoveredLevel is the level after the deepest the value is at or below, when it was reached, so none at the low, none when the decline reached no level and none on a new high, which starts a decline with no levels. Same levels and cross-multiplied comparison for crossings and recoveries.

Zero value, with no Levels, for an empty series. A change in value, not a return, over whatever series the caller reads. DrawdownState, HighState and RecoveryState are views of it.

## RecoveryState

1. Date Date, the latest date of the series
2. Value Decimal, the value on Date
3. DrawdownPercent Decimal, from the all-time high, zero or negative
4. HighDate Date, the all-time high
5. HighValue Decimal, the value on HighDate
6. LowDate Date, the lowest value since the high
7. LowValue Decimal, the value on LowDate
8. LowPercent Decimal, of HighValue, zero or negative
9. Level Decimal, the shallowest recovered level, empty when none
10. RecoveredOn Date, when the value rose above Level

## HighOutcome

What RecordHigh came to: NoNewHigh, WithinInterval or Announced.

# Functions

## State.Drawdown() DrawdownState

Return the drawdown view: date, value, drawdown, high and levels.

## State.High() *HighState

Return the high view, nil for an empty series.

## State.Recovery() RecoveryState

Return the recovery view, with Level and RecoveredOn from RecoveredLevel and RecoveredOn.

## DrawdownState.Deepest() (Level, bool)

Return the last level of the state, false when it has none.

## Level.Subject() string

Return the level, an at sign and the crossing date as YYYY-MM-DD. A level is announced once for each stay below it because a new stay has a new crossing date.

## RecordDeepest(ctx Context, events outbox.Store, eventType string, subjectPrefix string, state DrawdownState, payload func(Level) any) (bool, error)

1. Take the deepest level of the state; if there is none, return false.
2. Encode payload(level) as the event data.
3. Record an event of the type through events.Record, with the prefix and level.Subject() as its subject.
4. Return true.

#### Errors

- **2.** return the wrapped encoding error.

---

- **3.** return the wrapped error.

Only the deepest level is announced: the shallower ones would repeat the same drawdown, which a new monitor would otherwise flood the channel with. Recording is idempotent per subject, so a run in the same stay records nothing. The prefix is empty or ends in an at sign, for example the instrument and an at sign.

## RecoveryState.Subject() string

Return the level, an at sign and the recovery date as YYYY-MM-DD, empty when nothing is recovered. A level is announced once for each recovery of it because a new recovery has a new date.

## RecordRecovery(ctx Context, events outbox.Store, eventType string, subjectPrefix string, state RecoveryState, payload func(RecoveryState) any) (bool, error)

1. if state.Level is empty, return false.
2. Encode payload(state) as the event data.
3. Record an event of the type through events.Record, with the prefix and the state's subject as its subject.
4. Return true.

#### Errors

- **2.** return the wrapped encoding error.

---

- **3.** return the wrapped error.

Only the shallowest recovered level is announced, the mirror of RecordDeepest, and recording is idempotent per subject. The prefix is as for RecordDeepest.

## RecordHigh(ctx Context, events outbox.Store, eventType string, subjectPrefix string, state *HighState, interval Duration, payload func(last *Date) any) (HighOutcome, error)

1. if the state is nil or not a new high, return NoNewHigh.
2. Read the date of the latest event of the type whose subject starts with the prefix, with monitors.LastEventDate.
3. if it is within the interval of the state's date, with monitors.WithinInterval, return WithinInterval.
4. Encode payload(last) as the event data.
5. Record an event of the type with the prefix and the state's date as its subject.
6. Return Announced.

#### Errors

- **2.** return the error of LastEventDate.

---

- **4.** return the wrapped encoding error.

---

- **5.** return the wrapped error.

The payload carries the date of the last announced high, nil when none, and the event data must carry the judged date as date, which LastEventDate reads back.
