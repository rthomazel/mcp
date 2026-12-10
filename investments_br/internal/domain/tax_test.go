package domain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultTaxRules(t *testing.T) {
	rules := DefaultTaxRules()

	for _, category := range []string{"EXEMPT", "REGRESSIVE", "FUND_FIXED_LONG", "FUND_FIXED_SHORT", "FUND_EQUITY", "ETF_FIXED_INCOME", "PENSION_REGRESSIVE"} {
		_, ok := rules.Rule(category)
		require.True(t, ok, category)
	}

	rule, ok := rules.Rule(" regressive ")
	require.True(t, ok, "categories are found ignoring case")
	require.Equal(t, TaxKindBands, rule.Kind)

	_, ok = rules.Rule("CRYPTO")
	require.False(t, ok)
}

func TestParseTaxRulesRejects(t *testing.T) {
	for name, text := range map[string]string{
		"not yaml":       "a: [",
		"unknown field":  "A: {kind: exempt, tax: 1}",
		"unknown kind":   "A: {kind: flat}",
		"no bands":       "A: {kind: bands}",
		"limit on last":  "A: {kind: bands, bands: [{max_days: 10, rate: 1}]}",
		"no limit early": "A: {kind: bands, bands: [{rate: 1}, {rate: 2}]}",
		"descending":     "A: {kind: bands, bands: [{max_days: 20, rate: 1}, {max_days: 10, rate: 2}, {rate: 3}]}",
		"rate over 100":  "A: {kind: bands, bands: [{rate: 101}]}",
		"rate negative":  "A: {kind: bands, bands: [{rate: -1}]}",
		"rate text":      "A: {kind: bands, bands: [{rate: x}]}",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseTaxRules(strings.NewReader(text))
			require.ErrorIs(t, err, ErrInvalidInput)
		})
	}

	_, err := ParseTaxRules(strings.NewReader(""))
	require.ErrorIs(t, err, ErrInvalidInput, "no rules at all")

	rules, err := ParseTaxRules(strings.NewReader("mine: {kind: withheld}"))
	require.NoError(t, err)

	rule, ok := rules.Rule("MINE")
	require.True(t, ok)
	require.Equal(t, TaxKindWithheld, rule.Kind)
}

func TestRuleBands(t *testing.T) {
	rule, _ := DefaultTaxRules().Rule("REGRESSIVE")

	for days, want := range map[int]string{0: "22.5", 180: "22.5", 181: "20", 360: "20", 361: "17.5", 720: "17.5", 721: "15", 5000: "15"} {
		require.EqualValues(t, want, rule.rate(days), "%d days", days)
	}
}

func TestTax(t *testing.T) {
	rules := DefaultTaxRules()
	regressive, _ := rules.Rule("REGRESSIVE")
	fixed, _ := rules.Rule("FUND_FIXED_LONG")
	equity, _ := rules.Rule("FUND_EQUITY")

	opened := date2("2026-01-02")
	lot := LotFacts{LotID: 7, OpenedOn: opened, Cost: "1000", Value: "1100", Paid: "0"}

	t.Run("a band rate on the gain", func(t *testing.T) {
		got, err := regressive.Tax(lot, opened.AddDate(0, 0, 200))
		require.NoError(t, err)
		require.Equal(t, 200, got.DaysHeld)
		require.EqualValues(t, "100", got.Gain)
		require.EqualValues(t, "0", got.IOF)
		require.EqualValues(t, "20", got.IncomeTax)
		require.EqualValues(t, "20", got.EstimatedTax)
		require.EqualValues(t, 7, got.LotID)
	})

	t.Run("the transaction tax comes off the gain first", func(t *testing.T) {
		got, err := regressive.Tax(lot, opened.AddDate(0, 0, 10))
		require.NoError(t, err)
		require.EqualValues(t, "66", got.IOF, "66% on day 10")
		require.EqualValues(t, "7.65", got.IncomeTax, "22.5% of the 34 left")
		require.EqualValues(t, "73.65", got.EstimatedTax)
	})

	t.Run("the transaction tax ends on day 30", func(t *testing.T) {
		got, err := regressive.Tax(lot, opened.AddDate(0, 0, 29))
		require.NoError(t, err)
		require.EqualValues(t, "3", got.IOF)

		got, err = regressive.Tax(lot, opened.AddDate(0, 0, 30))
		require.NoError(t, err)
		require.EqualValues(t, "0", got.IOF)

		got, err = regressive.Tax(lot, opened)
		require.NoError(t, err)
		require.EqualValues(t, "96", got.IOF, "the day of the purchase counts as the first")
	})

	t.Run("come-cotas is credited against the income tax", func(t *testing.T) {
		paid := lot
		paid.Paid = "10"

		got, err := fixed.Tax(paid, opened.AddDate(0, 0, 400))
		require.NoError(t, err)
		require.EqualValues(t, "10", got.Credit)
		require.EqualValues(t, "7.5", got.IncomeTax, "17.5 less the 10 withheld")

		paid.Paid = "50"

		got, err = fixed.Tax(paid, opened.AddDate(0, 0, 400))
		require.NoError(t, err)
		require.EqualValues(t, "0", got.IncomeTax, "the credit does not turn the tax into a refund")
		require.EqualValues(t, "0", got.EstimatedTax)
	})

	t.Run("a rule without a credit ignores what was paid", func(t *testing.T) {
		paid := lot
		paid.Paid = "10"

		got, err := equity.Tax(paid, opened.AddDate(0, 0, 400))
		require.NoError(t, err)
		require.EqualValues(t, "15", got.EstimatedTax)
	})

	t.Run("a loss owes nothing", func(t *testing.T) {
		loss := lot
		loss.Value = "900"

		got, err := regressive.Tax(loss, opened.AddDate(0, 0, 400))
		require.NoError(t, err)
		require.EqualValues(t, "-100", got.Gain)
		require.EqualValues(t, "0", got.EstimatedTax)
	})

	t.Run("a bad figure is an error", func(t *testing.T) {
		bad := lot
		bad.Value = "x"

		_, err := regressive.Tax(bad, opened.AddDate(0, 0, 400))
		require.ErrorIs(t, err, ErrInvalidInput)
	})
}

func TestAmountHelpers(t *testing.T) {
	a, err := NewAmount("200")
	require.NoError(t, err)

	three, _ := NewAmount("3")
	four, _ := NewAmount("4")

	require.EqualValues(t, "150", a.Ratio(three, four).Text())
	require.Equal(t, 1, a.Sign())
	require.Equal(t, 0, a.Minus(a).Floor().Sign())
	require.EqualValues(t, "0", a.Negated().Floor().Text())

	got, err := a.Percent("22.5")
	require.NoError(t, err)
	require.EqualValues(t, "45", got.Text())

	_, err = a.Percent("x")
	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestNextStep(t *testing.T) {
	rules := DefaultTaxRules()
	regressive, _ := rules.Rule("REGRESSIVE")
	equity, _ := rules.Rule("FUND_EQUITY")
	exempt, _ := rules.Rule("EXEMPT")
	short, _ := rules.Rule("FUND_FIXED_SHORT")

	for name, c := range map[string]struct {
		rule     TaxRule
		held     int
		step     int
		hasStep  bool
		incomeAt string
		iofAt    string
	}{
		"transaction tax ends on the thirtieth day": {regressive, 1, 30, true, "22.5", "0"},
		"just before it":        {regressive, 29, 30, true, "22.5", "0"},
		"first band":            {regressive, 30, 181, true, "20", "0"},
		"last day of a band":    {regressive, 180, 181, true, "20", "0"},
		"first day of the next": {regressive, 181, 361, true, "17.5", "0"},
		"third band":            {regressive, 361, 721, true, "15", "0"},
		"last band":             {regressive, 721, 0, false, "", ""},
		"two bands":             {short, 100, 181, true, "20", "0"},
		"a single band":         {equity, 5, 0, false, "", ""},
		"exempt":                {exempt, 5, 0, false, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			step, ok := c.rule.NextStep(c.held)
			require.Equal(t, c.hasStep, ok)
			require.Equal(t, c.step, step)

			if ok {
				income, iof := c.rule.Rates(step)
				require.EqualValues(t, c.incomeAt, income)
				require.EqualValues(t, c.iofAt, iof)
			}
		})
	}

	income, iof := regressive.Rates(10)
	require.EqualValues(t, "22.5", income)
	require.EqualValues(t, "66", iof, "the table of the tenth day")

	income, iof = exempt.Rates(10)
	require.EqualValues(t, "0", income)
	require.EqualValues(t, "0", iof)
}
