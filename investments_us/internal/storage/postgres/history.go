package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
	"github.com/rthomazel/mcp/pkg/duration"
)

// maxDrawdownLevels is the most levels one drawdown state reports.
const maxDrawdownLevels = 100

const (
	historyBoundsSQL = `
SELECT MIN(date), MAX(date) FROM (SELECT date FROM snapshots UNION SELECT date FROM cash_snapshots) dates`

	// seriesRowsSQL is one row per snapshot or cash snapshot date. A cash-only date has securities value
	// zero; equity needs a cash snapshot. The stocks value is the securities value without crypto.
	seriesRowsSQL = `
    SELECT d.date, COALESCE(s.total, 0) AS securities, COALESCE(s.stocks, 0) AS stocks, c.balance_usd AS cash,
           CASE WHEN c.balance_usd IS NULL THEN NULL ELSE COALESCE(s.total, 0) + c.balance_usd END AS equity,
           CASE WHEN c.balance_usd IS NULL THEN NULL ELSE COALESCE(s.stocks, 0) + c.balance_usd END AS stocks_equity
    FROM (SELECT date FROM snapshots UNION SELECT date FROM cash_snapshots) d
    LEFT JOIN (
        SELECT sn.date, SUM(sn.market_value_usd) AS total,
               COALESCE(SUM(sn.market_value_usd) FILTER (WHERE i.instrument_type <> 'CRYPTO'), 0) AS stocks
        FROM snapshots sn JOIN instruments i ON i.id = sn.instrument_id GROUP BY sn.date
    ) s ON s.date = d.date
    LEFT JOIN cash_snapshots c ON c.date = d.date`

	// dailySeriesSQL is the daily series the history reads, crypto included in securities and equity.
	dailySeriesSQL = `
daily AS (` + seriesRowsSQL + `
)`

	// stocksSeriesSQL is the same relation with securities and equity holding the stocks values, so the
	// queries over the portfolio as a whole, which leave crypto out, use it in place of dailySeriesSQL.
	stocksSeriesSQL = `
daily AS (
    SELECT date, stocks AS securities, cash, stocks_equity AS equity FROM (` + seriesRowsSQL + `
    ) series
)`

	cryptoInRangeSQL = `
SELECT EXISTS (
    SELECT 1 FROM snapshots s JOIN instruments i ON i.id = s.instrument_id
    WHERE i.instrument_type = 'CRYPTO' AND s.date BETWEEN $1::date AND $2::date
)`

	// The window number is the whole days from the range start over the window; the newest date of each window is kept.
	historyPointsSQL = `WITH ` + dailySeriesSQL + `, windowed AS (
    SELECT *, row_number() OVER (PARTITION BY (date - $1::date) / $3::int ORDER BY date DESC) AS rank
    FROM daily
    WHERE date BETWEEN $1::date AND $2::date
)
SELECT date, securities::text, cash::text, equity::text, stocks::text, stocks_equity::text
FROM windowed
WHERE rank = 1
ORDER BY date
LIMIT $4`

	// seriesSummarySQL takes %[1]s, the value column. $1 is the range start, $2 the range end.
	// The largest fall is the deepest percent below the running peak, earliest trough first.
	seriesSummarySQL = `WITH ` + dailySeriesSQL + `, series AS (
    SELECT date, %[1]s AS value FROM daily WHERE %[1]s IS NOT NULL
), in_range AS (
    SELECT date, value FROM series WHERE date BETWEEN $1::date AND $2::date
), latest AS (
    SELECT date, value FROM in_range ORDER BY date DESC LIMIT 1
), high AS (
    SELECT date, value FROM series WHERE date <= $2::date ORDER BY value DESC, date LIMIT 1
), baseline AS (
    SELECT date, value FROM (
        (SELECT date, value, 0 AS pri FROM series WHERE date <= $1::date ORDER BY date DESC LIMIT 1)
        UNION ALL
        (SELECT date, value, 1 AS pri FROM in_range ORDER BY date LIMIT 1)
    ) candidates ORDER BY pri LIMIT 1
), range_high AS (
    SELECT date, value FROM in_range ORDER BY value DESC, date LIMIT 1
), range_low AS (
    SELECT date, value FROM in_range ORDER BY value, date LIMIT 1
), running AS (
    SELECT date, value, MAX(value) OVER (ORDER BY date) AS peak_value FROM in_range
), falls AS (
    SELECT r.date AS trough_date, r.value AS trough_value, r.peak_value,
           (SELECT MIN(i.date) FROM in_range i WHERE i.value = r.peak_value AND i.date <= r.date) AS peak_date,
           r.value - r.peak_value AS fall,
           COALESCE((r.value - r.peak_value) / NULLIF(r.peak_value, 0) * 100, 0) AS fall_percent
    FROM running r
), worst AS (
    SELECT * FROM falls ORDER BY fall_percent, trough_date LIMIT 1
)
SELECT latest.date, trim_scale(latest.value)::text,
       high.date, trim_scale(high.value)::text,
       trim_scale(latest.value - high.value)::text,
       trim_scale(COALESCE((latest.value - high.value) / NULLIF(high.value, 0) * 100, 0))::text,
       baseline.date, trim_scale(baseline.value)::text,
       trim_scale(latest.value - baseline.value)::text,
       trim_scale((latest.value - baseline.value) / NULLIF(baseline.value, 0) * 100)::text,
       range_high.date, trim_scale(range_high.value)::text,
       range_low.date, trim_scale(range_low.value)::text,
       worst.peak_date, trim_scale(worst.peak_value)::text, worst.trough_date, trim_scale(worst.trough_value)::text,
       trim_scale(worst.fall)::text, trim_scale(worst.fall_percent)::text,
       worst.fall = 0 OR EXISTS (SELECT 1 FROM in_range i WHERE i.date > worst.trough_date AND i.value >= worst.peak_value)
FROM latest, high, baseline, range_high, range_low, worst`

	// drawdownStateSQL takes $1, the increment, and $2, the most levels. A row is shallower than a
	// level when its drawdown is above it, compared by cross multiplication so no division rounds it.
	// The crossing is the first date after the latest shallower one; a zero peak is shallower than every level.
	drawdownStateSQL = `WITH ` + stocksSeriesSQL + drawdownStateBody

	// drawdownStateBody continues a query that defined daily(date, securities).
	drawdownStateBody = `, running AS (
    SELECT date, securities AS value, MAX(securities) OVER (ORDER BY date) AS peak FROM daily
), latest AS (
    SELECT * FROM running ORDER BY date DESC LIMIT 1
), high AS (
    SELECT MIN(r.date) AS date FROM running r, latest WHERE r.value = latest.peak
), depth AS (
    SELECT latest.*,
           CASE WHEN latest.peak > 0 THEN floor((latest.peak - latest.value) * 100 / (latest.peak * $1::numeric)) ELSE 0 END AS levels
    FROM latest
)
SELECT depth.date, trim_scale(depth.value)::text,
       trim_scale(COALESCE((depth.value - depth.peak) / NULLIF(depth.peak, 0) * 100, 0))::text,
       high.date, trim_scale(depth.peak)::text,
       lv.level, lv.crossed_on
FROM depth CROSS JOIN high
LEFT JOIN LATERAL (
    SELECT k, trim_scale(-k * $1::numeric)::text AS level,
           (SELECT MIN(r.date) FROM running r WHERE r.date > (
               SELECT MAX(s.date) FROM running s
               WHERE s.peak = 0 OR (s.value - s.peak) * 100 > -k * $1::numeric * s.peak)) AS crossed_on
    FROM generate_series(1, LEAST(depth.levels, $2::numeric)::int) AS k
) lv ON true
ORDER BY lv.k`

	// highStateSQL compares the latest securities value with the highest earlier one, the earliest date winning a tie.
	highStateSQL = `WITH ` + stocksSeriesSQL + highStateBody

	// highStateBody continues a query that defined daily(date, securities).
	highStateBody = `, latest AS (
    SELECT date, securities AS value FROM daily ORDER BY date DESC LIMIT 1
), previous AS (
    SELECT d.date, d.securities AS value FROM daily d, latest WHERE d.date < latest.date ORDER BY d.securities DESC, d.date LIMIT 1
)
SELECT latest.date, trim_scale(latest.value)::text,
       previous.date, trim_scale(previous.value)::text,
       COALESCE(latest.value > previous.value, false),
       trim_scale(latest.value - previous.value)::text,
       trim_scale((latest.value - previous.value) / NULLIF(previous.value, 0) * 100)::text
FROM latest LEFT JOIN previous ON true`

	// marketMovesCTE gives the daily market movement of each instrument held on two consecutive snapshot
	// dates, the shares of the earlier date times the price change, for the dates after $1, the window start.
	marketMovesCTE = `
dates AS (SELECT DISTINCT date FROM snapshots),
steps AS (SELECT date, LAG(date) OVER (ORDER BY date) AS prev FROM dates),
moves AS (
    SELECT cur.instrument_id, prv.quantity * (cur.close_price - prv.close_price) AS movement
    FROM steps
    JOIN snapshots prv ON prv.date = steps.prev
    JOIN snapshots cur ON cur.date = steps.date AND cur.instrument_id = prv.instrument_id
    JOIN instruments i ON i.id = cur.instrument_id AND i.instrument_type <> 'CRYPTO'
    WHERE steps.date > $1::date
)`

	// marketMovementSQL takes $1, the window start, and $2, the threshold in percent. The base is the last
	// snapshot date on or before the start; no row without one. The threshold is compared by cross
	// multiplication so no division rounds it, and never when the base value is zero.
	marketMovementSQL = `WITH ` + stocksSeriesSQL + `, ` + marketMovesCTE + `, base AS (
    SELECT date, securities AS value FROM daily
    WHERE date = (SELECT MAX(date) FROM snapshots WHERE date <= $1::date)
), latest AS (
    SELECT date, securities AS value FROM daily
    WHERE date = (SELECT MAX(date) FROM snapshots)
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
SELECT i.symbol, trim_scale(SUM(moves.movement))::text
FROM moves JOIN instruments i ON i.id = moves.instrument_id
GROUP BY i.symbol
ORDER BY SUM(moves.movement) DESC, i.symbol`

	netContributionsSQL = `
SELECT COALESCE(SUM(amount), 0)::text FROM cash_transactions
WHERE kind IN ('DEPOSIT', 'WITHDRAWAL') AND effective_date > $1::date AND effective_date <= $2::date`
)

// GetValueHistory returns the securities value and account equity series over
// a range with summary measures. Changes in value, not returns.
func (s *Store) GetValueHistory(ctx context.Context, filter domain.HistoryFilter) (domain.ValueHistory, error) {
	filter, err := filter.Normalize()
	if err != nil {
		return domain.ValueHistory{}, err
	}

	history := domain.ValueHistory{WindowDays: filter.WindowDays, Points: []domain.ValuePoint{}}

	var earliest, latest sql.NullTime
	if err := s.db.QueryRowxContext(ctx, historyBoundsSQL).Scan(&earliest, &latest); err != nil {
		return domain.ValueHistory{}, fmt.Errorf("reading history bounds: %w", err)
	}

	if !earliest.Valid {
		return history, nil
	}

	history.From, history.To = earliest.Time, latest.Time
	if filter.From != nil {
		history.From = *filter.From
	}

	if filter.To != nil {
		history.To = *filter.To
	}

	if history.Points, err = s.historyPoints(ctx, history); err != nil {
		return domain.ValueHistory{}, err
	}

	if len(history.Points) == 0 {
		return history, nil
	}

	if history.Securities, err = s.seriesSummary(ctx, "securities", history.From, history.To); err != nil {
		return domain.ValueHistory{}, err
	}

	if history.Equity, err = s.seriesSummary(ctx, "equity", history.From, history.To); err != nil {
		return domain.ValueHistory{}, err
	}

	if history.Equity != nil {
		var contributions domain.Decimal

		err := s.db.GetContext(ctx, &contributions, netContributionsSQL, history.Equity.Baseline.Date, history.Equity.Latest.Date)
		if err != nil {
			return domain.ValueHistory{}, fmt.Errorf("summing net contributions: %w", err)
		}

		history.NetContributionsUSD = &contributions
	}

	return s.addStocksSplit(ctx, history)
}

// addStocksSplit adds the stocks summaries when the range holds crypto, and clears the stocks figures of
// the points otherwise, since they would repeat the totals.
func (s *Store) addStocksSplit(ctx context.Context, history domain.ValueHistory) (domain.ValueHistory, error) {
	var hasCrypto bool
	if err := s.db.GetContext(ctx, &hasCrypto, cryptoInRangeSQL, history.From, history.To); err != nil {
		return domain.ValueHistory{}, fmt.Errorf("checking the range for crypto: %w", err)
	}

	if !hasCrypto {
		for i := range history.Points {
			history.Points[i].StocksValueUSD, history.Points[i].StocksEquityUSD = nil, nil
		}

		return history, nil
	}

	var err error
	if history.Stocks, err = s.seriesSummary(ctx, "stocks", history.From, history.To); err != nil {
		return domain.ValueHistory{}, err
	}

	if history.Equity != nil {
		if history.StocksEquity, err = s.seriesSummary(ctx, "stocks_equity", history.From, history.To); err != nil {
			return domain.ValueHistory{}, err
		}
	}

	return history, nil
}

func (s *Store) historyPoints(ctx context.Context, history domain.ValueHistory) ([]domain.ValuePoint, error) {
	rows, err := s.db.QueryxContext(ctx, historyPointsSQL, history.From, history.To, history.WindowDays, s.maxHistoryPoints+1)
	if err != nil {
		return nil, fmt.Errorf("reading value history: %w", err)
	}
	defer func() { _ = rows.Close() }()

	points := []domain.ValuePoint{}

	for rows.Next() {
		var (
			point                              domain.ValuePoint
			cash, equity, stocks, stocksEquity sql.NullString
		)

		if err := rows.Scan(&point.Date, &point.SecuritiesValueUSD, &cash, &equity, &stocks, &stocksEquity); err != nil {
			return nil, fmt.Errorf("scanning value point: %w", err)
		}

		point.CashUSD, point.AccountEquityUSD = decimalPtr(cash), decimalPtr(equity)
		point.StocksValueUSD, point.StocksEquityUSD = decimalPtr(stocks), decimalPtr(stocksEquity)
		points = append(points, point)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading value history: %w", err)
	}

	if len(points) > s.maxHistoryPoints {
		return nil, fmt.Errorf("%w: the series has more than %d points, use a larger window_days or a narrower range",
			domain.ErrInvalidInput, s.maxHistoryPoints)
	}

	return points, nil
}

// seriesSummary computes the measures over a daily series column, nil when the range has no value.
func (s *Store) seriesSummary(ctx context.Context, column string, from, to domain.Date) (*domain.SeriesSummary, error) {
	var (
		summary       domain.SeriesSummary
		changePercent sql.NullString
		latestDate    sql.NullTime
	)

	err := s.db.QueryRowxContext(ctx, fmt.Sprintf(seriesSummarySQL, column), from, to).Scan(
		&latestDate, &summary.Latest.ValueUSD,
		&summary.AllTimeHigh.Date, &summary.AllTimeHigh.ValueUSD, &summary.FromHighUSD, &summary.FromHighPercent,
		&summary.Baseline.Date, &summary.Baseline.ValueUSD, &summary.ChangeUSD, &changePercent,
		&summary.RangeHigh.Date, &summary.RangeHigh.ValueUSD, &summary.RangeLow.Date, &summary.RangeLow.ValueUSD,
		&summary.MaxDrawdown.PeakDate, &summary.MaxDrawdown.PeakValueUSD,
		&summary.MaxDrawdown.TroughDate, &summary.MaxDrawdown.TroughValueUSD,
		&summary.MaxDrawdown.DrawdownUSD, &summary.MaxDrawdown.DrawdownPercent, &summary.MaxDrawdown.Recovered)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // no value in the range
	}

	if err != nil {
		return nil, fmt.Errorf("summarizing %s series: %w", column, err)
	}

	summary.Latest.Date, summary.ChangePercent = latestDate.Time, decimalPtr(changePercent)

	return &summary, nil
}

// GetDrawdownState returns the drawdown of the latest securities value from
// the all-time high and the levels it is at or below. Changes in value, not returns.
func (s *Monitors) GetDrawdownState(ctx context.Context, increment domain.Decimal) (domain.DrawdownState, error) {
	if increment.Sign() <= 0 {
		return domain.DrawdownState{}, fmt.Errorf("%w: the increment %q must be positive", domain.ErrInvalidInput, increment)
	}

	return s.drawdownState(ctx, drawdownStateSQL, string(increment), maxDrawdownLevels)
}

// drawdownState runs a drawdown query, whichever series it reads, and collects its rows.
func (s *Store) drawdownState(ctx context.Context, query string, args ...any) (domain.DrawdownState, error) {
	rows, err := s.db.QueryxContext(ctx, query, args...)
	if err != nil {
		return domain.DrawdownState{}, fmt.Errorf("reading drawdown state: %w", err)
	}
	defer func() { _ = rows.Close() }()

	state := domain.DrawdownState{Levels: []domain.DrawdownLevel{}}

	for rows.Next() {
		var (
			level     sql.NullString
			crossedOn sql.NullTime
		)

		err := rows.Scan(&state.Date, &state.ValueUSD, &state.DrawdownPercent, &state.HighDate, &state.HighValueUSD, &level, &crossedOn)
		if err != nil {
			return domain.DrawdownState{}, fmt.Errorf("scanning drawdown state: %w", err)
		}

		if level.Valid {
			state.Levels = append(state.Levels, domain.DrawdownLevel{Level: domain.Decimal(level.String), CrossedOn: crossedOn.Time})
		}
	}

	if err := rows.Err(); err != nil {
		return domain.DrawdownState{}, fmt.Errorf("reading drawdown state: %w", err)
	}

	return state, nil
}

// GetHighState returns the latest securities value against the highest earlier
// value. A change in value, not a return.
func (s *Monitors) GetHighState(ctx context.Context) (*domain.HighState, error) {
	return s.highState(ctx, highStateSQL)
}

// highState runs a high state query, whichever series it reads.
func (s *Store) highState(ctx context.Context, query string, args ...any) (*domain.HighState, error) {
	var (
		state                                          domain.HighState
		latestDate, previousDate                       sql.NullTime
		previousValue, increaseUSD, increasePercentage sql.NullString
	)

	err := s.db.QueryRowxContext(ctx, query, args...).Scan(&latestDate, &state.ValueUSD,
		&previousDate, &previousValue, &state.NewHigh, &increaseUSD, &increasePercentage)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // no snapshots
	}

	if err != nil {
		return nil, fmt.Errorf("reading high state: %w", err)
	}

	state.Date = latestDate.Time

	if previousDate.Valid {
		state.Previous = &domain.Extreme{Date: previousDate.Time, ValueUSD: domain.Decimal(previousValue.String)}
		state.IncreaseUSD, state.IncreasePercent = domain.Decimal(increaseUSD.String), domain.Decimal(increasePercentage.String)
	}

	return &state, nil
}

// GetMarketMovement returns the market movement over window ending at the
// latest snapshot date, and the instruments that contributed most.
func (s *Monitors) GetMarketMovement(ctx context.Context, window duration.Duration, threshold domain.Decimal) (*domain.MarketMovement, error) {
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
		&movement.StartDate, &movement.StartValueUSD, &movement.EndDate, &movement.EndValueUSD,
		&movement.MarketUSD, &movement.TradesUSD, &percent, &movement.AtLeastUp, &movement.AtLeastDown)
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

func (s *Store) addContributors(ctx context.Context, start domain.Date, movement *domain.MarketMovement) error {
	var all []domain.Contributor

	rows, err := s.db.QueryxContext(ctx, marketContributorsSQL, start)
	if err != nil {
		return fmt.Errorf("reading market movement contributors: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var contributor domain.Contributor
		if err := rows.Scan(&contributor.Symbol, &contributor.MovementUSD); err != nil {
			return fmt.Errorf("scanning contributor: %w", err)
		}

		all = append(all, contributor)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("reading market movement contributors: %w", err)
	}

	movement.Gainers, movement.Losers = []domain.Contributor{}, []domain.Contributor{}

	for _, contributor := range all {
		if contributor.MovementUSD.Sign() > 0 && len(movement.Gainers) < domain.MaxContributors {
			movement.Gainers = append(movement.Gainers, contributor)
		}
	}

	for i := len(all) - 1; i >= 0; i-- {
		if all[i].MovementUSD.Sign() < 0 && len(movement.Losers) < domain.MaxContributors {
			movement.Losers = append(movement.Losers, all[i])
		}
	}

	return nil
}
