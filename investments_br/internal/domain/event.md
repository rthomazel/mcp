# Types

## EventTypes and Events

NotificationFailed "notification.failed", SnapshotIncomplete "notification.snapshot.incomplete" and DataRunFailed "notification.data.run_failed", the names of the event types, dot-separated lowercase words, in one place. Later monitors add theirs, among them HoldingMaturity "notification.holding.maturity", HoldingCouponDue "notification.holding.coupon_due", ReportStale "notification.report.stale", PortfolioDrawdown "notification.portfolio.drawdown", PortfolioATH "notification.portfolio.ath", PortfolioRecovery "notification.portfolio.recovery", InstrumentRecovery "notification.instrument.recovery" and TaxBandStep "notification.tax.band_step". Event types allow underscores and not hyphens, so the monitor of the tax band step is `tax.band_step`.

## NotificationPrefix = "notification."

Starts the type of every event that produces a notification, from pkg/notify.

## Event, DraftEvent, EventPolicy, EventStore, NotificationFailedData

Aliases of the outbox types of pkg/outbox, shared with the other servers; see its model. ErrEventNotFound and ErrEventNotRemovable are the outbox errors, shown to the caller as they are.

## Currencies

CurrencyUSD "USD", CurrencyEUR "EUR" and CurrencyNone "NONE": the foreign currencies, and none.

## FXRate

1. Currency string, USD or EUR
2. Rate Decimal, BRL per one unit of the currency
3. Date Date, the day of the rate

The rate of the event's day, kept with the event. Display only: nothing is calculated with it, and the messages no longer show it.

## FXProvider

1. Name() string
2. FetchRate(ctx Context, currency string, date Date) (FXRate, error)

The source of the rates. FetchRate returns the rate of the latest day on or before date that has one, and ErrInvalidInput for a currency other than USD or EUR.

## FXRangeProvider

1. FXProvider
2. FetchRates(ctx Context, currency string, from, to Date) ([]FXRate, error)

An FXProvider that gives the rates of a range in one request. FetchRates returns the rate of every day from the first to the last, inclusive, that has one, oldest first, and ErrInvalidInput for a currency other than USD or EUR.

## SnapshotIncompleteData

1. Date Date, the business day with no snapshot

The payload of the snapshot incomplete event.

## DataRunFailedData

1. DataType string
2. Status string, failed or incomplete
3. StartedAt string, RFC 3339
4. RecordsUpdated int
5. DateFrom \*Date and DateTo \*Date, the range the run covered, omitted when none
6. Provider string, omitted when none
7. ErrorMessage string, omitted when none

The payload of the data run failed event: the run as the updates log has it.

# Functions

## ToCurrency(brl Decimal, rate Decimal) (Amount, error)

Convert BRL to a foreign currency: the BRL over the rate, which is BRL per unit. For display only.

#### Errors

- ErrInvalidInput, for a rate that is not above zero or an amount that is not a number.
