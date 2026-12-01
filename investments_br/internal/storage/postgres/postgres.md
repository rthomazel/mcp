# Types

## Store

1. db *sqlx.DB
2. settings Settings, the valuation's tunables

Implements the domain store interfaces and is the core they share: the connection. Its methods are spread across files by concern: instrument.go for the registry, transaction.go for the ledger and the lots, calendar.go for the business calendar, rate.go for the rates and valuation.go for the values and reports. Each method is its own unit of work.

# Functions

## Settings

An alias of domain.ValuationSettings.

# Functions

## Open(dsn string, settings Settings) (\*Store, func() error, error)

Connect with pgdb.Open, which retries the ping, and return the store, holding the settings, and the function that closes the connection.

## Store.DB() \*sql.DB

Return the underlying handle, used by the migration runner.

## Store.UpdateLog() \*updatelog.PGStore

Return the updates log of pkg/updatelog over the same connection, accepting the data types of domain.UpdateDataTypes.
