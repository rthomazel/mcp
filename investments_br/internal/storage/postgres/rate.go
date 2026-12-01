package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/pgdb"
)

const (
	upsertRateSQL = `
INSERT INTO index_rates (index_name, date, value) VALUES ($1, $2, $3::numeric)
ON CONFLICT (index_name, date) DO UPDATE SET value = EXCLUDED.value
WHERE index_rates.value IS DISTINCT FROM EXCLUDED.value`

	listRatesSQL = `
SELECT index_name, date, value
FROM index_rates
WHERE ($1 = '' OR index_name = $1)
  AND ($2::date IS NULL OR date >= $2)
  AND ($3::date IS NULL OR date <= $3)
ORDER BY date DESC, index_name
LIMIT $4`

	latestRateDateSQL = `SELECT max(date) FROM index_rates WHERE index_name = $1`

	// missingDailySQL lists the business days in the range with no rate, and unexpectedDailySQL the
	// rates dated on days that are not business days.
	missingDailySQL = `
SELECT b.date FROM business_days b
WHERE b.date BETWEEN $2 AND $3
  AND NOT EXISTS (SELECT 1 FROM index_rates r WHERE r.index_name = $1 AND r.date = b.date)
ORDER BY b.date`

	unexpectedDailySQL = `
SELECT r.date FROM index_rates r
WHERE r.index_name = $1 AND r.date BETWEEN $2 AND $3
  AND NOT EXISTS (SELECT 1 FROM business_days b WHERE b.date = r.date)
ORDER BY r.date`

	missingMonthlySQL = `
SELECT m::date FROM generate_series(date_trunc('month', $2::date), date_trunc('month', $3::date), interval '1 month') m
WHERE NOT EXISTS (SELECT 1 FROM index_rates r WHERE r.index_name = $1 AND r.date = m::date)
ORDER BY m`
)

// UpsertRates validates and stores rates, replacing the ones for the same index and date, and
// returns how many rows were inserted or changed.
func (s *Store) UpsertRates(ctx context.Context, rates []domain.Rate) (int, error) {
	normalized := make([]domain.Rate, len(rates))

	for index, rate := range rates {
		normalized[index] = rate.Normalize()
		if err := normalized[index].Validate(); err != nil {
			return 0, err
		}
	}

	changed := 0

	err := pgdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		for _, rate := range normalized {
			result, err := tx.ExecContext(ctx, upsertRateSQL, rate.IndexName, rate.Date, rate.Value)
			if err != nil {
				return err
			}

			affected, err := result.RowsAffected()
			if err != nil {
				return err
			}

			changed += int(affected)
		}

		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("storing rates: %w", err)
	}

	return changed, nil
}

// ListRates returns rates matching filter, newest first.
func (s *Store) ListRates(ctx context.Context, filter domain.RateFilter) ([]domain.Rate, error) {
	filter, err := filter.Normalize()
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryxContext(ctx, listRatesSQL, filter.IndexName, filter.From, filter.To, filter.Limit)
	if err != nil {
		return nil, fmt.Errorf("listing rates: %w", err)
	}
	defer func() { _ = rows.Close() }()

	rates := []domain.Rate{}

	for rows.Next() {
		var rate domain.Rate
		if err := rows.Scan(&rate.IndexName, &rate.Date, &rate.Value); err != nil {
			return nil, fmt.Errorf("scanning rate: %w", err)
		}

		rates = append(rates, rate)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing rates: %w", err)
	}

	return rates, nil
}

// LatestRateDate returns the date of the newest stored rate of index, nil when there is none.
func (s *Store) LatestRateDate(ctx context.Context, index string) (*decimal.Date, error) {
	var latest sql.NullTime

	if err := s.db.QueryRowContext(ctx, latestRateDateSQL, index).Scan(&latest); err != nil {
		return nil, fmt.Errorf("reading latest rate date: %w", err)
	}

	if !latest.Valid {
		return nil, nil //nolint:nilnil // nil date means no rate yet
	}

	return &latest.Time, nil
}

// RateGaps compares the stored rates of index in the range with the calendar.
func (s *Store) RateGaps(ctx context.Context, index string, from, to decimal.Date) (domain.RateGaps, error) {
	gaps := domain.RateGaps{IndexName: index, From: from, To: to}

	filter, err := domain.RateFilter{IndexName: index}.Normalize()
	if err != nil {
		return gaps, err
	}

	if filter.IndexName == "" {
		return gaps, fmt.Errorf("%w: an index is required", domain.ErrInvalidInput)
	}

	if from.After(to) {
		return gaps, fmt.Errorf("%w: from is after to", domain.ErrInvalidInput)
	}

	gaps.IndexName = filter.IndexName

	if !domain.IsDailyIndex(gaps.IndexName) {
		gaps.Missing, err = s.dates(ctx, missingMonthlySQL, gaps.IndexName, from, to)

		return gaps, err
	}

	if err := s.EnsureCalendar(ctx, from, to); err != nil {
		return gaps, err
	}

	if gaps.Missing, err = s.dates(ctx, missingDailySQL, gaps.IndexName, from, to); err != nil {
		return gaps, err
	}

	gaps.Unexpected, err = s.dates(ctx, unexpectedDailySQL, gaps.IndexName, from, to)

	return gaps, err
}

func (s *Store) dates(ctx context.Context, query, index string, from, to time.Time) ([]decimal.Date, error) {
	rows, err := s.db.QueryxContext(ctx, query, index, from, to)
	if err != nil {
		return nil, fmt.Errorf("reading rate gaps: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var dates []decimal.Date

	for rows.Next() {
		var date time.Time
		if err := rows.Scan(&date); err != nil {
			return nil, fmt.Errorf("scanning rate gap: %w", err)
		}

		dates = append(dates, date)
	}

	return dates, rows.Err()
}
