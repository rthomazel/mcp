package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReportedValueValidate(t *testing.T) {
	valid := ReportedValue{InstrumentID: 1, Date: date2("2026-01-10"), GrossValue: " 5000.50 ", MarketValue: "4900", Notes: " ok "}.Normalize()
	require.NoError(t, valid.Validate())
	require.EqualValues(t, "5000.50", valid.GrossValue)
	require.Equal(t, "ok", valid.Notes)

	for name, mutate := range map[string]func(*ReportedValue){
		"no instrument":     func(r *ReportedValue) { r.InstrumentID = 0 },
		"no date":           func(r *ReportedValue) { r.Date = date2("0001-01-01") },
		"no gross":          func(r *ReportedValue) { r.GrossValue = "" },
		"zero gross":        func(r *ReportedValue) { r.GrossValue = "0" },
		"negative gross":    func(r *ReportedValue) { r.GrossValue = "-1" },
		"gross not number":  func(r *ReportedValue) { r.GrossValue = "x" },
		"negative market":   func(r *ReportedValue) { r.MarketValue = "-1" },
		"market not number": func(r *ReportedValue) { r.MarketValue = "x" },
	} {
		t.Run(name, func(t *testing.T) {
			report := valid
			mutate(&report)
			require.ErrorIs(t, report.Validate(), ErrInvalidInput)
		})
	}

	t.Run("long notes", func(t *testing.T) {
		report := valid
		for range maxNotesLength + 1 {
			report.Notes += "x"
		}

		require.ErrorIs(t, report.Validate(), ErrInvalidInput)
	})
}

func TestReportedValueValidateFor(t *testing.T) {
	plain := ReportedValue{InstrumentID: 1, Date: date2("2026-01-10"), GrossValue: "10"}
	pair := plain
	pair.MarketValue = "9"

	require.NoError(t, plain.ValidateFor(Instrument{Class: ClassStructuredNote, ValuationMethod: MethodManual}))
	require.NoError(t, plain.ValidateFor(Instrument{Class: ClassBankFixed, ValuationMethod: MethodAccrual}))
	require.NoError(t, pair.ValidateFor(Instrument{Class: ClassCreditSecurity, ValuationMethod: MethodAccrual}))
	require.ErrorIs(t, plain.ValidateFor(Instrument{Class: ClassListed, ValuationMethod: MethodMarked}), ErrInvalidInput)
	require.ErrorIs(t, pair.ValidateFor(Instrument{Class: ClassStructuredNote, ValuationMethod: MethodManual}), ErrInvalidInput)
}
