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
	state, err := ReadDrawdown(ctx, db, "test", "3", seriesSQL("100", "105", "101", "97", "99")+DrawdownBody)
	require.NoError(t, err)

	assert.Equal(t, day(11, 5), state.Date)
	assert.EqualValues(t, "99", state.Value)
	assert.Equal(t, "-5.7142", string(state.DrawdownPercent)[:7])
	assert.Equal(t, day(11, 2), state.HighDate)
	assert.EqualValues(t, "105", state.HighValue)
	assert.Equal(t, []string{"-3@2026-11-03"}, levelsOf(state))

	// A fall to 97 reaches the -6 level, crossed on that day, and the -3 level on the earlier one.
	state, err = ReadDrawdown(ctx, db, "test", "3", seriesSQL("100", "105", "101", "97")+DrawdownBody)
	require.NoError(t, err)
	assert.Equal(t, []string{"-3@2026-11-03", "-6@2026-11-04"}, levelsOf(state))
}

func TestReadDrawdownRestartsACrossingAfterARecovery(t *testing.T) {
	db := pgtest.NewDB(t)

	// Down to -5 on 11-02, back to the high on 11-03, down to -4 on 11-04: the -3 level is entered again.
	state, err := ReadDrawdown(context.Background(), db, "test", "3", seriesSQL("100", "95", "100", "96")+DrawdownBody)
	require.NoError(t, err)

	assert.Equal(t, []string{"-3@2026-11-04"}, levelsOf(state))
	assert.Equal(t, day(11, 1), state.HighDate)
}

func TestReadDrawdownAtTheHighHasNoLevels(t *testing.T) {
	db := pgtest.NewDB(t)

	state, err := ReadDrawdown(context.Background(), db, "test", "3", seriesSQL("100", "90", "110")+DrawdownBody)
	require.NoError(t, err)

	assert.Empty(t, state.Levels)
	assert.EqualValues(t, "0", state.DrawdownPercent)
	assert.Equal(t, day(11, 3), state.HighDate)
}

func TestReadDrawdownOfAnEmptySeriesIsEmpty(t *testing.T) {
	db := pgtest.NewDB(t)

	state, err := ReadDrawdown(context.Background(), db, "test", "3", seriesSQL()+DrawdownBody)
	require.NoError(t, err)

	assert.Empty(t, state.Levels)
	assert.True(t, state.Date.IsZero())
}

func TestReadDrawdownRejectsAnIncrementThatIsNotPositive(t *testing.T) {
	db := pgtest.NewDB(t)

	for _, increment := range []decimal.Decimal{"0", "-3"} {
		_, err := ReadDrawdown(context.Background(), db, "test", increment, seriesSQL("100")+DrawdownBody)
		assert.ErrorIs(t, err, apperr.ErrInvalidInput, string(increment))
	}
}

func TestReadHigh(t *testing.T) {
	db := pgtest.NewDB(t)
	ctx := context.Background()

	t.Run("a new high is above every earlier value", func(t *testing.T) {
		state, err := ReadHigh(ctx, db, "test", seriesSQL("100", "110", "99", "121")+HighBody)
		require.NoError(t, err)

		assert.True(t, state.NewHigh)
		assert.Equal(t, day(11, 4), state.Date)
		assert.EqualValues(t, "121", state.Value)
		assert.Equal(t, &Point{Date: day(11, 2), Value: "110"}, state.Previous)
		assert.EqualValues(t, "11", state.Increase)
		assert.EqualValues(t, "10", string(state.IncreasePercent))
	})

	t.Run("a value equal to the high is not new, and the earliest of equal highs is the previous", func(t *testing.T) {
		state, err := ReadHigh(ctx, db, "test", seriesSQL("100", "110", "99", "110")+HighBody)
		require.NoError(t, err)

		assert.False(t, state.NewHigh)
		assert.Equal(t, day(11, 2), state.Previous.Date)
	})

	t.Run("the first value has no previous and is not a high", func(t *testing.T) {
		state, err := ReadHigh(ctx, db, "test", seriesSQL("100")+HighBody)
		require.NoError(t, err)

		assert.False(t, state.NewHigh)
		assert.Nil(t, state.Previous)
		assert.Empty(t, state.Increase)
	})

	t.Run("an empty series has no state", func(t *testing.T) {
		state, err := ReadHigh(ctx, db, "test", seriesSQL()+HighBody)
		require.NoError(t, err)
		assert.Nil(t, state)
	})
}
