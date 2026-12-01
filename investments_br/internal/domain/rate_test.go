package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRateValidate(t *testing.T) {
	cdi := Rate{IndexName: " cdi ", Date: date2("2026-11-26"), Value: " 0.050788 "}.Normalize()
	require.NoError(t, cdi.Validate())
	require.Equal(t, "CDI", cdi.IndexName)
	require.EqualValues(t, "0.050788", cdi.Value)

	require.NoError(t, Rate{IndexName: IndexIPCA, Date: date2("2026-10-01"), Value: "-0.32"}.Validate())

	for name, rate := range map[string]Rate{
		"unknown index":     {IndexName: "DI", Date: date2("2026-11-26"), Value: "1"},
		"no date":           {IndexName: IndexCDI, Value: "1"},
		"not a number":      {IndexName: IndexCDI, Date: date2("2026-11-26"), Value: "1,5"},
		"ipca mid month":    {IndexName: IndexIPCA, Date: date2("2026-10-15"), Value: "0.1"},
		"fixed is no index": {IndexName: IndexFixed, Date: date2("2026-11-26"), Value: "1"},
	} {
		t.Run(name, func(t *testing.T) { require.ErrorIs(t, rate.Validate(), ErrInvalidInput) })
	}
}

func TestRateFilterNormalize(t *testing.T) {
	got, err := RateFilter{IndexName: " cdi "}.Normalize()
	require.NoError(t, err)
	require.Equal(t, "CDI", got.IndexName)
	require.Equal(t, 100, got.Limit)

	from, to := date2("2026-02-01"), date2("2026-01-01")
	for _, filter := range []RateFilter{{Limit: -1}, {IndexName: "DI"}, {From: &from, To: &to}} {
		_, err := filter.Normalize()
		require.ErrorIs(t, err, ErrInvalidInput)
	}
}

func TestIsDailyIndex(t *testing.T) {
	require.True(t, IsDailyIndex(IndexCDI))
	require.True(t, IsDailyIndex(IndexSelic))
	require.False(t, IsDailyIndex(IndexIPCA))
}
