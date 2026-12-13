package extremes

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	// DrawdownBody continues a query that defined daily_value(date, value). $1 is the increment and $2 the most
	// levels. A row is shallower than a level when its drawdown is above it, compared by cross multiplication so no
	// division rounds it. The crossing is the first date after the latest shallower one; a zero peak is shallower
	// than every level.
	DrawdownBody = `, running AS (
    SELECT date, value, MAX(value) OVER (ORDER BY date) AS peak FROM daily_value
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

	// HighBody continues a query that defined daily_value(date, value): the latest value against the highest
	// earlier one, the earliest date winning a tie.
	HighBody = `, latest AS (
    SELECT date, value FROM daily_value ORDER BY date DESC LIMIT 1
), previous AS (
    SELECT d.date, d.value FROM daily_value d, latest WHERE d.date < latest.date ORDER BY d.value DESC, d.date LIMIT 1
)
SELECT latest.date, trim_scale(latest.value)::text,
       previous.date, trim_scale(previous.value)::text,
       COALESCE(latest.value > previous.value, false),
       trim_scale(latest.value - previous.value)::text,
       trim_scale((latest.value - previous.value) / NULLIF(previous.value, 0) * 100)::text
FROM latest LEFT JOIN previous ON true`
)

// ReadDrawdown runs a query that ends in DrawdownBody, for the series named what in errors. The query takes the
// increment as $1 and MaxLevels as $2, then the args. An empty series gives a state without levels.
func ReadDrawdown(ctx context.Context, db sqlx.QueryerContext, what string, increment decimal.Decimal, query string, args ...any) (DrawdownState, error) {
	if increment.Sign() <= 0 {
		return DrawdownState{}, fmt.Errorf("%w: the increment %q must be positive", apperr.ErrInvalidInput, increment)
	}

	rows, err := db.QueryxContext(ctx, query, append([]any{string(increment), MaxLevels}, args...)...)
	if err != nil {
		return DrawdownState{}, fmt.Errorf("reading drawdown state of %s: %w", what, err)
	}
	defer func() { _ = rows.Close() }()

	state := DrawdownState{Levels: []Level{}}

	for rows.Next() {
		var (
			level     sql.NullString
			crossedOn sql.NullTime
		)

		if err := rows.Scan(&state.Date, &state.Value, &state.DrawdownPercent, &state.HighDate, &state.HighValue, &level, &crossedOn); err != nil {
			return DrawdownState{}, fmt.Errorf("scanning drawdown state of %s: %w", what, err)
		}

		if level.Valid {
			state.Levels = append(state.Levels, Level{Level: decimal.Decimal(level.String), CrossedOn: crossedOn.Time})
		}
	}

	if err := rows.Err(); err != nil {
		return DrawdownState{}, fmt.Errorf("reading drawdown state of %s: %w", what, err)
	}

	return state, nil
}

// ReadHigh runs a query that ends in HighBody, for the series named what in errors, and returns nil when the
// series is empty.
func ReadHigh(ctx context.Context, db sqlx.QueryerContext, what, query string, args ...any) (*HighState, error) {
	var (
		state                                       HighState
		latestDate, previousDate                    sql.NullTime
		previousValue, increaseText, percentageText sql.NullString
	)

	err := db.QueryRowxContext(ctx, query, args...).Scan(&latestDate, &state.Value,
		&previousDate, &previousValue, &state.NewHigh, &increaseText, &percentageText)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // no value in the series
	}

	if err != nil {
		return nil, fmt.Errorf("reading high state of %s: %w", what, err)
	}

	state.Date = latestDate.Time

	if previousDate.Valid {
		state.Previous = &Point{Date: previousDate.Time, Value: decimal.Decimal(previousValue.String)}
		state.Increase, state.IncreasePercent = decimal.Decimal(increaseText.String), decimal.Decimal(percentageText.String)
	}

	return &state, nil
}
