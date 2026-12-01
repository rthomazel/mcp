package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/decimal"
)

func date(value string) time.Time {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}

	return parsed
}

func decimalOf(value string) decimal.Decimal { return decimal.Decimal(value) }

func listed() Instrument {
	return Instrument{
		Class: ClassListed, Name: "ETF", ValuationMethod: MethodMarked, TaxCategory: "ETF",
		TaxBasis: TaxBasisAssumed, Ticker: "abcd11",
	}
}

func bank() Instrument {
	return Instrument{
		Class: ClassBankFixed, Name: "CDB", ValuationMethod: MethodAccrual, TaxCategory: "REGRESSIVE",
		TaxBasis: TaxBasisDocumented,
		Terms:    &AccrualTerms{IndexName: "cdi", IndexPercent: "110", IssueDate: date("2026-01-02")},
	}
}

func TestInstrumentNormalize(t *testing.T) {
	got := Instrument{
		Class: " fund ", Name: " Fund ", ValuationMethod: "marked", TaxCategory: "x", TaxBasis: "assumed",
		CNPJ: "12.345.678/0001-95", MaturityClass: "long", Subclass: " A ", Reference: " ref ",
	}.Normalize()

	require.Equal(t, "FUND", got.Class)
	require.Equal(t, "Fund", got.Name)
	require.Equal(t, "MARKED", got.ValuationMethod)
	require.Equal(t, "X", got.TaxCategory)
	require.Equal(t, "ASSUMED", got.TaxBasis)
	require.Equal(t, "12345678000195", got.CNPJ)
	require.Equal(t, "LONG", got.MaturityClass)
	require.Equal(t, "A", got.Subclass)
	require.Equal(t, "ref", got.Reference)
	require.Equal(t, "ABCD11", listed().Normalize().Ticker)
	require.Equal(t, "CDI", bank().Normalize().Terms.IndexName)
	require.Equal(t, CouponNone, bank().Normalize().Terms.CouponFrequency)
}

func TestInstrumentValidate(t *testing.T) {
	fund := Instrument{
		Class: ClassFund, Name: "Fund", ValuationMethod: MethodMarked, TaxCategory: "FUND",
		TaxBasis: TaxBasisUnknown, CNPJ: "12345678000195", Subclass: "A", MaturityClass: "LONG",
	}
	plan := Instrument{
		Class: ClassPensionPlan, Name: "Plan", ValuationMethod: MethodManual, TaxCategory: "VGBL",
		TaxBasis: TaxBasisUnknown,
	}
	note := Instrument{
		Class: ClassStructuredNote, Name: "Note", ValuationMethod: MethodManual, TaxCategory: "REGRESSIVE",
		TaxBasis: TaxBasisAssumed, Reference: "IBOV",
	}
	debt := Instrument{
		Class: ClassLiability, Name: "Debt", ValuationMethod: MethodAccrual, TaxCategory: "NONE",
		TaxBasis: TaxBasisDocumented, AgainstInstrumentID: 3,
		Terms: &AccrualTerms{IndexName: IndexCDI, IndexPercent: "100", SpreadRate: "1.5", IssueDate: date("2026-01-02")},
	}

	for name, draft := range map[string]Instrument{
		"listed": listed().Normalize(), "bank": bank().Normalize(), "fund": fund, "plan": plan, "note": note,
		"debt": debt.Normalize(),
	} {
		t.Run("valid "+name, func(t *testing.T) { require.NoError(t, draft.Validate()) })
	}

	t.Run("valid marked plan with a CNPJ", func(t *testing.T) {
		marked := plan
		marked.ValuationMethod = MethodMarked
		marked.CNPJ = "12345678000195"
		require.NoError(t, marked.Validate())
	})

	t.Run("valid credit security valued by report with terms", func(t *testing.T) {
		credit := Instrument{
			Class: ClassCreditSecurity, Name: "CRA", ValuationMethod: MethodManual, TaxCategory: "EXEMPT",
			TaxBasis: TaxBasisAssumed, Terms: bank().Normalize().Terms,
		}
		require.NoError(t, credit.Validate())
	})

	invalid := map[string]func(*Instrument){
		"empty name":             func(i *Instrument) { i.Name = "" },
		"empty tax category":     func(i *Instrument) { i.TaxCategory = "" },
		"unknown class":          func(i *Instrument) { i.Class = "STOCK" },
		"method not for class":   func(i *Instrument) { i.ValuationMethod = MethodManual },
		"unknown method":         func(i *Instrument) { i.ValuationMethod = "GUESS" },
		"unknown tax basis":      func(i *Instrument) { i.TaxBasis = "" },
		"missing ticker":         func(i *Instrument) { i.Ticker = "" },
		"cnpj on listed":         func(i *Instrument) { i.CNPJ = "12345678000195" },
		"maturity class":         func(i *Instrument) { i.MaturityClass = "LONG" },
		"reference on marked":    func(i *Instrument) { i.Reference = "IBOV" },
		"against on listed":      func(i *Instrument) { i.AgainstInstrumentID = 1 },
		"terms on marked":        func(i *Instrument) { i.Terms = bank().Normalize().Terms },
		"invalid terms are used": nil,
	}

	for name, mutate := range invalid {
		if mutate == nil {
			continue
		}

		t.Run("invalid "+name, func(t *testing.T) {
			draft := listed().Normalize()
			mutate(&draft)
			require.ErrorIs(t, draft.Validate(), ErrInvalidInput)
		})
	}

	t.Run("invalid fund identity", func(t *testing.T) {
		for _, mutate := range []func(*Instrument){
			func(i *Instrument) { i.CNPJ = "" },
			func(i *Instrument) { i.CNPJ = "123" },
			func(i *Instrument) { i.Ticker = "ABCD11" },
		} {
			draft := fund
			mutate(&draft)
			require.ErrorIs(t, draft.Validate(), ErrInvalidInput)
		}
	})

	t.Run("invalid subclass without a CNPJ", func(t *testing.T) {
		draft := plan
		draft.Subclass = "A"
		require.ErrorIs(t, draft.Validate(), ErrInvalidInput)
	})

	t.Run("invalid accrual without terms", func(t *testing.T) {
		draft := bank().Normalize()
		draft.Terms = nil
		require.ErrorIs(t, draft.Validate(), ErrInvalidInput)
	})

	t.Run("invalid terms are reported", func(t *testing.T) {
		draft := bank().Normalize()
		draft.Terms.IndexName = "DI"
		require.ErrorIs(t, draft.Validate(), ErrInvalidInput)
	})
}
