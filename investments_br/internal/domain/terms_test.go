package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccrualTermsNormalize(t *testing.T) {
	got := AccrualTerms{IndexName: " cdi ", IssueDate: date("2026-01-02")}.Normalize()

	require.Equal(t, AccrualTerms{
		IndexName: "CDI", IndexPercent: "100", SpreadRate: "0", IssueDate: date("2026-01-02"),
		CouponFrequency: CouponNone, Amortization: AmortizationBullet,
	}, got)
}

func TestAccrualTermsValidate(t *testing.T) {
	valid := func() AccrualTerms {
		return AccrualTerms{
			IndexName: IndexCDI, IndexPercent: "110", SpreadRate: "0", IssueDate: date("2026-01-02"),
			MaturityDate: date("2028-01-02"), FaceValue: "1000", CouponFrequency: CouponMonthly, CouponDay: 15,
			Amortization: AmortizationBullet,
		}
	}

	require.NoError(t, valid().Validate())

	t.Run("valid kinds", func(t *testing.T) {
		ipca := AccrualTerms{IndexName: IndexIPCA, IndexPercent: "100", SpreadRate: "7.5", IssueDate: date("2026-01-02"), CouponFrequency: CouponNone, Amortization: AmortizationBullet}
		require.NoError(t, ipca.Validate())

		fixed := ipca
		fixed.IndexName = IndexFixed
		require.NoError(t, fixed.Validate())

		open := AccrualTerms{IndexName: IndexCDI, IndexPercent: "100", SpreadRate: "0", IssueDate: date("2026-01-02"), CouponFrequency: CouponNone, Amortization: AmortizationBullet}
		require.NoError(t, open.Validate())
	})

	cases := map[string]func(*AccrualTerms){
		"unknown index":         func(t *AccrualTerms) { t.IndexName = "DI" },
		"percent not a number":  func(t *AccrualTerms) { t.IndexPercent = "x" },
		"spread not a number":   func(t *AccrualTerms) { t.SpreadRate = "1,5" },
		"zero percent":          func(t *AccrualTerms) { t.IndexPercent = "0" },
		"percent on ipca":       func(t *AccrualTerms) { t.IndexName = IndexIPCA },
		"negative spread":       func(t *AccrualTerms) { t.SpreadRate = "-1" },
		"fixed without spread":  func(t *AccrualTerms) { t.IndexName = IndexFixed; t.IndexPercent = "100" },
		"no issue date":         func(t *AccrualTerms) { t.IssueDate = date("0001-01-01") },
		"maturity not after":    func(t *AccrualTerms) { t.MaturityDate = t.IssueDate },
		"face not a number":     func(t *AccrualTerms) { t.FaceValue = "x" },
		"zero face":             func(t *AccrualTerms) { t.FaceValue = "0" },
		"unknown frequency":     func(t *AccrualTerms) { t.CouponFrequency = "WEEKLY" },
		"day without frequency": func(t *AccrualTerms) { t.CouponFrequency = CouponNone },
		"frequency without day": func(t *AccrualTerms) { t.CouponDay = 0 },
		"day over 31":           func(t *AccrualTerms) { t.CouponDay = 32 },
		"coupon without due":    func(t *AccrualTerms) { t.MaturityDate = date("0001-01-01") },
		"unknown amortization":  func(t *AccrualTerms) { t.Amortization = "SOMETIMES" },
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			terms := valid()
			mutate(&terms)
			require.ErrorIs(t, terms.Validate(), ErrInvalidInput)
		})
	}
}
