# Constants

HeldKey = "held_instruments", the setting that adds every instrument with an active position to a selection.

# Types

## Params map[string]any

The settings of one monitor from its entry, as decoded from YAML: text, numbers, booleans, lists and mappings. The monitor alone knows their meaning; the accessors check a shape and name the setting in every error. A missing setting is reported as ok false and never as an error, so each monitor decides what is required.

## Selection[T comparable]

1. Held bool, every instrument with an active position is added to the listed items
2. Items []T, in the order written: upper-case tickers, or positive instrument ids, by what the server names instruments by

The instruments a monitor watches.

# Functions

## Params.Unknown(allowed ...string) error

Return an error naming the first setting, in name order, that is not allowed, and nil otherwise.

## Params.Text(key string) (text string, ok bool, err error)

Return the setting when it is text. Any other kind is an error.

## Params.Decimal(key string) (Decimal, bool, error)

Read the setting with Text, then parse it with decimal.Parse. A number written without quotes is an error, since it would pass through floating point.

## Params.Duration(key string) (duration.Duration, bool, error)

1. if the setting is missing, return ok false.
2. if it is not text, fail: a YAML number is a duration with no unit.
3. Parse it with duration.Parse, naming key as the setting.

#### Errors

- **2.** return the unit-is-missing error.

## Params.DurationOr(key string, fallback string) (duration.Duration, error)

Return the setting as Params.Duration reads it, or the fallback text parsed with the key as its setting name when the setting is missing. The fallbacks are the monitors' documented defaults.

## Params.Mappings(key string) ([]Params, bool, error)

Return the setting as a non-empty list of mappings, each as Params so nested keys are checked with the same accessors. Another shape or an empty list is an error naming the setting and, for an item, its position.

## Params.Instruments(key string) ([]string, bool, error)

1. Read a non-empty list of text items.
2. Trim and upper-case each ticker.
3. Return the tickers.

#### Errors

- **1.** a scalar, including the word held, a mapping, an empty list or a non-text item is an error.

---

- **2.** an empty ticker, or one listed twice, is an error.

A single instrument is written as a list of one.

## Params.Boolean(key string) (value bool, ok bool, err error)

Return the setting when it is true or false; text and numbers are errors naming the setting. A missing setting is ok false.

## Params.list(key string) ([]any, bool, error)

Return the setting as a non-empty list; any other shape is an error.

## Params.InstrumentIDs(key string) ([]int, bool, error)

1. Read a non-empty list of whole numbers of 1 or more.
2. Return the ids.

#### Errors

- **1.** a scalar, including the word held, an item that is text, a fraction, zero or negative, or an id listed twice, is an error naming the setting.

## Params.TickerSelection(key string, heldByDefault bool) (Selection[string], error)

Read the tickers under key with Params.Instruments and the selection with selection.

## Params.IDSelection(key string, heldByDefault bool) (Selection[int], error)

Read the instrument ids under key with Params.InstrumentIDs and the selection with selection.

## selection[T comparable](p Params, key string, items []T, listed, heldByDefault bool) (Selection[T], error)

1. Read held_instruments with Params.Boolean.
2. if heldByDefault, held_instruments is not set and nothing is listed, the selection is Held.
3. if it is neither Held nor listed, return an error.
4. Return the held flag and the listed items.

#### Errors

- **1.** return the error of Params.Boolean, for a value that is not true or false.
- **3.** return an error naming both settings: the list is required unless held_instruments is true. This includes held_instruments false with no list.

A monitor that has no default for held needs at least one of the two settings; a list alone watches only the list.

## Selection.Has(item T) bool

True when the selection is Held or lists the item.

## Selection.Resolve(ctx Context, listHeld func(Context) ([]T, error)) ([]T, error)

1. Start from a copy of the listed items.
2. if the selection is not Held, return them without calling listHeld.
3. Call listHeld, then append each held item that is not already listed, so an instrument that is both is watched once.
4. Return the items, listed ones first.

#### Errors

- **3.** if listHeld fails, return the wrapped error.

## Params.Integer(key string) (int, bool, error)

Return the setting when it is a whole number; text and fractions are errors naming the setting.

## Params.Words(key string) ([]string, bool, error)

Read a setting that must be a non-empty list of distinct words as text, trimmed and in upper case, and whether it is present.

#### Errors

- Return an error for a value that is not a non-empty list, an item that is not text or is blank, or a word listed twice.
