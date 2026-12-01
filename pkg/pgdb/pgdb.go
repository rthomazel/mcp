package pgdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

const (
	pingAttempts = 5
	pingBackoff  = 10 * time.Second

	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
	checkViolation      = "23514"
)

// Open connects to the database, retrying the first ping, and returns the handle.
func Open(dsn string) (*sqlx.DB, error) {
	connConfig, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parsing dsn: %w", err)
	}

	handle := sqlx.NewDb(stdlib.OpenDB(*connConfig), "pgx")

	for attempt := range pingAttempts {
		if err = handle.PingContext(context.Background()); err == nil {
			return handle, nil
		}

		if attempt == pingAttempts-1 {
			_ = handle.Close()

			return nil, fmt.Errorf("pinging database after %d attempts: %w", pingAttempts, err)
		}

		slog.Warn("ping failed, retrying", "attempt", attempt+1, "backoff", pingBackoff, "err", err)
		time.Sleep(pingBackoff)
	}

	return handle, nil
}

// WithTx runs fn in a read committed transaction, committing when fn succeeds
// and rolling back when it fails.
func WithTx(ctx context.Context, db *sqlx.DB, fn func(tx *sqlx.Tx) error) error {
	tx, err := db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}

	if err := fn(tx); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return errors.Join(err, fmt.Errorf("rolling back: %w", rollbackErr))
		}

		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

// IsUniqueViolation reports a unique constraint violation.
func IsUniqueViolation(err error) bool { return hasSQLState(err, uniqueViolation) }

// IsForeignKeyViolation reports a foreign key violation.
func IsForeignKeyViolation(err error) bool { return hasSQLState(err, foreignKeyViolation) }

// IsCheckViolation reports a check constraint violation.
func IsCheckViolation(err error) bool { return hasSQLState(err, checkViolation) }

func hasSQLState(err error, code string) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == code
}
