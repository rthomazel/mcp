package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSnapshotOf(t *testing.T) {
	valuation := Valuation{
		InstrumentID: 3, Method: MethodMarked, Date: date2("2026-03-02"), Units: "10", GrossValue: "1300",
		EstimatedTax: "45", NetValue: "1255", ValueDate: date2("2026-03-02"), Incomplete: []string{"stale"},
	}

	got := SnapshotOf(valuation)
	require.Equal(t, Snapshot{
		BusinessDay: date2("2026-03-02"), InstrumentID: 3, Method: MethodMarked, Units: "10", GrossValue: "1300", EstimatedTax: "45",
		NetValue: "1255", ValueDate: date2("2026-03-02"), Incomplete: []string{"stale"},
	}, got)

	valuation.ValueDate = date2("0001-01-01")
	require.True(t, SnapshotOf(valuation).ValueDate.Equal(date2("2026-03-02")), "the date stands in for a missing value date")
}

func TestSnapshotValidate(t *testing.T) {
	good := Snapshot{BusinessDay: date2("2026-03-02"), InstrumentID: 1, ValueDate: date2("2026-02-27")}
	require.NoError(t, good.Validate())

	for name, snapshot := range map[string]Snapshot{
		"no instrument":       {BusinessDay: date2("2026-03-02")},
		"no business day":     {InstrumentID: 1},
		"a Saturday":          {BusinessDay: date2("2026-03-07"), InstrumentID: 1},
		"a holiday":           {BusinessDay: date2("2026-04-21"), InstrumentID: 1},
		"value after the day": {BusinessDay: date2("2026-03-02"), InstrumentID: 1, ValueDate: date2("2026-03-03")},
	} {
		t.Run(name, func(t *testing.T) { require.ErrorIs(t, snapshot.Validate(), ErrInvalidInput) })
	}
}

func TestSnapshotFilterNormalize(t *testing.T) {
	got, err := SnapshotFilter{}.Normalize()
	require.NoError(t, err)
	require.Equal(t, 100, got.Limit)

	from, to := date2("2026-02-01"), date2("2026-01-01")
	for _, filter := range []SnapshotFilter{{Limit: -1}, {InstrumentID: -1}, {From: &from, To: &to}} {
		_, err := filter.Normalize()
		require.ErrorIs(t, err, ErrInvalidInput)
	}
}
