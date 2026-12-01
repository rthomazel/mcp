# Functions

## Open(dsn string) (*sqlx.DB, error)

1. Parse the DSN as a pgx configuration.
2. Open a database handle on it.
3. Ping the database, up to 5 attempts 10 seconds apart, logging each failed attempt at warn level.
4. Return the handle.

#### Errors

- **1.** if the DSN is not valid, return the wrapped error.

---

- **3.** if every attempt fails, close the handle and return the wrapped error naming the attempts.

## WithTx(ctx Context, db *sqlx.DB, fn func(tx *sqlx.Tx) error) error

1. Begin a read committed transaction.
2. Run fn with it.
3. Commit and return nil.

#### Errors

- **1.** if beginning fails, return the wrapped error.

---

- **2.** if fn fails, roll back and return its error, joined with the rollback error when rolling back also fails.

---

- **3.** if committing fails, return the wrapped error.

## IsUniqueViolation(err error) bool, IsForeignKeyViolation(err error) bool, IsCheckViolation(err error) bool

Report whether err is a Postgres error with SQL state 23505, 23503 or 23514.

## Migrate(db *sql.DB, files fs.FS, dir string) error

1. Build a golang-migrate pgx driver over db.
2. Read the migrations in dir of files.
3. Apply every pending up migration; nothing pending is not an error.

#### Errors

- **1, 2.** if the driver or the source cannot be built, return the wrapped error.

---

- **3.** if applying fails, return the wrapped error.
