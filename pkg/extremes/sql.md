# Constants

DrawdownBody = the part of a drawdown query after its series, over a relation daily_value(date, value) that the caller defines, so any series can reuse it. $1 is the increment and $2 the most levels. Take each row's running maximum of the values up to and including its date; take the latest row and the all-time high, the earliest date reaching the maximum; generate the levels, minus the increment times one up to the deepest multiple the latest drawdown reaches, at most $2; and for each level the crossing, the date of the first row after the most recent row shallower than the level. A row is shallower than a level when its drawdown is above it, compared by cross multiplication so no division rounds it, and a zero maximum is shallower than every level. Percent values are in percent units, computed by Postgres with trim_scale.

HighBody = the part of a high query after its series, over the same relation: the latest row and the highest value on an earlier date, the earliest date winning a tie; report the latest, the previous high, whether the latest is strictly greater, and the difference and its percent of the previous high, null without a previous row.

RecoveryBody = the part of a recovery query after its series, over the same relation, with $1 the increment and $2 the most levels. Take the latest row and the reference high: the highest value among earlier rows, the earliest date winning a tie; the low: the lowest value from the reference high's date through the latest, the earliest date winning a tie; and the low's percent of the high, trimmed. Generate the levels from minus the increment down to the low's percent, at most $2, and keep the levels the latest value is strictly above, by cross multiplication; of those the shallowest is the recovered level. Its recovery date is the day after the most recent row, from the reference high's date on, whose value is at or below the level. Nothing is returned when there is no earlier row, or when no reached level is recovered; the state then carries only the latest row and the reference high.

# Functions

## ReadDrawdown(ctx Context, db QueryerContext, what string, increment Decimal, query string, args ...any) (DrawdownState, error)

1. if increment is not positive, return ErrInvalidInput.
2. Run the query, which ends in DrawdownBody, with the increment, MaxLevels and the args.
3. Collect its rows into a state: the first row's date, value, percent and high, and a level for each row that has one, in order.
4. Return the state, with no levels and a zero date when there are no rows.

#### Errors

- **1.** return ErrInvalidInput naming the increment.

---

- **2.** return the error wrapped with what.

---

- **3.** return the wrapped scanning error.

What names the series in errors, for example the instrument. At most MaxLevels levels are returned, so a tiny increment cannot produce an unbounded result; the deeper ones are not reported.

## ReadRecovery(ctx Context, db QueryerContext, what string, increment Decimal, query string, args ...any) (RecoveryState, error)

1. if increment is not positive, return ErrInvalidInput.
2. Run the query, which ends in RecoveryBody, with the increment, MaxLevels and the args.
3. Scan the first row into a state, with Recovered set only when the row has a level.
4. Return the state, zero when there are no rows.

#### Errors

- **1.** return ErrInvalidInput naming the increment.

---

- **2.** return the error wrapped with what.

---

- **3.** return the wrapped scanning error.

What is as for ReadDrawdown.

## ReadHigh(ctx Context, db QueryerContext, what string, query string, args ...any) (*HighState, error)

1. Run the query, which ends in HighBody, with the args.
2. if there is no row, return nil.
3. Return the state, with Previous and the increases only when there is a previous row.

#### Errors

- **1.** return the error wrapped with what.
