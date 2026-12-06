package postgres

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

func fund(t *testing.T, store *Store, category, basis string) domain.Instrument {
	t.Helper()

	return register(t, store, domain.Instrument{
		Class: domain.ClassFund, Name: "Fund " + category, ValuationMethod: domain.MethodMarked, TaxCategory: category,
		TaxBasis: basis, CNPJ: "00832435000100",
	})
}

func TestNetOfAnEquityFundIsTaxedLotByLot(t *testing.T) {
	store := newTestStore(t)
	asset := fund(t, store, "FUND_EQUITY", domain.TaxBasisAssumed)

	record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))
	record(t, store, event(asset.ID, "PURCHASE", "10", "-1600", "2026-02-02"))
	addPrice(t, store, asset.ID, "2026-03-02", "130", false)

	got := value(t, store, "2026-03-02", asset.ID)
	requireNear(t, "2600", got.GrossValue)
	require.Len(t, got.Lots, 2)
	requireNear(t, "300", got.Lots[0].Gain)
	requireNear(t, "-300", got.Lots[1].Gain)
	requireNear(t, "45", got.EstimatedTax, "15% of the winning lot alone; the loss does not reduce it")
	requireNear(t, "2555", got.NetValue)
	require.Empty(t, got.NetWithheld)
}

func TestNetAfterAPartialSaleKeepsTheCostOfTheUnitsLeft(t *testing.T) {
	store := newTestStore(t)
	asset := fund(t, store, "FUND_EQUITY", domain.TaxBasisAssumed)

	lot := record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))
	sale := event(asset.ID, "SALE", "-4", "400", "2026-02-02")
	sale.LotID = lot.LotID
	record(t, store, sale)
	addPrice(t, store, asset.ID, "2026-03-02", "130", false)

	got := value(t, store, "2026-03-02", asset.ID)
	requireNear(t, "780", got.GrossValue)
	requireNear(t, "180", got.Lots[0].Gain, "6 units worth 780 against 600 of cost")
	requireNear(t, "27", got.EstimatedTax)
	requireNear(t, "753", got.NetValue)
}

func TestNetOfABankDepositUsesTheBandOfTheDaysHeld(t *testing.T) {
	store := newTestStore(t)
	deposit := accrualInstrument("CDB", domain.ClassBankFixed, domain.AccrualTerms{
		IndexName: domain.IndexFixed, IndexPercent: "100", SpreadRate: "12", IssueDate: day("2026-01-02"),
	})
	deposit.TaxCategory = "regressive"
	cdb := register(t, store, deposit)

	record(t, store, event(cdb.ID, "PURCHASE", "0", "-1000", "2026-01-02"))

	got := value(t, store, "2026-07-30", cdb.ID)
	require.Len(t, got.Lots, 1)
	require.Equal(t, 209, got.Lots[0].DaysHeld)

	gain := new(big.Rat)
	gross, ok := new(big.Rat).SetString(string(got.GrossValue))
	require.True(t, ok)
	gain.Sub(gross, big.NewRat(1000, 1))
	require.Equal(t, 1, gain.Sign())

	// 20% from 181 to 360 days
	want := new(big.Rat).Mul(gain, big.NewRat(20, 100))
	requireNear(t, want.FloatString(12), got.EstimatedTax)
	requireNear(t, new(big.Rat).Sub(gross, want).FloatString(12), got.NetValue)
}

func TestNetIsGrossWhereTheCategoryIsExemptOrTheHoldingIsADebt(t *testing.T) {
	store := newTestStore(t)

	lca := register(t, store, domain.Instrument{
		Class: domain.ClassBankFixed, Name: "LCA", ValuationMethod: domain.MethodManual, TaxCategory: "exempt",
		TaxBasis: domain.TaxBasisDocumented,
	})
	record(t, store, event(lca.ID, "PURCHASE", "0", "-1000", "2026-01-02"))
	report(t, store, domain.ReportedValue{InstrumentID: lca.ID, Date: day("2026-03-02"), GrossValue: "1050"})

	got := value(t, store, "2026-03-02", lca.ID)
	require.EqualValues(t, "0", got.EstimatedTax)
	requireNear(t, "1050", got.NetValue)

	debt := register(t, store, domain.Instrument{
		Class: domain.ClassLiability, Name: "Credit line", ValuationMethod: domain.MethodManual, TaxCategory: "none",
		TaxBasis: domain.TaxBasisDocumented,
	})
	record(t, store, event(debt.ID, "BORROW", "0", "5000", "2026-01-02"))
	report(t, store, domain.ReportedValue{InstrumentID: debt.ID, Date: day("2026-03-02"), GrossValue: "5100"})

	got = value(t, store, "2026-03-02", debt.ID)
	requireNear(t, "-5100", got.GrossValue)
	requireNear(t, "-5100", got.NetValue, "a debt owes no tax")
}

func TestComeCotasIsCreditedAgainstTheIncomeTax(t *testing.T) {
	store := newTestStore(t)
	asset := fund(t, store, "FUND_FIXED_LONG", domain.TaxBasisAssumed)

	lot := record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))
	addPrice(t, store, asset.ID, "2026-05-29", "110", false)

	cut := event(asset.ID, "QUOTA_CUT", "-0.2", "0", "2026-05-29")
	cut.LotID = lot.LotID
	record(t, store, cut)
	addPrice(t, store, asset.ID, "2026-12-01", "120", false)

	got := value(t, store, "2026-12-01", asset.ID)
	requireNear(t, "1176", got.GrossValue, "9.8 units at 120")
	require.Len(t, got.Lots, 1)
	requireNear(t, "198", got.Lots[0].Gain, "1176 plus the 22 taken, less the 1000 cost")
	requireNear(t, "22", got.Lots[0].Credit)
	requireNear(t, "17.6", got.EstimatedTax, "20% of 198 for 333 days, less the 22 already withheld")
	requireNear(t, "1158.4", got.NetValue)
}

func TestPastComeCotasAsTaxCreditsTheLotWithoutMovingUnits(t *testing.T) {
	store := newTestStore(t)
	asset := fund(t, store, "FUND_FIXED_LONG", domain.TaxBasisAssumed)

	lot := record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))

	paid := event(asset.ID, "TAX", "0", "-5", "2026-05-29")
	paid.LotID = lot.LotID
	record(t, store, paid)
	addPrice(t, store, asset.ID, "2026-12-01", "120", false)

	got := value(t, store, "2026-12-01", asset.ID)
	requireNear(t, "1200", got.GrossValue, "the units are untouched")
	require.Len(t, got.Lots, 1)
	requireNear(t, "200", got.Lots[0].Gain)
	requireNear(t, "5", got.Lots[0].Credit)
	requireNear(t, "35", got.EstimatedTax, "20% of 200, less the 5 already withheld")
}

func TestNetIsWithheldAndSaysWhy(t *testing.T) {
	store := newTestStore(t)

	t.Run("a category with no rule", func(t *testing.T) {
		asset := etf(t, store)
		record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))
		addPrice(t, store, asset.ID, "2026-03-02", "110", false)

		got := value(t, store, "2026-03-02", asset.ID)
		requireNear(t, "1100", got.GrossValue)
		require.Empty(t, got.NetValue)
		require.Empty(t, got.EstimatedTax)
		require.Empty(t, got.Lots)
		require.Equal(t, "there is no tax rule for the category ETF", got.NetWithheld)
	})

	t.Run("an unknown tax basis", func(t *testing.T) {
		asset := register(t, store, domain.Instrument{
			Class: domain.ClassFund, Name: "Unknown", ValuationMethod: domain.MethodMarked, TaxCategory: "FUND_EQUITY",
			TaxBasis: domain.TaxBasisUnknown, CNPJ: "11111111000111",
		})
		record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))
		addPrice(t, store, asset.ID, "2026-03-02", "110", false)

		require.Equal(t, "the tax basis of the instrument is unknown", value(t, store, "2026-03-02", asset.ID).NetWithheld)
	})

	t.Run("no price", func(t *testing.T) {
		asset := register(t, store, domain.Instrument{
			Class: domain.ClassFund, Name: "No price", ValuationMethod: domain.MethodMarked, TaxCategory: "FUND_EQUITY",
			TaxBasis: domain.TaxBasisAssumed, CNPJ: "22222222000122",
		})
		record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))

		got := value(t, store, "2026-03-02", asset.ID)
		require.Empty(t, got.GrossValue)
		require.Equal(t, "there is no gross value", got.NetWithheld)
	})

	t.Run("a come-cotas with no quota on its day", func(t *testing.T) {
		asset := register(t, store, domain.Instrument{
			Class: domain.ClassFund, Name: "Cut", ValuationMethod: domain.MethodMarked, TaxCategory: "FUND_FIXED_LONG",
			TaxBasis: domain.TaxBasisAssumed, CNPJ: "33333333000133",
		})
		lot := record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))
		cut := event(asset.ID, "QUOTA_CUT", "-0.2", "0", "2026-05-29")
		cut.LotID = lot.LotID
		record(t, store, cut)
		addPrice(t, store, asset.ID, "2026-06-01", "110", false)

		require.Equal(t, "a come-cotas has no quota on its date", value(t, store, "2026-06-01", asset.ID).NetWithheld)
	})

	t.Run("a reported value is taxed against lot cost", func(t *testing.T) {
		note := register(t, store, domain.Instrument{
			Class: domain.ClassStructuredNote, Name: "Note", ValuationMethod: domain.MethodManual, TaxCategory: "regressive",
			TaxBasis: domain.TaxBasisAssumed,
		})
		record(t, store, event(note.ID, "PURCHASE", "0", "-1000", "2026-01-02"))
		report(t, store, domain.ReportedValue{InstrumentID: note.ID, Date: day("2026-03-02"), GrossValue: "1100"})

		got := value(t, store, "2026-03-02", note.ID)
		require.Empty(t, got.NetWithheld)
		require.Equal(t, "22.5", string(got.EstimatedTax))
	})

	t.Run("an accrual lot that paid out", func(t *testing.T) {
		deposit := accrualInstrument("Paying", domain.ClassBankFixed, domain.AccrualTerms{
			IndexName: domain.IndexFixed, IndexPercent: "100", SpreadRate: "12", IssueDate: day("2026-01-02"),
		})
		deposit.TaxCategory = "regressive"
		bond := register(t, store, deposit)

		lot := record(t, store, event(bond.ID, "PURCHASE", "0", "-1000", "2026-01-02"))
		payout := event(bond.ID, "AMORTIZATION", "0", "100", "2026-03-02")
		payout.LotID = lot.LotID
		record(t, store, payout)

		got := value(t, store, "2026-07-30", bond.ID)
		require.NotEmpty(t, got.GrossValue)
		require.Empty(t, got.NetWithheld)
		require.NotEmpty(t, got.EstimatedTax)
	})
}
