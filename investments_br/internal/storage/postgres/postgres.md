# Types

## Store

1. db *sqlx.DB
2. settings Settings, the valuation's tunables
3. events \*outbox.PGStore, the events outbox

Implements the domain store interfaces and is the core they share: the connection. Its methods are spread across files by concern: instrument.go for the registry, transaction.go for the ledger and the lots, calendar.go for the business calendar, rate.go for the rates and valuation.go for the values and reports. Each method is its own unit of work.

# Functions

## Settings

An alias of domain.ValuationSettings.

# Functions

## Open(dsn string, settings Settings, events EventPolicy) (\*Store, func() error, error)

Connect with pgdb.Open, which retries the ping, and return the store, holding the settings and the outbox built from the event policy, and the function that closes the connection.

## Store.DB() \*sql.DB

Return the underlying handle, used by the migration runner.

## Store.UpdateLog() \*updatelog.PGStore

Return the updates log of pkg/updatelog over the same connection, accepting the data types of domain.UpdateDataTypes.

## Store.Events() \*outbox.PGStore

Return the events outbox of pkg/outbox over the same connection, which announces a delivery given up on with the notification failed type.
