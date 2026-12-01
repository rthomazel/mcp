package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPriceValidate(t *testing.T) {
	volume, negative := int64(1000), int64(-1)

	listed := Price{InstrumentID: 1, Date: date2("2026-11-26"), Price: " 121.94 ", High: "122", Low: "121.41", Volume: &volume}.Normalize()
	require.NoError(t, listed.Validate())
	require.EqualValues(t, "121.94", listed.Price)

	require.NoError(t, Price{InstrumentID: 1, Date: date2("2026-11-26"), Price: "45.3607553", CarriedForward: true}.Validate())

	for name, price := range map[string]Price{
		"no instrument":   {Date: date2("2026-11-26"), Price: "1"},
		"no date":         {InstrumentID: 1, Price: "1"},
		"zero price":      {InstrumentID: 1, Date: date2("2026-11-26"), Price: "0"},
		"no price":        {InstrumentID: 1, Date: date2("2026-11-26")},
		"not a number":    {InstrumentID: 1, Date: date2("2026-11-26"), Price: "1,5"},
		"high under":      {InstrumentID: 1, Date: date2("2026-11-26"), Price: "10", High: "9.99"},
		"low over":        {InstrumentID: 1, Date: date2("2026-11-26"), Price: "10", Low: "10.01"},
		"bad high":        {InstrumentID: 1, Date: date2("2026-11-26"), Price: "10", High: "x"},
		"negative volume": {InstrumentID: 1, Date: date2("2026-11-26"), Price: "10", Volume: &negative},
	} {
		t.Run(name, func(t *testing.T) { require.ErrorIs(t, price.Validate(), ErrInvalidInput) })
	}
}

func TestPriceFilterNormalize(t *testing.T) {
	got, err := PriceFilter{InstrumentID: 2}.Normalize()
	require.NoError(t, err)
	require.Equal(t, 100, got.Limit)

	from, to := date2("2026-02-01"), date2("2026-01-01")
	for _, filter := range []PriceFilter{{Limit: -1}, {InstrumentID: -1}, {From: &from, To: &to}} {
		_, err := filter.Normalize()
		require.ErrorIs(t, err, ErrInvalidInput)
	}
}
