# Types

View types render domain values for the agent: snake_case keys, exact decimal strings, YYYY-MM-DD dates and RFC 3339 times, null for an absent value and an empty list rather than null for a list. They carry the fields of their domain type, and they are not modelled one by one: instrumentView with its terms, transactionView, lotView, totalsView, lotTaxView, curveCheckView, holdingView, portfolioView with classTotalsView, snapshotView and snapshotDayView, fxView and the foreign figures of totals, holdings and snapshots, priceView, rateView with gapsView, ratesView, updateView and statusView.

A lot id of zero is null, as is an absent against-instrument id.

# Functions

## formatDate(date Date) string

The date as YYYY-MM-DD.

## optionalDateText, optionalDatePointer, optionalText, optionalString

The text of a date, a pointer to a date, a decimal or a string, or nil when it is zero, nil or empty.

## cents(value Decimal) \*string, centsText(value Decimal) string

A BRL amount rounded to cents, always written with two places: nil for an empty amount in the first. Text that is not a number is kept as it is. Every BRL amount of the portfolio and snapshot views goes through them, the figures of a lot and of the curve check too; units do not.

## orEmpty(reasons []string) []string

The reasons, or an empty list for none.

## dateTexts(dates []Date) []string

The dates as texts.
