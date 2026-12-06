package postgres

import (
	"context"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

// requireNear checks two decimal texts are equal to within a billionth.
func requireNear(t *testing.T, want string, got decimal.Decimal, why ...any) {
	t.Helper()

	expected, ok := new(big.Rat).SetString(want)
	require.True(t, ok, want)

	actual, ok := new(big.Rat).SetString(string(got))
	require.True(t, ok, "got %q", got)

	difference := new(big.Rat).Sub(expected, actual)
	require.LessOrEqual(t, difference.Abs(difference).Cmp(big.NewRat(1, 1_000_000_000)), 0, "want %s, got %s %v", want, got, why)
}

func value(t *testing.T, store *Store, date string, instrumentID int) domain.Valuation {
	t.Helper()

	got, err := store.GetValuations(context.Background(), day(date), domain.ValuationFilter{InstrumentID: &instrumentID})
	require.NoError(t, err)
	require.Len(t, got, 1)

	return got[0]
}

func record(t *testing.T, store *Store, draft domain.DraftTransaction) domain.Transaction {
	t.Helper()

	result, err := store.RecordTransaction(context.Background(), draft)
	require.NoError(t, err)

	return result.Transaction
}

func register(t *testing.T, store *Store, draft domain.Instrument) domain.Instrument {
	t.Helper()

	got, err := store.RegisterInstrument(context.Background(), draft)
	require.NoError(t, err)

	return got
}

func addPrice(t *testing.T, store *Store, instrumentID int, date, price string, carried bool) {
	t.Helper()

	_, err := store.db.Exec(`INSERT INTO prices (instrument_id, date, price, carried_forward) VALUES ($1, $2, $3::numeric, $4)`,
		instrumentID, date, price, carried)
	require.NoError(t, err)
}

func report(t *testing.T, store *Store, draft domain.ReportedValue) {
	t.Helper()
	require.NoError(t, store.RecordReportedValue(context.Background(), draft))
}

func accrualInstrument(name, class string, terms domain.AccrualTerms) domain.Instrument {
	return domain.Instrument{
		Class: class, Name: name, ValuationMethod: domain.MethodAccrual, TaxCategory: "x",
		TaxBasis: domain.TaxBasisAssumed, Terms: &terms,
	}
}

func TestValueMarked(t *testing.T) {
	store := newTestStore(t)
	asset := etf(t, store)

	lot := record(t, store, event(asset.ID, "PURCHASE", "10", "-1000", "2026-01-02"))
	addPrice(t, store, asset.ID, "2026-03-02", "100.50", false)
	addPrice(t, store, asset.ID, "2026-03-03", "101", true)

	t.Run("units times the price of the day", func(t *testing.T) {
		got := value(t, store, "2026-03-02", asset.ID)
		require.EqualValues(t, "10", got.Units)
		requireNear(t, "1005", got.GrossValue)
		require.True(t, got.ValueDate.Equal(day("2026-03-02")))
		require.False(t, got.CarriedForward)
		require.Empty(t, got.Incomplete)
		require.Equal(t, domain.MethodMarked, got.Method)
	})

	t.Run("a quota repeated by the source is carried forward", func(t *testing.T) {
		got := value(t, store, "2026-03-03", asset.ID)
		requireNear(t, "1010", got.GrossValue)
		require.True(t, got.CarriedForward)
	})

	t.Run("the last price is kept and flagged on a day without one", func(t *testing.T) {
		got := value(t, store, "2026-03-05", asset.ID)
		requireNear(t, "1010", got.GrossValue)
		require.True(t, got.ValueDate.Equal(day("2026-03-03")))
		require.True(t, got.CarriedForward)
		require.Empty(t, got.Incomplete)
	})

	t.Run("a stale price is flagged", func(t *testing.T) {
		got := value(t, store, "2026-03-20", asset.ID)
		require.Equal(t, []string{"the price is 17 days old"}, got.Incomplete)
		requireNear(t, "1010", got.GrossValue)
	})

	t.Run("no price yet", func(t *testing.T) {
		got := value(t, store, "2026-02-01", asset.ID)
		require.Empty(t, got.GrossValue)
		require.Equal(t, []string{"no price on or before the date"}, got.Incomplete)
	})

	t.Run("units follow the ledger as of the date", func(t *testing.T) {
		sale := event(asset.ID, "SALE", "-4", "400", "2026-03-04")
		sale.LotID = lot.LotID
		record(t, store, sale)

		require.EqualValues(t, "10", value(t, store, "2026-03-03", asset.ID).Units)
		got := value(t, store, "2026-03-04", asset.ID)
		require.EqualValues(t, "6", got.Units)
		requireNear(t, "606", got.GrossValue)
	})

	t.Run("a closed holding is worth zero without a price", func(t *testing.T) {
		rest := event(asset.ID, "SALE", "-6", "600", "2026-03-06")
		rest.LotID = lot.LotID
		record(t, store, rest)

		got := value(t, store, "2026-03-31", asset.ID)
		require.EqualValues(t, "0", got.GrossValue)
		require.Empty(t, got.Incomplete)
	})
}

func TestValueManual(t *testing.T) {
	store := newTestStore(t)

	note := register(t, store, domain.Instrument{
		Class: domain.ClassStructuredNote, Name: "Note", ValuationMethod: domain.MethodManual, TaxCategory: "regressive",
		TaxBasis: domain.TaxBasisAssumed, Reference: "IBOV",
	})
	record(t, store, event(note.ID, "PURCHASE", "0", "-5000", "2026-01-02"))

	require.Equal(t, []string{"no reported value on or before the date"}, value(t, store, "2026-01-05", note.ID).Incomplete)

	report(t, store, domain.ReportedValue{InstrumentID: note.ID, Date: day("2026-01-10"), GrossValue: "5123.45"})
	report(t, store, domain.ReportedValue{InstrumentID: note.ID, Date: day("2026-01-10"), GrossValue: "5100", Notes: "corrected"})

	got := value(t, store, "2026-01-10", note.ID)
	requireNear(t, "5100", got.GrossValue)
	require.False(t, got.CarriedForward, "a correction replaced the report")
	require.Empty(t, got.Incomplete)

	got = value(t, store, "2026-01-15", note.ID)
	require.True(t, got.CarriedForward)
	require.True(t, got.ValueDate.Equal(day("2026-01-10")))
	require.Empty(t, got.Incomplete)

	got = value(t, store, "2026-02-15", note.ID)
	require.Equal(t, []string{"the reported value is 36 days old"}, got.Incomplete)

	t.Run("a manual debt is negative", func(t *testing.T) {
		debt := register(t, store, domain.Instrument{
			Class: domain.ClassLiability, Name: "Debt", ValuationMethod: domain.MethodManual, TaxCategory: "none",
			TaxBasis: domain.TaxBasisDocumented, AgainstInstrumentID: note.ID,
		})
		record(t, store, event(debt.ID, "BORROW", "0", "2000", "2026-01-02"))
		report(t, store, domain.ReportedValue{InstrumentID: debt.ID, Date: day("2026-01-10"), GrossValue: "2050"})

		requireNear(t, "-2050", value(t, store, "2026-01-10", debt.ID).GrossValue)
	})
}

func TestValueAccrualCDI(t *testing.T) {
	store := newTestStore(t)
	seedRates(t, store, "CDI", "0.05", "2026-01-01", "2026-03-31")

	deposit := register(t, store, accrualInstrument("CDB", domain.ClassBankFixed, domain.AccrualTerms{
		IndexName: "CDI", IndexPercent: "110", IssueDate: day("2026-01-02"),
	}))
	lot := record(t, store, event(deposit.ID, "PURCHASE", "0", "-1000", "2026-01-02"))

	t.Run("the principal grown over the business days", func(t *testing.T) {
		got := value(t, store, "2026-02-02", deposit.ID)
		requireNear(t, "1011.613746827440543459", got.GrossValue) // 1000 x (1 + 0.05% x 110%) ^ 21
		require.True(t, got.ValueDate.Equal(day("2026-01-30")), "the last business day counted")
		require.False(t, got.CarriedForward)
		require.Empty(t, got.Incomplete)
	})

	t.Run("the day of the purchase is worth the principal", func(t *testing.T) {
		requireNear(t, "1000", value(t, store, "2026-01-02", deposit.ID).GrossValue)
	})

	t.Run("a redemption leaves the rest growing", func(t *testing.T) {
		redeem := event(deposit.ID, "REDEMPTION", "0", "400", "2026-01-20")
		redeem.LotID = lot.LotID
		record(t, store, redeem)

		requireNear(t, "609.629385232626090975", value(t, store, "2026-02-02", deposit.ID).GrossValue)
	})

	t.Run("missing rates are flagged, not guessed", func(t *testing.T) {
		_, err := store.db.Exec(`DELETE FROM index_rates WHERE date IN ('2026-02-04', '2026-02-05')`)
		require.NoError(t, err)

		got := value(t, store, "2026-02-10", deposit.ID)
		require.Equal(t, []string{"2 rates are missing"}, got.Incomplete)
		require.NotEmpty(t, got.GrossValue)
	})
}

func TestValueAccrualUnpublishedRates(t *testing.T) {
	store := newTestStore(t)
	// the series stops on Thursday 2026-02-05, as when the next days are not yet published
	seedRates(t, store, "CDI", "0.05", "2026-01-01", "2026-02-05")

	deposit := register(t, store, accrualInstrument("CDB", domain.ClassBankFixed, domain.AccrualTerms{
		IndexName: "CDI", IndexPercent: "100", IssueDate: day("2026-01-02"),
	}))
	record(t, store, event(deposit.ID, "PURCHASE", "0", "-1000", "2026-01-02"))

	t.Run("days within the limit after the latest rate are not missing", func(t *testing.T) {
		got := value(t, store, "2026-02-08", deposit.ID)
		require.Empty(t, got.Incomplete)
		require.True(t, got.ValueDate.Equal(day("2026-02-05")), "the value rests on the latest rate")
	})

	t.Run("days past the limit are missing", func(t *testing.T) {
		got := value(t, store, "2026-02-10", deposit.ID)
		require.Equal(t, []string{"2 rates are missing"}, got.Incomplete)
		require.NotEmpty(t, got.GrossValue)
	})
}

func TestValueAccrualFixedAndIPCA(t *testing.T) {
	store := newTestStore(t)

	fixed := register(t, store, accrualInstrument("Fixed", domain.ClassBankFixed, domain.AccrualTerms{
		IndexName: "FIXED", SpreadRate: "10", IssueDate: day("2026-01-02"), MaturityDate: day("2026-03-02"),
	}))
	record(t, store, event(fixed.ID, "PURCHASE", "0", "-1000", "2026-01-02"))

	got := value(t, store, "2026-03-02", fixed.ID)
	requireNear(t, "1014.859708759384576007", got.GrossValue) // 1000 x 1.10 ^ (39 / 252)
	require.Empty(t, got.Incomplete, "a fixed rate needs no index")

	requireNear(t, "1014.859708759384576007", value(t, store, "2026-06-01", fixed.ID).GrossValue)
	require.True(t, value(t, store, "2026-06-01", fixed.ID).ValueDate.Before(day("2026-03-02")), "accrual stops at the due date")

	inflation := register(t, store, accrualInstrument("IPCA bond", domain.ClassCreditSecurity, domain.AccrualTerms{
		IndexName: "IPCA", SpreadRate: "6", IssueDate: day("2026-01-15"),
	}))
	record(t, store, event(inflation.ID, "PURCHASE", "0", "-1000", "2026-01-15"))

	_, err := store.UpsertRates(context.Background(), []domain.Rate{
		{IndexName: "IPCA", Date: day("2025-12-01"), Value: "0.5"},
		{IndexName: "IPCA", Date: day("2026-01-01"), Value: "0.4"},
	})
	require.NoError(t, err)

	got = value(t, store, "2026-03-10", inflation.ID)
	requireNear(t, "1017.454268653798538142", got.GrossValue) // 1000 x 1.005 x 1.004 x 1.06 ^ (36 / 252)
	require.Empty(t, got.Incomplete)

	got = value(t, store, "2026-04-10", inflation.ID)
	require.Equal(t, []string{"1 rates are missing"}, got.Incomplete, "the February figure is not published")
}

func TestValueLiabilityAndYieldAtPurchase(t *testing.T) {
	store := newTestStore(t)
	seedRates(t, store, "CDI", "0.05", "2026-01-01", "2026-03-31")

	note := register(t, store, domain.Instrument{
		Class: domain.ClassStructuredNote, Name: "Note", ValuationMethod: domain.MethodManual, TaxCategory: "regressive",
		TaxBasis: domain.TaxBasisAssumed,
	})
	debt := register(t, store, domain.Instrument{
		Class: domain.ClassLiability, Name: "Credit line", ValuationMethod: domain.MethodAccrual, TaxCategory: "none",
		TaxBasis: domain.TaxBasisDocumented, AgainstInstrumentID: note.ID,
		Terms: &domain.AccrualTerms{IndexName: "CDI", IndexPercent: "120", IssueDate: day("2026-01-05")},
	})

	lot := record(t, store, event(debt.ID, "BORROW", "0", "5000", "2026-01-05"))
	repay := event(debt.ID, "REPAYMENT", "0", "-1000", "2026-01-20")
	repay.LotID = lot.LotID
	record(t, store, repay)

	got := value(t, store, "2026-02-02", debt.ID)
	requireNear(t, "-4054.930256185257606314", got.GrossValue)
	require.Equal(t, domain.ClassLiability, got.Class)

	t.Run("the yield at purchase replaces the contract spread", func(t *testing.T) {
		bond := register(t, store, accrualInstrument("CRA", domain.ClassCreditSecurity, domain.AccrualTerms{
			IndexName: "CDI", SpreadRate: "2", IssueDate: day("2025-06-01"),
		}))
		purchase := event(bond.ID, "PURCHASE", "0", "-2000", "2026-01-02")
		purchase.YieldAtPurchase = "3"
		opened := record(t, store, purchase)

		coupon := event(bond.ID, "COUPON", "0", "100", "2026-02-02") // names no lot: there is only one
		record(t, store, coupon)

		got := value(t, store, "2026-03-02", bond.ID)
		requireNear(t, "1947.606330416931914929", got.GrossValue)
		require.Empty(t, got.Incomplete)

		second := record(t, store, event(bond.ID, "PURCHASE", "0", "-500", "2026-01-20")) // before the coupon
		require.NotEqual(t, opened.LotID, second.LotID)

		got = value(t, store, "2026-03-02", bond.ID)
		require.Equal(t, []string{"1 coupons name no lot and the holding has several"}, got.Incomplete)
	})
}

func TestValueReportedPairAndCurveCheck(t *testing.T) {
	store := newTestStore(t)
	seedRates(t, store, "CDI", "0.05", "2026-01-01", "2026-03-31")

	bond := register(t, store, accrualInstrument("CRA", domain.ClassCreditSecurity, domain.AccrualTerms{
		IndexName: "CDI", SpreadRate: "3", IssueDate: day("2025-06-01"),
	}))
	record(t, store, event(bond.ID, "PURCHASE", "0", "-2000", "2026-01-02"))

	require.Nil(t, value(t, store, "2026-03-02", bond.ID).CurveCheck, "no report, nothing to compare")

	report(t, store, domain.ReportedValue{InstrumentID: bond.ID, Date: day("2026-02-02"), GrossValue: "2026.00", MarketValue: "1850"})

	got := value(t, store, "2026-03-02", bond.ID)
	require.NotNil(t, got.CurveCheck)
	require.True(t, got.CurveCheck.Date.Equal(day("2026-02-02")))
	requireNear(t, "2026", got.CurveCheck.Reported)
	requireNear(t, "2026.089924239433095690", got.CurveCheck.Computed) // 2000 grown at CDI and 3% to the report
	requireNear(t, "1850", got.MarketValue)
	require.NotEmpty(t, got.GrossValue, "the value is still the one the terms give")
}

func TestGetValuationsSelection(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)

	none, err := store.GetValuations(ctx, day("2026-03-01"), domain.ValuationFilter{})
	require.NoError(t, err)
	require.NotNil(t, none)
	require.Empty(t, none)

	_, err = store.GetValuations(ctx, day("0001-01-01"), domain.ValuationFilter{})
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	asset := etf(t, store)
	record(t, store, event(asset.ID, "PURCHASE", "1", "-100", "2026-02-02"))
	addPrice(t, store, asset.ID, "2026-02-27", "100", false)

	note := register(t, store, domain.Instrument{
		Class: domain.ClassStructuredNote, Name: "A note", ValuationMethod: domain.MethodManual, TaxCategory: "x",
		TaxBasis: domain.TaxBasisAssumed,
	})
	record(t, store, event(note.ID, "PURCHASE", "0", "-100", "2026-02-10"))

	register(t, store, domain.Instrument{
		Class: domain.ClassStructuredNote, Name: "Never bought", ValuationMethod: domain.MethodManual, TaxCategory: "x",
		TaxBasis: domain.TaxBasisAssumed,
	})

	all, err := store.GetValuations(ctx, day("2026-02-28"), domain.ValuationFilter{})
	require.NoError(t, err)
	require.Len(t, all, 2, "only what is held")
	require.Equal(t, []int{note.ID, asset.ID}, []int{all[0].InstrumentID, all[1].InstrumentID}, "ordered by name")

	early, err := store.GetValuations(ctx, day("2026-02-05"), domain.ValuationFilter{})
	require.NoError(t, err)
	require.Len(t, early, 1, "the note is bought later")
}

func TestRecordReportedValueRules(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)

	asset := etf(t, store)
	note := register(t, store, domain.Instrument{
		Class: domain.ClassStructuredNote, Name: "Note", ValuationMethod: domain.MethodManual, TaxCategory: "x",
		TaxBasis: domain.TaxBasisAssumed,
	})

	require.ErrorIs(t, store.RecordReportedValue(ctx, domain.ReportedValue{InstrumentID: asset.ID, Date: day("2026-01-01"), GrossValue: "1"}), domain.ErrInvalidInput)
	require.ErrorIs(t, store.RecordReportedValue(ctx, domain.ReportedValue{InstrumentID: note.ID, Date: day("2026-01-01"), GrossValue: "1", MarketValue: "1"}), domain.ErrInvalidInput)
	require.ErrorIs(t, store.RecordReportedValue(ctx, domain.ReportedValue{InstrumentID: note.ID, Date: day("2026-01-01"), GrossValue: "-1"}), domain.ErrInvalidInput)
	require.ErrorIs(t, store.RecordReportedValue(ctx, domain.ReportedValue{InstrumentID: 99999, Date: day("2026-01-01"), GrossValue: "1"}), domain.ErrInstrumentNotFound)
}
