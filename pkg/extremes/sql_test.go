package extremes

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/pgtest"
)

// seriesSQL defines daily_value from values on consecutive days from 2026-11-01, none for an empty series.
func seriesSQL(values ...string) string {
	if len(values) == 0 {
		return `WITH daily_value AS (SELECT NULL::date AS date, NULL::numeric AS value WHERE false)`
	}

	rows := make([]string, len(values))
	for i, value := range values {
		rows[i] = fmt.Sprintf("(DATE '2026-11-01' + %d, %s::numeric)", i, value)
	}

	return `WITH daily_value AS (SELECT * FROM (VALUES ` + strings.Join(rows, ", ") + `) AS v(date, value))`
}

func levelsOf(state DrawdownState) []string {
	var levels []string
	for _, level := range state.Levels {
		levels = append(levels, string(level.Level)+"@"+level.CrossedOn.Format(time.DateOnly))
	}

	return levels
}

func TestReadDrawdownReportsLevelsAndTheirCrossings(t *testing.T) {
	db := pgtest.NewDB(t)
	ctx := context.Background()

	// 100, 105 (the high), 101 (-3.8%), 97 (-7.6%), 99 (-5.7%): at the -3 level since 11-03, never at -6 after.
	state, err := ReadDrawdown(ctx, db, "test", "3", seriesSQL("100", "105", "101", "97", "99")+Body)
	require.NoError(t, err)

	assert.Equal(t, day(11, 5), state.Date)
	assert.EqualValues(t, "99", state.Value)
	assert.Equal(t, "-5.7142", string(state.DrawdownPercent)[:7])
	assert.Equal(t, day(11, 2), state.HighDate)
	assert.EqualValues(t, "105", state.HighValue)
	assert.Equal(t, []string{"-3@2026-11-03"}, levelsOf(state))

	// A fall to 97 reaches the -6 level, crossed on that day, and the -3 level on the earlier one.
	state, err = ReadDrawdown(ctx, db, "test", "3", seriesSQL("100", "105", "101", "97")+Body)
	require.NoError(t, err)
	assert.Equal(t, []string{"-3@2026-11-03", "-6@2026-11-04"}, levelsOf(state))
}

func TestReadDrawdownRestartsACrossingAfterARecovery(t *testing.T) {
	db := pgtest.NewDB(t)

	// Down to -5 on 11-02, back to the high on 11-03, down to -4 on 11-04: the -3 level is entered again.
	state, err := ReadDrawdown(context.Background(), db, "test", "3", seriesSQL("100", "95", "100", "96")+Body)
	require.NoError(t, err)

	assert.Equal(t, []string{"-3@2026-11-04"}, levelsOf(state))
	assert.Equal(t, day(11, 1), state.HighDate)
}

func TestReadDrawdownAtTheHighHasNoLevels(t *testing.T) {
	db := pgtest.NewDB(t)

	state, err := ReadDrawdown(context.Background(), db, "test", "3", seriesSQL("100", "90", "110")+Body)
	require.NoError(t, err)

	assert.Empty(t, state.Levels)
	assert.EqualValues(t, "0", state.DrawdownPercent)
	assert.Equal(t, day(11, 3), state.HighDate)
}

func TestReadDrawdownOfAnEmptySeriesIsEmpty(t *testing.T) {
	db := pgtest.NewDB(t)

	state, err := ReadDrawdown(context.Background(), db, "test", "3", seriesSQL()+Body)
	require.NoError(t, err)

	assert.Empty(t, state.Levels)
	assert.True(t, state.Date.IsZero())
}

func TestReadDrawdownRejectsAnIncrementThatIsNotPositive(t *testing.T) {
	db := pgtest.NewDB(t)

	for _, increment := range []decimal.Decimal{"0", "-3"} {
		_, err := ReadDrawdown(context.Background(), db, "test", increment, seriesSQL("100")+Body)
		assert.ErrorIs(t, err, apperr.ErrInvalidInput, string(increment))
	}
}

func TestReadHigh(t *testing.T) {
	db := pgtest.NewDB(t)
	ctx := context.Background()

	t.Run("a new high is above every earlier value", func(t *testing.T) {
		state, err := ReadHigh(ctx, db, "test", seriesSQL("100", "110", "99", "121")+Body)
		require.NoError(t, err)

		assert.True(t, state.NewHigh)
		assert.Equal(t, day(11, 4), state.Date)
		assert.EqualValues(t, "121", state.Value)
		assert.Equal(t, &Point{Date: day(11, 2), Value: "110"}, state.Previous)
		assert.EqualValues(t, "11", state.Increase)
		assert.EqualValues(t, "10", string(state.IncreasePercent))
	})

	t.Run("a value equal to the high is not new, and the earliest of equal highs is the previous", func(t *testing.T) {
		state, err := ReadHigh(ctx, db, "test", seriesSQL("100", "110", "99", "110")+Body)
		require.NoError(t, err)

		assert.False(t, state.NewHigh)
		assert.Equal(t, day(11, 2), state.Previous.Date)
	})

	t.Run("the first value has no previous and is not a high", func(t *testing.T) {
		state, err := ReadHigh(ctx, db, "test", seriesSQL("100")+Body)
		require.NoError(t, err)

		assert.False(t, state.NewHigh)
		assert.Nil(t, state.Previous)
		assert.Empty(t, state.Increase)
	})

	t.Run("an empty series has no state", func(t *testing.T) {
		state, err := ReadHigh(ctx, db, "test", seriesSQL()+Body)
		require.NoError(t, err)
		assert.Nil(t, state)
	})
}

func TestReadRecovery(t *testing.T) {
	db := pgtest.NewDB(t)
	ctx := context.Background()

	read := func(t *testing.T, increment decimal.Decimal, values ...string) RecoveryState {
		t.Helper()

		state, err := ReadRecovery(ctx, db, "test", increment, seriesSQL(values...)+Body)
		require.NoError(t, err)

		return state
	}

	t.Run("the shallowest recovered level, from the day after the last date at or below it", func(t *testing.T) {
		// 100 high, low 89 on 11-04 (-11), then 93 (-7), 95 (-5): reached -3, -6, -9; recovered -9 and -6, shallowest -6.
		state := read(t, "3", "100", "97", "92", "89", "93", "95")

		assert.EqualValues(t, "-6", state.Level)
		assert.Equal(t, day(11, 6), state.RecoveredOn)
		assert.Equal(t, "-6@2026-11-06", state.Subject())
		assert.Equal(t, day(11, 4), state.LowDate)
		assert.EqualValues(t, "89", state.LowValue)
		assert.Equal(t, "-11", string(state.LowPercent))
		assert.Equal(t, day(11, 1), state.HighDate)
	})

	t.Run("a rise through several levels in a day announces only the shallowest", func(t *testing.T) {
		state := read(t, "3", "100", "90", "99")
		assert.EqualValues(t, "-3", state.Level)
		assert.Equal(t, day(11, 3), state.RecoveredOn)
	})

	t.Run("a fall back and a new rise has a new recovery date", func(t *testing.T) {
		state := read(t, "3", "100", "90", "95", "92", "95")
		assert.EqualValues(t, "-6", state.Level)
		assert.Equal(t, day(11, 5), state.RecoveredOn)
	})

	t.Run("nothing at the low", func(t *testing.T) {
		assert.Empty(t, read(t, "3", "100", "95", "90").Level)
	})

	t.Run("nothing when the decline reached no level", func(t *testing.T) {
		assert.Empty(t, read(t, "3", "100", "98", "99").Level)
	})

	t.Run("nothing on a new high, and a new high starts a new decline", func(t *testing.T) {
		assert.Empty(t, read(t, "3", "100", "90", "101").Level)
		assert.Empty(t, read(t, "3", "100", "90", "101", "100").Level)
	})

	t.Run("a return to the high is the first level recovered", func(t *testing.T) {
		state := read(t, "3", "100", "90", "100")
		assert.EqualValues(t, "-3", state.Level)
	})

	t.Run("an empty series and a single value recover nothing", func(t *testing.T) {
		assert.Empty(t, read(t, "3").Level)
		assert.Empty(t, read(t, "3", "100").Level)
	})
}

func TestViewsOfOneStateAgree(t *testing.T) {
	db := pgtest.NewDB(t)

	state, err := Read(context.Background(), db, "test", "3", MaxLevels, seriesSQL("100", "89", "93")+Body)
	require.NoError(t, err)

	// -7% is at the -3 and -6 levels, and the low of -11% reached -9, so the recovered level is the one after.
	assert.Equal(t, []string{"-3@2026-11-02", "-6@2026-11-02"}, levelsOf(state.Drawdown()))
	assert.EqualValues(t, "-9", state.Recovery().Level)
	assert.Equal(t, day(11, 3), state.High().Date)
}
