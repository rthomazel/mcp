package decimal

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/apperr"
)

func TestParse(t *testing.T) {
	for _, ok := range []string{"0", "10", "-5000", "7.50", " 0.1 ", "-0.25"} {
		got, err := Parse(ok)
		require.NoError(t, err, ok)
		assert.Equal(t, strings.TrimSpace(ok), string(got))
	}

	for _, bad := range []string{"", "-", "1.", ".5", "1e3", "1,000", "1/2", "abc", "--1", "+1"} {
		_, err := Parse(bad)
		assert.ErrorIs(t, err, apperr.ErrInvalidInput, bad)
	}
}

func TestDecimalSign(t *testing.T) {
	assert.Equal(t, 0, Decimal("0").Sign())
	assert.Equal(t, 0, Decimal("0.000").Sign())
	assert.Equal(t, 0, Decimal("-0").Sign())
	assert.Equal(t, 1, Decimal("0.001").Sign())
	assert.Equal(t, 1, Decimal("10").Sign())
	assert.Equal(t, -1, Decimal("-0.5").Sign())
}

func TestDecimalCompare(t *testing.T) {
	for _, tc := range []struct {
		left, right Decimal
		want        int
	}{
		{"1", "2", -1}, {"2", "1", 1}, {"1.0", "1", 0}, {"10", "9.99", 1}, {"-1", "1", -1}, {"0.10", "0.1", 0}, {"100", "100.5", -1},
	} {
		assert.Equal(t, tc.want, tc.left.Compare(tc.right), "%s against %s", tc.left, tc.right)
	}
}

func TestDecimalNormalized(t *testing.T) {
	for in, want := range map[string]Decimal{
		"232": "232", "232.50": "232.5", "232.00": "232", "0232.5": "232.5", "0.50": "0.5", "0": "0", "0.0": "0",
		"-0.0": "0", "-1.20": "-1.2", " 5 ": "5", "100": "100", "00": "0",
	} {
		assert.Equal(t, want, Decimal(in).Normalized(), in)
	}
}
