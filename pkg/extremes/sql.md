# Constants

Body = the part of a state query after its series, over a relation daily_value(date, value) that the caller defines, so any series can reuse it. $1 is the increment and $2 the most levels. Take each row's running maximum of the values up to and including its date; the latest row; the all-time high, the earliest date reaching the maximum; the low, the lowest value from the high's date on, the earliest date winning a tie; and the previous high, the highest value on an earlier date, the earliest date winning a tie. Count the levels the latest drawdown is at or below and the levels the low reached, each the integer part of the drawdown over the increment, zero for a zero maximum. Generate the levels from minus the increment down to the greater count, at most $2, one row each, and for each level: when the value is at or below it, the crossing, the date of the first row after the most recent row shallower than the level; when it is the level after the deepest the value is at or below, the recovery date, the date of the first row after the most recent row from the high's date on that is at or below it. A row is shallower than a level when its drawdown is above it, compared by cross multiplication so no division rounds it, and a zero maximum is shallower than every level. The recovered level exists only when the low reached it, which the generated levels bound. With no levels one row carries the rest. Percent values are in percent units, computed by Postgres with trim_scale.

# Functions

## Read(ctx Context, db QueryerContext, what string, increment Decimal, maxLevels int, query string, args ...any) (State, error)

1. if increment is not positive, return ErrInvalidInput.
2. Run the query, which ends in Body, with the increment, maxLevels and the args.
3. Collect its rows into a state: the first row's date, value, percent, high, low and previous high with its increase, and for each row with a crossing a level, in order, and for the row with a recovery date the recovered level and its date.
4. Return the state, zero with no levels when there are no rows.

#### Errors

- **1.** return ErrInvalidInput naming the increment.

---

- **2.** return the error wrapped with what.

---

- **3.** return the wrapped scanning error.

What names the series in errors, for example the instrument. At most MaxLevels levels are returned by the readers, so a tiny increment cannot produce an unbounded result.

## ReadDrawdown(ctx Context, db QueryerContext, what string, increment Decimal, query string, args ...any) (DrawdownState, error)

Return the drawdown view of Read with MaxLevels.

## ReadRecovery(ctx Context, db QueryerContext, what string, increment Decimal, query string, args ...any) (RecoveryState, error)

Return the recovery view of Read with MaxLevels.

## ReadHigh(ctx Context, db QueryerContext, what string, query string, args ...any) (*HighState, error)

Return the high view of Read with an increment of one and no levels, since a high needs none; nil for an empty series.
