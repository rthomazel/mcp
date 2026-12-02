package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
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
