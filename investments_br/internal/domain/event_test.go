package domain

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/outbox"
)

func TestToCurrency(t *testing.T) {
	usd, err := ToCurrency("12345.67", "5.5726")
	require.NoError(t, err)
	require.EqualValues(t, "2215.42", usd.Fixed(2), "12345.67 over 5.5726")

	half, err := ToCurrency("10", "4")
	require.NoError(t, err)
	require.EqualValues(t, "2.50", half.Fixed(2))
	require.EqualValues(t, "2.5", half.Text())

	negative, err := ToCurrency("-100", "5")
	require.NoError(t, err)
	require.EqualValues(t, "-20.00", negative.Fixed(2), "a liability keeps its sign")

	for name, args := range map[string][2]string{
		"zero rate":     {"10", "0"},
		"negative rate": {"10", "-5"},
		"empty rate":    {"10", ""},
		"bad amount":    {"x", "5"},
		"bad rate":      {"10", "x"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ToCurrency(decimal.Decimal(args[0]), decimal.Decimal(args[1]))
			require.ErrorIs(t, err, ErrInvalidInput)
		})
	}
}

func TestEventTypesAreValid(t *testing.T) {
	value := reflect.ValueOf(Events)

	for i := range value.NumField() {
		name := value.Field(i).String()
		require.True(t, outbox.ValidType(name), "%s is not a valid outbox type: dot-separated lowercase words, underscores allowed", name)
	}
}
