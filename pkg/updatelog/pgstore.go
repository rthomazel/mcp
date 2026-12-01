package updatelog

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"slices"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/pkg/apperr"
)

const (
	// ListSQL selects the updates columns Select reads, newest first, for a
	// data type, a status and a limit.
	ListSQL = `
SELECT id, provider, data_type, started_at, completed_at, status, records_updated,
       error_message, date_from, date_to, reason
FROM updates
WHERE ($1::text IS NULL OR data_type = $1) AND ($2::text IS NULL OR status = $2)
ORDER BY started_at DESC, id DESC
LIMIT $3`

	insertSQL = `
INSERT INTO updates (provider, data_type, started_at, completed_at, status, records_updated,
                     error_message, date_from, date_to, reason)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8::date, $9::date, $10)`
)

// PGStore implements Store over the updates table, whose DDL each server owns.
type PGStore struct {
	db        *sqlx.DB
	dataTypes []string
}

// NewPGStore builds the store over db. Only the data types listed are valid.
func NewPGStore(db *sqlx.DB, dataTypes []string) *PGStore {
	return &PGStore{db: db, dataTypes: dataTypes}
}

var _ Store = (*PGStore)(nil)

// Record validates update and appends it to the log.
func (s *PGStore) Record(ctx context.Context, update Update) error {
	if err := update.Validate(); err != nil {
		return err
	}

	if !s.validDataType(update.DataType) {
		return fmt.Errorf("%w: unknown update data type %q", apperr.ErrInvalidInput, update.DataType)
	}

	if err := Insert(ctx, s.db, update); err != nil {
		slog.ErrorContext(ctx, "recording update failed", "data_type", update.DataType, "err", err)

		return fmt.Errorf("recording update: %w", err)
	}

	return nil
}

// List returns updates log rows, newest first.
func (s *PGStore) List(ctx context.Context, filter Filter) ([]Update, error) {
	if err := filter.Validate(); err != nil {
		return nil, err
	}

	if filter.DataType != "" && !s.validDataType(filter.DataType) {
		return nil, fmt.Errorf("%w: unknown update data type %q", apperr.ErrInvalidInput, filter.DataType)
	}

	return Select(ctx, s.db, ListSQL, nullIfEmpty(filter.DataType), nullIfEmpty(filter.Status), filter.ResolvedLimit())
}

func (s *PGStore) validDataType(value string) bool { return slices.Contains(s.dataTypes, value) }

// Insert appends one row, on a transaction when the log entry belongs to a larger unit of work.
func Insert(ctx context.Context, ext sqlx.ExecerContext, update Update) error {
	_, err := ext.ExecContext(ctx, insertSQL,
		update.Provider, update.DataType, update.StartedAt, update.CompletedAt, update.Status,
		update.RecordsUpdated, nullIfEmpty(update.ErrorMessage), update.DateFrom, update.DateTo,
		nullIfEmpty(update.Reason))

	return err
}

// Select runs a query selecting the updates columns in ListSQL order.
func Select(ctx context.Context, db sqlx.QueryerContext, query string, args ...any) ([]Update, error) {
	updates := []Update{}

	rows, err := db.QueryxContext(ctx, query, args...)
	if err != nil {
		slog.ErrorContext(ctx, "listing updates failed", "err", err)

		return nil, fmt.Errorf("listing updates: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			update          Update
			completed       sql.NullTime
			message, reason sql.NullString
		)

		err := rows.Scan(&update.ID, &update.Provider, &update.DataType, &update.StartedAt, &completed, &update.Status,
			&update.RecordsUpdated, &message, &update.DateFrom, &update.DateTo, &reason)
		if err != nil {
			slog.ErrorContext(ctx, "scanning update failed", "err", err)

			return nil, fmt.Errorf("scanning update: %w", err)
		}

		update.CompletedAt, update.ErrorMessage, update.Reason = completed.Time, message.String, reason.String
		updates = append(updates, update)
	}

	if err := rows.Err(); err != nil {
		slog.ErrorContext(ctx, "listing updates failed", "err", err)

		return nil, fmt.Errorf("listing updates: %w", err)
	}

	return updates, nil
}

func nullIfEmpty(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
