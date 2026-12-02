package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSumValuations(t *testing.T) {
	complete := []Valuation{
		{GrossValue: "1000.10", EstimatedTax: "10.05", NetValue: "990.05"},
		{GrossValue: "-400", EstimatedTax: "0", NetValue: "-400"},
	}

	totals, err := SumValuations(complete)
	require.NoError(t, err)
	require.Equal(t, Totals{GrossValue: "600.1", EstimatedTax: "10.05", NetValue: "590.05", Holdings: 2}, totals)

	t.Run("a net withheld withholds the tax and net", func(t *testing.T) {
		rows := append([]Valuation{{GrossValue: "50", NetWithheld: "tax basis unknown", Incomplete: []string{"stale price"}}}, complete...)

		totals, err := SumValuations(rows)
		require.NoError(t, err)
		require.EqualValues(t, "650.1", totals.GrossValue)
		require.Empty(t, totals.NetValue)
		require.Empty(t, totals.EstimatedTax)
		require.Equal(t, 1, totals.NetWithheld)
		require.Equal(t, 1, totals.Incomplete)
		require.Equal(t, 3, totals.Holdings)
	})

	t.Run("a holding with no value withholds everything", func(t *testing.T) {
		totals, err := SumValuations([]Valuation{{NetWithheld: "no gross value"}, complete[0]})
		require.NoError(t, err)
		require.Empty(t, totals.GrossValue)
		require.Empty(t, totals.NetValue)
		require.Equal(t, 1, totals.Unvalued)
		require.Equal(t, 1, totals.NetWithheld)
	})

	t.Run("no holdings total zero", func(t *testing.T) {
		totals, err := SumValuations(nil)
		require.NoError(t, err)
		require.EqualValues(t, "0", totals.GrossValue)
		require.EqualValues(t, "0", totals.NetValue)
	})

	t.Run("a bad amount is invalid input", func(t *testing.T) {
		_, err := SumValuations([]Valuation{{GrossValue: "x", NetValue: "1"}})
		require.ErrorIs(t, err, ErrInvalidInput)
	})
}

func TestSumSnapshots(t *testing.T) {
	totals, err := SumSnapshots([]Snapshot{
		{GrossValue: "10.5", EstimatedTax: "1", NetValue: "9.5"},
		{GrossValue: "20", EstimatedTax: "0", NetValue: "20", Incomplete: []string{"stale"}},
	})
	require.NoError(t, err)
	require.Equal(t, Totals{GrossValue: "30.5", EstimatedTax: "1", NetValue: "29.5", Holdings: 2, Incomplete: 1}, totals)

	totals, err = SumSnapshots([]Snapshot{{GrossValue: "10", NetWithheld: "no rule"}})
	require.NoError(t, err)
	require.EqualValues(t, "10", totals.GrossValue)
	require.Empty(t, totals.NetValue)
}
