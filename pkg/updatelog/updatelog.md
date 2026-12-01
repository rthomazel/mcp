# Types

## Update

1. ID int64, zero for an update not yet stored
2. Provider *string, nil for runs that call no provider
3. DataType string, a server's own data type
4. StartedAt Time
5. CompletedAt Time
6. Status string, one of the statuses below
7. RecordsUpdated int
8. ErrorMessage string
9. DateFrom *Date
10. DateTo *Date
11. Reason string

One row of the updates log. A snapshot run records DateFrom and DateTo as the same date; a completed one is the idempotency marker for that date.

## Filter

1. DataType string, empty for any
2. Status string, empty for any
3. Limit int, zero meaning listing.DefaultLimit, capped at listing.MaxLimit

Selects updates log rows.

# Constants

StatusCompleted = "completed", StatusIncomplete = "incomplete", StatusFailed = "failed". The running status exists in the schema but is unused: an outcome is recorded once, when the run ends.

# Interfaces

## Store

1. Record(ctx Context, update Update) error
2. List(ctx Context, filter Filter) ([]Update, error)

The updates log. Record appends one row; List returns rows newest first, limited. Both return apperr.ErrInvalidInput.

# Functions

## ValidStatus(value string) bool

Return whether value is one of the statuses.

## Filter.Validate() error

Return apperr.ErrInvalidInput for an unknown status or a negative limit.

## Filter.ResolvedLimit() int

Return listing.ResolveLimit of the limit.

## Update.Validate() error

Return apperr.ErrInvalidInput for an unknown status or an update that completed before it started. Data types and rules that depend on them belong to each server.

## NewPGStore(db *sqlx.DB, dataTypes []string) *PGStore

Build the Postgres store over the handle. Only the data types listed are valid.

## PGStore.Record(ctx Context, update Update) error

1. Validate the update and its data type.
2. Insert it with Insert.

#### Errors

- **1.** if invalid, return apperr.ErrInvalidInput.

---

- **2.** if the insert fails, log it at error level and return the wrapped error.

## PGStore.List(ctx Context, filter Filter) ([]Update, error)

Validate the filter and its data type, then return Select over ListSQL, newest first by start then id.

## Insert(ctx Context, ext ExecerContext, update Update) error

Insert one row, on a transaction when the log entry belongs to a larger unit of work, so the entry exists if and only if the work committed. Empty text is stored as null.

## Select(ctx Context, db QueryerContext, query string, args ...any) ([]Update, error)

Run a query selecting the columns in ListSQL order and scan each row into an Update; a null completion time is the zero time.
