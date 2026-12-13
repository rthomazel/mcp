package extremes

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	// Body continues a query that defined daily_value(date, value). $1 is the increment and $2 the most levels. It
	// reads one state of the series for the drawdown, high and recovery monitors, one row for each level it reports.
	// A row is shallower than a level when its drawdown is above it, compared by cross multiplication so no division
	// rounds it. The crossing of a level is the first date after the latest shallower one; a zero peak is shallower
	// than every level. The recovered level is the one after the deepest the latest value is at or below, when the
	// low since the high reached it, and its date the first one after the latest row at or below it.
	Body = `, running AS (
    SELECT date, value, MAX(value) OVER (ORDER BY date) AS peak FROM daily_value
), latest AS (
    SELECT * FROM running ORDER BY date DESC LIMIT 1
), high AS (
    SELECT MIN(r.date) AS date FROM running r, latest WHERE r.value = latest.peak
), low AS (
    SELECT r.date, r.value FROM running r, high WHERE r.date >= high.date ORDER BY r.value, r.date LIMIT 1
), previous AS (
    SELECT d.date, d.value FROM daily_value d, latest WHERE d.date < latest.date ORDER BY d.value DESC, d.date LIMIT 1
), depth AS (
    SELECT latest.*, low.date AS low_date, low.value AS low_value,
           CASE WHEN latest.peak > 0 THEN floor((latest.peak - latest.value) * 100 / (latest.peak * $1::numeric)) ELSE 0 END AS levels,
           CASE WHEN latest.peak > 0 THEN floor((latest.peak - low.value) * 100 / (latest.peak * $1::numeric)) ELSE 0 END AS reached
    FROM latest, low
)
SELECT depth.date, trim_scale(depth.value)::text,
       trim_scale(COALESCE((depth.value - depth.peak) / NULLIF(depth.peak, 0) * 100, 0))::text,
       high.date, trim_scale(depth.peak)::text,
       depth.low_date, trim_scale(depth.low_value)::text,
       trim_scale(COALESCE((depth.low_value - depth.peak) / NULLIF(depth.peak, 0) * 100, 0))::text,
       previous.date, trim_scale(previous.value)::text,
       COALESCE(depth.value > previous.value, false),
       trim_scale(depth.value - previous.value)::text,
       trim_scale((depth.value - previous.value) / NULLIF(previous.value, 0) * 100)::text,
       lv.level, lv.crossed_on, lv.recovered_on
FROM depth CROSS JOIN high
LEFT JOIN previous ON true
LEFT JOIN LATERAL (
    SELECT k, trim_scale(-k * $1::numeric)::text AS level,
           CASE WHEN k <= depth.levels THEN (
               SELECT MIN(r.date) FROM running r WHERE r.date > (
                   SELECT MAX(s.date) FROM running s
                   WHERE s.peak = 0 OR (s.value - s.peak) * 100 > -k * $1::numeric * s.peak)) END AS crossed_on,
           CASE WHEN k = depth.levels + 1 THEN (
               SELECT MIN(r.date) FROM running r WHERE r.date > (
                   SELECT MAX(s.date) FROM running s
                   WHERE s.date >= high.date AND (s.value - s.peak) * 100 <= -k * $1::numeric * s.peak)) END AS recovered_on
    FROM generate_series(1, LEAST(GREATEST(depth.levels, depth.reached), $2::numeric)::int) AS k
) lv ON true
ORDER BY lv.k`
)

// Read runs a query that ends in Body, for the series named what in errors. The query takes the increment as $1 and
// maxLevels as $2, then the args. An empty series gives a state with a zero date.
func Read(ctx context.Context, db sqlx.QueryerContext, what string, increment decimal.Decimal, maxLevels int, query string, args ...any) (State, error) {
	if increment.Sign() <= 0 {
		return State{}, fmt.Errorf("%w: the increment %q must be positive", apperr.ErrInvalidInput, increment)
	}

	rows, err := db.QueryxContext(ctx, query, append([]any{string(increment), maxLevels}, args...)...)
	if err != nil {
		return State{}, fmt.Errorf("reading the state of %s: %w", what, err)
	}
	defer func() { _ = rows.Close() }()

	state := State{Levels: []Level{}}

	for rows.Next() {
		var (
			previousDate, crossedOn, recoveredOn sql.NullTime
			previousValue, increase, increasePct sql.NullString
			level                                sql.NullString
		)

		if err := rows.Scan(&state.Date, &state.Value, &state.DrawdownPercent, &state.HighDate, &state.HighValue,
			&state.LowDate, &state.LowValue, &state.LowPercent,
			&previousDate, &previousValue, &state.NewHigh, &increase, &increasePct,
			&level, &crossedOn, &recoveredOn); err != nil {
			return State{}, fmt.Errorf("scanning the state of %s: %w", what, err)
		}

		if previousDate.Valid {
			state.Previous = &Point{Date: previousDate.Time, Value: decimal.Decimal(previousValue.String)}
			state.Increase, state.IncreasePercent = decimal.Decimal(increase.String), decimal.Decimal(increasePct.String)
		}

		if level.Valid && crossedOn.Valid {
			state.Levels = append(state.Levels, Level{Level: decimal.Decimal(level.String), CrossedOn: crossedOn.Time})
		}

		if level.Valid && recoveredOn.Valid {
			state.RecoveredLevel, state.RecoveredOn = decimal.Decimal(level.String), recoveredOn.Time
		}
	}

	if err := rows.Err(); err != nil {
		return State{}, fmt.Errorf("reading the state of %s: %w", what, err)
	}

	return state, nil
}

// ReadDrawdown reads the drawdown view of a series, with up to MaxLevels levels. The increment is $1 of the query.
func ReadDrawdown(ctx context.Context, db sqlx.QueryerContext, what string, increment decimal.Decimal, query string, args ...any) (DrawdownState, error) {
	state, err := Read(ctx, db, what, increment, MaxLevels, query, args...)
	if err != nil {
		return DrawdownState{}, err
	}

	return state.Drawdown(), nil
}

// ReadRecovery reads the recovery view of a series.
func ReadRecovery(ctx context.Context, db sqlx.QueryerContext, what string, increment decimal.Decimal, query string, args ...any) (RecoveryState, error) {
	state, err := Read(ctx, db, what, increment, MaxLevels, query, args...)
	if err != nil {
		return RecoveryState{}, err
	}

	return state.Recovery(), nil
}

// ReadHigh reads the high view of a series, nil when it is empty. It asks for no levels, so its increment is
// immaterial.
func ReadHigh(ctx context.Context, db sqlx.QueryerContext, what, query string, args ...any) (*HighState, error) {
	state, err := Read(ctx, db, what, "1", 0, query, args...)
	if err != nil {
		return nil, err
	}

	return state.High(), nil
}
