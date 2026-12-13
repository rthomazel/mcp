# Constants

heldInstrumentsKey = "held_instruments", the setting that adds the held instruments to a selection.

# Types

## Selection

1. Held bool, when the held instruments are added to the listed tickers
2. Tickers []string, upper case, in the order written; none when only the holdings are watched

The instruments an instrument monitor watches, read from its held_instruments and instruments settings.

# Functions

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
