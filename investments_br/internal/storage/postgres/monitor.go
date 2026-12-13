package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
	"github.com/rthomazel/mcp/pkg/extremes"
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

const (
	// instrumentStateSQL takes $1 the increment, $2 the most levels and $3 the instrument id. The series is every
	// stored price, so the high is the all-time one.
	instrumentStateSQL = `WITH daily_value AS (SELECT date, price AS value FROM prices WHERE instrument_id = $3)` + extremes.Body

	// portfolioDailyCTE is the series of the portfolio monitors: the gross value of the assets, every holding but the
	// liabilities, on each snapshot day. A day on which an asset has no gross value is absent, since its total would be
	// short, and so is the extreme it would make.
	portfolioDailyCTE = `WITH daily_value AS (
    SELECT s.date, SUM(s.gross_value) AS value
    FROM snapshots s JOIN instruments i ON i.id = s.instrument_id
    WHERE i.class <> 'LIABILITY'
    GROUP BY s.date
    HAVING bool_and(s.gross_value IS NOT NULL)
)`

	// portfolioStateSQL takes $1 the increment and $2 the most levels.
	portfolioStateSQL = portfolioDailyCTE + extremes.Body

	// heldInstrumentsSQL lists the marked instruments with a price series held on the latest snapshot date.
	heldInstrumentsSQL = `SELECT DISTINCT s.instrument_id FROM snapshots s
JOIN instruments i ON i.id = s.instrument_id
WHERE s.date = (SELECT MAX(date) FROM snapshots) AND i.valuation_method = 'MARKED'
  AND EXISTS (SELECT 1 FROM prices p WHERE p.instrument_id = s.instrument_id)
ORDER BY s.instrument_id`
)

// GetInstrumentDrawdownState returns the drawdown of the instrument's latest price from its all-time high.
func (s *Store) GetInstrumentDrawdownState(ctx context.Context, instrumentID int, increment decimal.Decimal) (domain.DrawdownState, error) {
	return extremes.ReadDrawdown(ctx, s.db, "instrument "+strconv.Itoa(instrumentID), increment, instrumentStateSQL, instrumentID)
}

// GetPortfolioDrawdownState returns the drawdown of the assets' gross value on the latest complete snapshot day.
func (s *Store) GetPortfolioDrawdownState(ctx context.Context, increment decimal.Decimal) (domain.DrawdownState, error) {
	return extremes.ReadDrawdown(ctx, s.db, "the portfolio", increment, portfolioStateSQL)
}

// GetInstrumentHighState returns the instrument's latest price against its highest earlier one.
func (s *Store) GetInstrumentHighState(ctx context.Context, instrumentID int) (*domain.HighState, error) {
	return extremes.ReadHigh(ctx, s.db, "instrument "+strconv.Itoa(instrumentID), instrumentStateSQL, instrumentID)
}

// GetPortfolioHighState returns the assets' gross value on the latest complete snapshot day against the highest
// earlier one.
func (s *Store) GetPortfolioHighState(ctx context.Context) (*domain.HighState, error) {
	return extremes.ReadHigh(ctx, s.db, "the portfolio", portfolioStateSQL)
}

// GetInstrumentRecoveryState returns the recovery of the instrument's latest price from the low of its decline.
func (s *Store) GetInstrumentRecoveryState(ctx context.Context, instrumentID int, increment decimal.Decimal) (domain.RecoveryState, error) {
	return extremes.ReadRecovery(ctx, s.db, "instrument "+strconv.Itoa(instrumentID), increment, instrumentStateSQL, instrumentID)
}

// GetPortfolioRecoveryState returns the recovery of the assets' gross value on the latest complete snapshot day from
// the low of its decline.
func (s *Store) GetPortfolioRecoveryState(ctx context.Context, increment decimal.Decimal) (domain.RecoveryState, error) {
	return extremes.ReadRecovery(ctx, s.db, "the portfolio", increment, portfolioStateSQL)
}

// ListHeldInstrumentIDs returns the marked instruments with prices that are held on the latest snapshot date.
func (s *Store) ListHeldInstrumentIDs(ctx context.Context) ([]int, error) {
	var ids []int
	if err := s.db.SelectContext(ctx, &ids, heldInstrumentsSQL); err != nil {
		return nil, fmt.Errorf("listing held instruments: %w", err)
	}

	return ids, nil
}

const (
	// marketMovesCTE gives the daily market movement of each marked holding held on two consecutive snapshot dates,
	// the units of the earlier date times the price change, for the dates after $1, the window start. The price of a
	// snapshot is its gross value over its units. Holdings with no units or no gross value are left out.
	marketMovesCTE = `
dates AS (SELECT DISTINCT date FROM snapshots),
steps AS (SELECT date, LAG(date) OVER (ORDER BY date) AS prev FROM dates),
moves AS (
    SELECT cur.instrument_id, prv.units * cur.gross_value / cur.units - prv.gross_value AS movement
    FROM steps
    JOIN snapshots prv ON prv.date = steps.prev AND prv.valuation_method = 'MARKED' AND prv.units > 0 AND prv.gross_value IS NOT NULL
    JOIN snapshots cur ON cur.date = steps.date AND cur.instrument_id = prv.instrument_id
         AND cur.valuation_method = 'MARKED' AND cur.units > 0 AND cur.gross_value IS NOT NULL
    WHERE steps.date > $1::date
)`

	// marketMovementSQL takes $1, the window start, and $2, the threshold in percent. The base is the last
	// snapshot date on or before the start; no row without one. The threshold is compared by cross
	// multiplication so no division rounds it, and never when the base value is zero.
	marketMovementSQL = `WITH ` + marketMovesCTE + `, base AS (
    SELECT date, COALESCE(SUM(gross_value) FILTER (WHERE valuation_method = 'MARKED'), 0) AS value FROM snapshots
    WHERE date = (SELECT MAX(date) FROM snapshots WHERE date <= $1::date) GROUP BY date
), latest AS (
    SELECT date, COALESCE(SUM(gross_value) FILTER (WHERE valuation_method = 'MARKED'), 0) AS value FROM snapshots
    WHERE date = (SELECT MAX(date) FROM snapshots) GROUP BY date
), market AS (
    SELECT COALESCE(SUM(movement), 0) AS total FROM moves
)
SELECT base.date, trim_scale(base.value)::text, latest.date, trim_scale(latest.value)::text,
       trim_scale(market.total)::text,
       trim_scale(latest.value - base.value - market.total)::text,
       trim_scale(market.total / NULLIF(base.value, 0) * 100)::text,
       base.value > 0 AND market.total * 100 >= $2::numeric * base.value,
       base.value > 0 AND market.total * 100 <= -$2::numeric * base.value
FROM base, latest, market`

	// marketContributorsSQL takes $1, the window start, and lists the movement of each instrument, largest first.
	marketContributorsSQL = `WITH ` + marketMovesCTE + `
SELECT i.id, i.name, trim_scale(SUM(moves.movement))::text
FROM moves JOIN instruments i ON i.id = moves.instrument_id
GROUP BY i.id, i.name
ORDER BY SUM(moves.movement) DESC, i.id`
)

// GetMarketMovement returns the market movement over window ending at the latest snapshot date, and the
// instruments that contributed most.
func (s *Store) GetMarketMovement(ctx context.Context, window duration.Duration, threshold decimal.Decimal) (*domain.MarketMovement, error) {
	if threshold.Sign() <= 0 {
		return nil, fmt.Errorf("%w: the threshold %q must be positive", domain.ErrInvalidInput, threshold)
	}

	var latest sql.NullTime
	if err := s.db.GetContext(ctx, &latest, `SELECT MAX(date) FROM snapshots`); err != nil {
		return nil, fmt.Errorf("reading latest snapshot date: %w", err)
	}

	if !latest.Valid {
		return nil, nil //nolint:nilnil // no snapshots
	}

	start := window.Before(latest.Time)

	var (
		movement domain.MarketMovement
		percent  sql.NullString
	)

	err := s.db.QueryRowxContext(ctx, marketMovementSQL, start, string(threshold)).Scan(
		&movement.StartDate, &movement.StartValue, &movement.EndDate, &movement.EndValue,
		&movement.Market, &movement.Trades, &percent, &movement.AtLeastUp, &movement.AtLeastDown)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // no snapshot on or before the window start
	}

	if err != nil {
		return nil, fmt.Errorf("reading market movement: %w", err)
	}

	movement.MarketPercent = decimalPtr(percent)

	if err := s.addContributors(ctx, start, &movement); err != nil {
		return nil, err
	}

	return &movement, nil
}

func (s *Store) addContributors(ctx context.Context, start decimal.Date, movement *domain.MarketMovement) error {
	var all []domain.Contributor

	rows, err := s.db.QueryxContext(ctx, marketContributorsSQL, start)
	if err != nil {
		return fmt.Errorf("reading market movement contributors: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var contributor domain.Contributor
		if err := rows.Scan(&contributor.InstrumentID, &contributor.Name, &contributor.Movement); err != nil {
			return fmt.Errorf("scanning contributor: %w", err)
		}

		all = append(all, contributor)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("reading market movement contributors: %w", err)
	}

	movement.Gainers, movement.Losers = []domain.Contributor{}, []domain.Contributor{}

	for _, contributor := range all {
		if contributor.Movement.Sign() > 0 && len(movement.Gainers) < domain.MaxContributors {
			movement.Gainers = append(movement.Gainers, contributor)
		}
	}

	for i := len(all) - 1; i >= 0; i-- {
		if all[i].Movement.Sign() < 0 && len(movement.Losers) < domain.MaxContributors {
			movement.Losers = append(movement.Losers, all[i])
		}
	}

	return nil
}

// priceOnOrBeforeSQL takes $1 the instrument id and $2 the date: the instrument's last price on or before it.
const priceOnOrBeforeSQL = `SELECT date, trim_scale(price)::text FROM prices WHERE instrument_id = $1 AND date <= $2::date ORDER BY date DESC LIMIT 1`

// priceAt is an instrument's last price on or before a date, with its date; ok is false when there is none.
func (s *Store) priceAt(ctx context.Context, instrumentID int, date decimal.Date) (decimal.Date, decimal.Decimal, bool, error) {
	var (
		found decimal.Date
		price decimal.Decimal
	)

	err := s.db.QueryRowxContext(ctx, priceOnOrBeforeSQL, instrumentID, date).Scan(&found, &price)
	if errors.Is(err, sql.ErrNoRows) {
		return found, price, false, nil
	}

	if err != nil {
		return found, price, false, fmt.Errorf("reading price of instrument %d: %w", instrumentID, err)
	}

	return found, price, true, nil
}

// GetPerformance returns the instrument's price return over window against its benchmark's over the same dates.
func (s *Store) GetPerformance(ctx context.Context, instrumentID int, benchmark domain.Benchmark, window duration.Duration,
	threshold decimal.Decimal,
) (*domain.Performance, error) {
	if threshold.Sign() <= 0 {
		return nil, fmt.Errorf("%w: the threshold %q must be positive", domain.ErrInvalidInput, threshold)
	}

	latest, closePrice, ok, err := s.priceAt(ctx, instrumentID, time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC))
	if err != nil || !ok {
		return nil, err
	}

	start, startPrice, ok, err := s.priceAt(ctx, instrumentID, window.Before(latest))
	if err != nil || !ok {
		return nil, err
	}

	own, err := domain.PercentChange(startPrice, closePrice)
	if err != nil {
		return nil, fmt.Errorf("working out the return of instrument %d: %w", instrumentID, err)
	}

	other, ok, err := s.benchmarkReturn(ctx, benchmark, start, latest)
	if err != nil || !ok {
		return nil, err
	}

	performance, err := domain.NewPerformance(own, other, threshold)
	if err != nil {
		return nil, fmt.Errorf("working out the spread of instrument %d: %w", instrumentID, err)
	}

	performance.Date, performance.StartDate, performance.Close = latest, start, closePrice

	return &performance, nil
}

// benchmarkReturn is the benchmark's return in percent from the start date to the end date; ok is false when a
// benchmark instrument has no price on or before the start.
func (s *Store) benchmarkReturn(ctx context.Context, benchmark domain.Benchmark, start, end decimal.Date) (decimal.Decimal, bool, error) {
	if benchmark.Index == "" {
		var exists bool
		if err := s.db.GetContext(ctx, &exists, `SELECT EXISTS (SELECT 1 FROM instruments WHERE id = $1)`, benchmark.InstrumentID); err != nil {
			return "", false, fmt.Errorf("checking instrument %d: %w", benchmark.InstrumentID, err)
		}

		if !exists {
			return "", false, fmt.Errorf("%w: id %d", domain.ErrInstrumentNotFound, benchmark.InstrumentID)
		}

		_, from, okFrom, err := s.priceAt(ctx, benchmark.InstrumentID, start)
		if err != nil || !okFrom {
			return "", false, err
		}

		_, to, okTo, err := s.priceAt(ctx, benchmark.InstrumentID, end)
		if err != nil || !okTo {
			return "", false, err
		}

		change, err := domain.PercentChange(from, to)

		return change, err == nil, err
	}

	if err := s.EnsureCalendar(ctx, start, end); err != nil {
		return "", false, err
	}

	curve, err := s.loadCurve(ctx, benchmark.Index, "100", start, end)
	if err != nil {
		return "", false, err
	}

	growth, gaps, err := curve.Growth("0", start, end)
	if err != nil {
		return "", false, fmt.Errorf("working out the growth of %s: %w", benchmark.Index, err)
	}

	if gaps > 0 {
		return "", false, fmt.Errorf("%w: %d missing for %s", domain.ErrMissingRates, gaps, benchmark.Index)
	}

	change, err := domain.GrowthPercent(growth)

	return change, err == nil, err
}
