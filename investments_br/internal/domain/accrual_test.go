package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/decimal"
)

func at(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}

	return d
}

func TestGrowthDaily(t *testing.T) {
	curve := Curve{
		Index: IndexCDI, Percent: "100",
		Days:  []time.Time{at("2026-01-05"), at("2026-01-06"), at("2026-01-07")},
		Rates: map[time.Time]decimal.Decimal{at("2026-01-05"): "0.05", at("2026-01-06"): "0.04"},
	}

	// [05, 07) holds two days; 1.0005 * 1.0004 = 1.00090020
	got, gaps, err := curve.Growth("0", at("2026-01-05"), at("2026-01-07"))
	require.NoError(t, err)
	require.Equal(t, 0, gaps)
	require.Equal(t, decimal.Decimal("1.0009002"), got)

	// the day with no rate is a gap and no growth
	got, gaps, err = curve.Growth("0", at("2026-01-05"), at("2026-01-08"))
	require.NoError(t, err)
	require.Equal(t, 1, gaps)
	require.Equal(t, decimal.Decimal("1.0009002"), got)

	// percent of the index
	half := curve
	half.Percent = "50"
	got, _, err = half.Growth("0", at("2026-01-05"), at("2026-01-06"))
	require.NoError(t, err)
	require.Equal(t, decimal.Decimal("1.00025"), got)
}

func TestGrowthUnpublishedTail(t *testing.T) {
	days := []time.Time{at("2026-01-05"), at("2026-01-06"), at("2026-01-07"), at("2026-01-08"), at("2026-01-09")}
	rates := map[time.Time]decimal.Decimal{at("2026-01-05"): "0.05", at("2026-01-06"): "0.04"}
	curve := Curve{Index: IndexCDI, Percent: "100", Days: days, Rates: rates, StaleDays: 3}

	t.Run("days after a recent latest rate are not yet published", func(t *testing.T) {
		// the latest rate is the 06th, 3 days before the 09th: the 07th and 08th are not counted
		_, gaps, err := curve.Growth("0", at("2026-01-05"), at("2026-01-09"))
		require.NoError(t, err)
		require.Equal(t, 0, gaps)
	})

	t.Run("a latest rate older than the limit counts them", func(t *testing.T) {
		_, gaps, err := curve.Growth("0", at("2026-01-05"), at("2026-01-10"))
		require.NoError(t, err)
		require.Equal(t, 3, gaps)
	})

	t.Run("a hole before the latest rate is always counted", func(t *testing.T) {
		hole := curve
		hole.Rates = map[time.Time]decimal.Decimal{at("2026-01-05"): "0.05", at("2026-01-07"): "0.04"}

		_, gaps, err := hole.Growth("0", at("2026-01-05"), at("2026-01-09"))
		require.NoError(t, err)
		require.Equal(t, 1, gaps)
	})

	t.Run("a window with no rate at all counts every day", func(t *testing.T) {
		none := curve
		none.Rates = map[time.Time]decimal.Decimal{}

		_, gaps, err := none.Growth("0", at("2026-01-05"), at("2026-01-07"))
		require.NoError(t, err)
		require.Equal(t, 2, gaps)
	})

	t.Run("a zero limit counts them all", func(t *testing.T) {
		strict := curve
		strict.StaleDays = 0

		_, gaps, err := strict.Growth("0", at("2026-01-05"), at("2026-01-09"))
		require.NoError(t, err)
		require.Equal(t, 2, gaps)
	})

	t.Run("the growth is the same either way", func(t *testing.T) {
		tolerant, _, err := curve.Growth("0", at("2026-01-05"), at("2026-01-09"))
		require.NoError(t, err)

		strict := curve
		strict.StaleDays = 0
		got, _, err := strict.Growth("0", at("2026-01-05"), at("2026-01-09"))
		require.NoError(t, err)
		require.Equal(t, got, tolerant)
	})
}

func TestGrowthSpreadAndFixed(t *testing.T) {
	days := make([]time.Time, 252)
	for i := range days {
		days[i] = at("2026-01-01").AddDate(0, 0, i)
	}

	curve := Curve{Index: IndexFixed, Percent: "100", Days: days}

	// a whole year of 252 business days grows by exactly the spread
	got, gaps, err := curve.Growth("12", days[0], days[251].AddDate(0, 0, 1))
	require.NoError(t, err)
	require.Equal(t, 0, gaps)
	require.Equal(t, decimal.Decimal("1.12"), got)
}

func TestGrowthIPCAAndEmpty(t *testing.T) {
	curve := Curve{
		Index: IndexIPCA, Percent: "100", Days: []time.Time{at("2026-04-01")},
		Rates: map[time.Time]decimal.Decimal{at("2026-02-01"): "0.5", at("2026-03-01"): "0.4"},
	}

	// from March to May: the months from February (before March) to March (two before May)
	got, gaps, err := curve.Growth("0", at("2026-03-10"), at("2026-05-10"))
	require.NoError(t, err)
	require.Equal(t, 0, gaps)
	require.Equal(t, decimal.Decimal("1.00902"), got)

	got, gaps, err = curve.Growth("0", at("2026-05-10"), at("2026-05-10"))
	require.NoError(t, err)
	require.Equal(t, 0, gaps)
	require.Equal(t, decimal.Decimal("1"), got)
}

func TestGrowthBadNumber(t *testing.T) {
	_, _, err := Curve{Index: IndexFixed, Percent: "x"}.Growth("0", at("2026-01-01"), at("2026-01-02"))
	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestAmount(t *testing.T) {
	a, err := NewAmount("100")
	require.NoError(t, err)

	b, err := a.Times("1.5")
	require.NoError(t, err)
	require.Equal(t, decimal.Decimal("150"), b.Minus(a).Plus(a).Text())
	require.Equal(t, decimal.Decimal("-150"), b.Negated().Text())

	_, err = NewAmount("abc")
	require.ErrorIs(t, err, ErrInvalidInput)
}
