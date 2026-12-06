# Types

## ForeignRates

1. Enabled() bool
2. Rates(ctx Context, dates []Date) map[Date]\*FXRate

The rates of the display currency, for the figures the tools show beside BRL. Rates gives, for each date, the close of the latest day on or before it, and leaves out a date with none. The server gives it the fx source (fx source.md).

## converter

1. rate \*FXRate, nil for none

Turns BRL amounts into the display currency at one rate. amount gives the amount over the rate rounded to cents, nil with no rate or no amount, and view the fx member: the currency, the rate and the rate date. With no rate it gives nothing.

## fxView

1. Currency string
2. Rate string, BRL per one unit
3. RateDate string

The rate a response was converted at.

## foreignTotals, foreignHolding

The figures in the display currency: for totals the gross value, estimated tax, net value, assets gross, liabilities and net worth; for a holding or a snapshot the gross value, estimated tax, net value and market value. Each is nil when the BRL figure is.

# Functions

## Handler.SetForeignRates(rates ForeignRates)

Give the tools the rates; without them the tools answer in BRL alone.

## Handler.foreignRates(ctx Context, dates []Date) map[Date]\*FXRate

The rate on each date, or nothing when there are no rates or the display currency is off.

## withCurrencyKey(base any, currency string, foreign any) ([]byte, error)

Write base as a JSON object with one more member at the end: the foreign figures, under the currency in lower case (usd, eur). The currency is a value and not a field, so it cannot be a struct tag. With no foreign figures, or no currency, base is written as it is.

## totalsView.MarshalJSON, holdingView.MarshalJSON, snapshotView.MarshalJSON

Write the view, then its foreign figures under the lower case currency, when it has any. A named type of each keeps the encoding from calling itself.

## classTotalsView.MarshalJSON

Write the class first, then the totals as they encode, since the embedded totals' own encoding would otherwise be the whole object and lose the class.
