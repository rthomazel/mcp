# Functions

## Store.withTx(ctx Context, fn func(tx *sqlx.Tx) error) error

Return pgdb.WithTx over the store's connection; see its model in pkg/pgdb.

Read committed is sufficient: writers that need a consistent ledger take the instrument row lock before reading it.
Every Store method that touches more than one statement uses this, so partial writes never become visible.
