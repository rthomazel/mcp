# Constants

IncrementKey = "increment_pct", the one setting of a drawdown monitor. IntervalKey = "interval", the one setting of an all-time high monitor. DefaultInterval = "15d", the interval of a monitor that sets none.

# Functions

## DrawdownSettings(params Params, extra ...string) (Decimal, error)

1. Reject any setting other than IncrementKey and the extra ones with Params.Unknown.
2. Read the increment with Params.Decimal.
3. Return it.

#### Errors

- **1.** return an error naming the unknown setting.

---

- **2.** return an error naming the setting when it is missing, does not parse or is not greater than zero.

The extra settings are the caller's to read, such as the instruments.

## HighSettings(params Params, extra ...string) (Duration, error)

1. Reject any setting other than IntervalKey and the extra ones with Params.Unknown.
2. Read the interval with Params.DurationOr and DefaultInterval.
3. Return it.

#### Errors

- **1.** return an error naming the unknown setting.

---

- **2.** return an error naming the setting when it does not parse.
