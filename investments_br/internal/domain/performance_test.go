package domain

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/decimal"
)

func TestPercentChange(t *testing.T) {
	got, err := PercentChange("125", "130")
	require.NoError(t, err)
	require.EqualValues(t, "4", got)

	got, err = PercentChange("80", "60")
	require.NoError(t, err)
	require.EqualValues(t, "-25", got)

	_, err = PercentChange("0", "1")
	require.ErrorIs(t, err, ErrInvalidInput)

	_, err = PercentChange("x", "1")
	require.Error(t, err)
}

func TestGrowthPercent(t *testing.T) {
	got, err := GrowthPercent("1.0125")
	require.NoError(t, err)
	require.EqualValues(t, "1.25", got)

	_, err = GrowthPercent("x")
	require.Error(t, err)
}

func TestNewPerformance(t *testing.T) {
	for name, tc := range map[string]struct {
		instrument, benchmark, threshold decimal.Decimal
		spread                           decimal.Decimal
		up, down                         bool
	}{
		"outperforms":      {"5", "2", "2", "3", true, false},
		"exactly at":       {"4", "2", "2", "2", true, false},
		"underperforms":    {"-1", "2", "2", "-3", false, true},
		"exactly at below": {"0", "2", "2", "-2", false, true},
		"close":            {"3", "2", "2", "1", false, false},
	} {
		got, err := NewPerformance(tc.instrument, tc.benchmark, tc.threshold)
		require.NoError(t, err, name)
		require.EqualValues(t, tc.spread, got.Spread, name)
		require.Equal(t, tc.up, got.AtLeastUp, name)
		require.Equal(t, tc.down, got.AtLeastDown, name)
	}

	_, err := NewPerformance("x", "1", "1")
	require.Error(t, err)
}
