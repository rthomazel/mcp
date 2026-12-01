package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/pgdb"
)

const (
	calendarYearSQL       = `SELECT EXISTS (SELECT 1 FROM calendar_years WHERE year = $1)`
	insertBusinessDaySQL  = `INSERT INTO business_days (date) VALUES ($1) ON CONFLICT DO NOTHING`
	insertCalendarYearSQL = `INSERT INTO calendar_years (year) VALUES ($1) ON CONFLICT DO NOTHING`
)

// EnsureCalendar stores the business days of every year from the first date's year to the last
// date's year that is not stored yet.
func (s *Store) EnsureCalendar(ctx context.Context, from, to decimal.Date) error {
	for year := from.Year(); year <= to.Year(); year++ {
		if err := s.ensureYear(ctx, year); err != nil {
			return err
		}
	}

	return nil
}

func (s *Store) ensureYear(ctx context.Context, year int) error {
	var stored bool
	if err := s.db.QueryRowContext(ctx, calendarYearSQL, year).Scan(&stored); err != nil {
		return fmt.Errorf("reading calendar year %d: %w", year, err)
	}

	if stored {
		return nil
	}

	err := pgdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		for _, day := range domain.BusinessDays(year) {
			if _, err := tx.ExecContext(ctx, insertBusinessDaySQL, day); err != nil {
				return err
			}
		}

		_, err := tx.ExecContext(ctx, insertCalendarYearSQL, year)

		return err
	})
	if err != nil {
		return fmt.Errorf("storing calendar year %d: %w", year, err)
	}

	return nil
}
