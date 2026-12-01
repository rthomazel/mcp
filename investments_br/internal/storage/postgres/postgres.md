# Types

## Store

1. db *sqlx.DB

Implements the domain store interfaces and is the core they share: the connection. Its methods are spread across files by concern: instrument.go for the registry, transaction.go for the ledger and the lots. Each method is its own unit of work.

# Functions

## Open(dsn string) (\*Store, func() error, error)

Connect with pgdb.Open, which retries the ping, and return the store and the function that closes the connection.

## Store.DB() \*sql.DB

Return the underlying handle, used by the migration runner.
