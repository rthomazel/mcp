package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
)

// priceTargetSQL takes $1 the instrument id and $2 the target price. The row is the instrument's latest price, and
// reached is the target within its low to high range, ends included; a day with no range counts as its price alone.
const priceTargetSQL = `SELECT date, trim_scale(COALESCE(low, price))::text, trim_scale(COALESCE(high, price))::text,
       trim_scale(price)::text,
       COALESCE(low, price) <= $2::numeric AND $2::numeric <= COALESCE(high, price)
FROM prices WHERE instrument_id = $1 ORDER BY date DESC LIMIT 1`

// GetPriceTarget returns the instrument's range on its latest price date and whether it holds the price.
func (s *Store) GetPriceTarget(ctx context.Context, instrumentID int, price decimal.Decimal) (*domain.PriceTarget, error) {
	if price.Sign() <= 0 {
		return nil, fmt.Errorf("%w: the price %q must be positive", domain.ErrInvalidInput, price)
	}

	var result domain.PriceTarget

	err := s.db.QueryRowxContext(ctx, priceTargetSQL, instrumentID, string(price)).Scan(
		&result.Date, &result.Low, &result.High, &result.Close, &result.Reached)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // no price stored
	}

	if err != nil {
		return nil, fmt.Errorf("reading price range of instrument %d: %w", instrumentID, err)
	}

	return &result, nil
}

// priceVolatilitySQL takes $1 the instrument id, $2 and $3 the window as months and days, $4 and $5 the look-back
// the same way, and $6 the threshold. A move is the price change from the last price date on or before the date
// counted back by the window. The judged move is the latest price date's; the baseline is the moves strictly after
// the look-back start and before the latest date. The threshold is compared as the move against the threshold times
// the volatility, so no division rounds it.
const priceVolatilitySQL = `WITH px AS (
    SELECT date, price AS close FROM prices WHERE instrument_id = $1
), latest AS (
    SELECT MAX(date) AS date FROM px
), moves AS (
    SELECT t.date, b.date AS start_date, t.close AS close, (t.close - b.close) / NULLIF(b.close, 0) * 100 AS move
    FROM px t
    JOIN LATERAL (
        SELECT date, close FROM px
        WHERE date <= (t.date - make_interval(months => $2::int, days => $3::int))::date
        ORDER BY date DESC LIMIT 1
    ) b ON true
), judged AS (
    SELECT m.* FROM moves m JOIN latest ON m.date = latest.date
), baseline AS (
    SELECT COUNT(m.move) AS moves, STDDEV_SAMP(m.move) AS volatility
    FROM moves m, latest
    WHERE m.date < latest.date AND m.date > (latest.date - make_interval(months => $4::int, days => $5::int))::date
)
SELECT judged.date, judged.start_date, trim_scale(judged.move)::text, baseline.moves,
       trim_scale(NULLIF(baseline.volatility, 0))::text,
       trim_scale(judged.move / NULLIF(baseline.volatility, 0))::text,
       COALESCE(baseline.volatility > 0 AND judged.move >= $6::numeric * baseline.volatility, false),
       COALESCE(baseline.volatility > 0 AND judged.move <= -$6::numeric * baseline.volatility, false),
       trim_scale(judged.close)::text
FROM judged, baseline`

// GetPriceVolatility returns the instrument's move over window on its latest price date against its volatility.
func (s *Store) GetPriceVolatility(ctx context.Context, instrumentID int, window, lookback duration.Duration,
	threshold decimal.Decimal,
) (*domain.PriceVolatility, error) {
	if threshold.Sign() <= 0 {
		return nil, fmt.Errorf("%w: the threshold %q must be positive", domain.ErrInvalidInput, threshold)
	}

	var (
		result     domain.PriceVolatility
		volatility sql.NullString
		variation  sql.NullString
	)

	err := s.db.QueryRowxContext(ctx, priceVolatilitySQL, instrumentID, window.Months, window.Days, lookback.Months,
		lookback.Days, string(threshold)).Scan(&result.Date, &result.StartDate, &result.MovePercent, &result.Moves,
		&volatility, &variation, &result.AtLeastUp, &result.AtLeastDown, &result.Close)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // no price, or none before the window start
	}

	if err != nil {
		return nil, fmt.Errorf("reading price volatility of instrument %d: %w", instrumentID, err)
	}

	result.VolatilityPercent, result.Variation = decimalPtr(volatility), decimalPtr(variation)

	return &result, nil
}

// decimalPtr is the decimal of a nullable column, nil for null.
func decimalPtr(value sql.NullString) *decimal.Decimal {
	if !value.Valid {
		return nil
	}

	d := decimal.Decimal(value.String)

	return &d
}
