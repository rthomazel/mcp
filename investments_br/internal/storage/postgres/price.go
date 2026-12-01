package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/pgdb"
)

const (
	upsertPriceSQL = `
INSERT INTO prices (instrument_id, date, price, high, low, volume, carried_forward)
VALUES ($1, $2, $3::numeric, NULLIF($4, '')::numeric, NULLIF($5, '')::numeric, $6, $7)
ON CONFLICT (instrument_id, date) DO UPDATE
SET price = EXCLUDED.price, high = EXCLUDED.high, low = EXCLUDED.low,
    volume = EXCLUDED.volume, carried_forward = EXCLUDED.carried_forward
WHERE (prices.price, prices.high, prices.low, prices.volume, prices.carried_forward)
      IS DISTINCT FROM (EXCLUDED.price, EXCLUDED.high, EXCLUDED.low, EXCLUDED.volume, EXCLUDED.carried_forward)`

	priceColumns = `instrument_id, date, price::text, COALESCE(high::text, ''), COALESCE(low::text, ''), volume, carried_forward`

	listPricesSQL = `
SELECT ` + priceColumns + `
FROM prices
WHERE ($1 = 0 OR instrument_id = $1)
  AND ($2::date IS NULL OR date >= $2)
  AND ($3::date IS NULL OR date <= $3)
ORDER BY date DESC, instrument_id
LIMIT $4`

	latestPriceSQL = `SELECT ` + priceColumns + ` FROM prices WHERE instrument_id = $1 ORDER BY date DESC LIMIT 1`

	instrumentMethodSQL = `SELECT valuation_method FROM instruments WHERE id = $1`

	// pricedSQL lists the marked instruments that have a lot and a key to look a price up by, with
	// the date of their first lot.
	pricedSQL = `
SELECT i.id, i.name, COALESCE(i.ticker, ''), COALESCE(i.cnpj, ''), COALESCE(i.subclass, ''), min(o.effective_date)
FROM instruments i
JOIN lots l ON l.instrument_id = i.id
JOIN transactions o ON o.id = l.opening_transaction_id
WHERE i.valuation_method = 'MARKED' AND (i.ticker IS NOT NULL OR i.cnpj IS NOT NULL)
GROUP BY i.id
ORDER BY i.id`
)

// UpsertPrices validates and stores prices, replacing the ones for the same instrument and date, and
// returns how many rows were inserted or changed.
func (s *Store) UpsertPrices(ctx context.Context, prices []domain.Price) (int, error) {
	normalized := make([]domain.Price, len(prices))

	for index, price := range prices {
		normalized[index] = price.Normalize()
		if err := normalized[index].Validate(); err != nil {
			return 0, err
		}
	}

	changed := 0

	err := pgdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		checked := map[int]bool{}

		for _, price := range normalized {
			if !checked[price.InstrumentID] {
				if err := requireMarked(ctx, tx, price.InstrumentID); err != nil {
					return err
				}

				checked[price.InstrumentID] = true
			}

			result, err := tx.ExecContext(ctx, upsertPriceSQL, price.InstrumentID, price.Date, price.Price,
				price.High, price.Low, price.Volume, price.CarriedForward)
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
		if errors.Is(err, domain.ErrInstrumentNotFound) || errors.Is(err, domain.ErrInvalidInput) {
			return 0, err
		}

		return 0, fmt.Errorf("storing prices: %w", err)
	}

	return changed, nil
}

// requireMarked checks the instrument exists and takes its value from prices.
func requireMarked(ctx context.Context, tx *sqlx.Tx, instrumentID int) error {
	var method string

	err := tx.QueryRowContext(ctx, instrumentMethodSQL, instrumentID).Scan(&method)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: id %d", domain.ErrInstrumentNotFound, instrumentID)
	case err != nil:
		return err
	case method != domain.MethodMarked:
		return fmt.Errorf("%w: instrument %d takes its value from %s, not from prices", domain.ErrInvalidInput, instrumentID, method)
	}

	return nil
}

// ListPrices returns prices matching filter, newest first.
func (s *Store) ListPrices(ctx context.Context, filter domain.PriceFilter) ([]domain.Price, error) {
	filter, err := filter.Normalize()
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryxContext(ctx, listPricesSQL, filter.InstrumentID, filter.From, filter.To, filter.Limit)
	if err != nil {
		return nil, fmt.Errorf("listing prices: %w", err)
	}
	defer func() { _ = rows.Close() }()

	prices := []domain.Price{}

	for rows.Next() {
		price, err := scanPrice(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning price: %w", err)
		}

		prices = append(prices, price)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing prices: %w", err)
	}

	return prices, nil
}

// LatestPrice returns the newest stored price of the instrument, nil when there is none.
func (s *Store) LatestPrice(ctx context.Context, instrumentID int) (*domain.Price, error) {
	price, err := scanPrice(s.db.QueryRowxContext(ctx, latestPriceSQL, instrumentID))

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil //nolint:nilnil // nil means no price yet
	case err != nil:
		return nil, fmt.Errorf("reading latest price: %w", err)
	}

	return &price, nil
}

// PricedInstruments returns the instruments the price job loads, ordered by id.
func (s *Store) PricedInstruments(ctx context.Context) ([]domain.PricedInstrument, error) {
	rows, err := s.db.QueryxContext(ctx, pricedSQL)
	if err != nil {
		return nil, fmt.Errorf("listing priced instruments: %w", err)
	}
	defer func() { _ = rows.Close() }()

	instruments := []domain.PricedInstrument{}

	for rows.Next() {
		var (
			instrument domain.PricedInstrument
			first      decimal.Date
		)

		if err := rows.Scan(&instrument.ID, &instrument.Name, &instrument.Ticker, &instrument.CNPJ,
			&instrument.Subclass, &first); err != nil {
			return nil, fmt.Errorf("scanning priced instrument: %w", err)
		}

		instrument.FirstHeld = first
		instruments = append(instruments, instrument)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing priced instruments: %w", err)
	}

	return instruments, nil
}

func scanPrice(row scanner) (domain.Price, error) {
	var (
		price  domain.Price
		volume sql.NullInt64
	)

	if err := row.Scan(&price.InstrumentID, &price.Date, &price.Price, &price.High, &price.Low, &volume,
		&price.CarriedForward); err != nil {
		return price, err //nolint:wrapcheck // callers wrap, and test for sql.ErrNoRows
	}

	if volume.Valid {
		price.Volume = &volume.Int64
	}

	return price, nil
}
