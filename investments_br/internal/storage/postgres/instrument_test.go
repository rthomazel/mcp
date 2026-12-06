package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/db"
	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/pgdb"
	"github.com/rthomazel/mcp/pkg/pgtest"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()

	handle := pgtest.NewDB(t)
	require.NoError(t, pgdb.Migrate(handle.DB, db.Migrations, "migrations"))

	return &Store{db: handle, settings: domain.ValuationSettings{StalePriceDays: 5, StaleReportDays: 10, StaleRateDays: 3, TaxRules: domain.DefaultTaxRules()}}
}

func day(value string) time.Time {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}

	return parsed
}

func cdb() domain.Instrument {
	return domain.Instrument{
		Class: domain.ClassBankFixed, Name: "CDB bank", ValuationMethod: domain.MethodAccrual, TaxCategory: "regressive",
		TaxBasis: domain.TaxBasisDocumented,
		Terms: &domain.AccrualTerms{
			IndexName: "cdi", IndexPercent: "110.5", IssueDate: day("2026-01-02"), MaturityDate: day("2028-01-02"),
			FaceValue: "1000.00", CouponFrequency: domain.CouponMonthly, CouponDay: 15,
		},
	}
}

func TestRegisterInstrument(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)

	t.Run("listed has no terms", func(t *testing.T) {
		got, err := store.RegisterInstrument(ctx, domain.Instrument{
			Class: domain.ClassListed, Name: "ETF", ValuationMethod: domain.MethodMarked, TaxCategory: "etf",
			TaxBasis: domain.TaxBasisAssumed, Ticker: "abcd11",
		})
		require.NoError(t, err)
		require.NotZero(t, got.ID)
		require.Equal(t, "ABCD11", got.Ticker)
		require.Equal(t, "ETF", got.TaxCategory)
		require.Nil(t, got.Terms)
		require.Zero(t, got.AgainstInstrumentID)
	})

	t.Run("accrual round trips its terms", func(t *testing.T) {
		got, err := store.RegisterInstrument(ctx, cdb())
		require.NoError(t, err)
		require.Equal(t, domain.AccrualTerms{
			IndexName: "CDI", IndexPercent: "110.5", SpreadRate: "0", IssueDate: day("2026-01-02"),
			MaturityDate: day("2028-01-02"), FaceValue: "1000.00", CouponFrequency: domain.CouponMonthly,
			CouponDay: 15, Amortization: domain.AmortizationBullet,
		}, *got.Terms)

		read, err := store.GetInstrument(ctx, got.ID)
		require.NoError(t, err)
		require.Equal(t, got, read)
	})

	t.Run("open ended terms keep nulls", func(t *testing.T) {
		draft := cdb()
		draft.Name = "Cash"
		draft.Terms = &domain.AccrualTerms{IndexName: "CDI", IssueDate: day("2026-01-02")}

		got, err := store.RegisterInstrument(ctx, draft)
		require.NoError(t, err)
		require.True(t, got.Terms.MaturityDate.IsZero())
		require.Empty(t, got.Terms.FaceValue)
		require.Zero(t, got.Terms.CouponDay)
		require.Equal(t, domain.CouponNone, got.Terms.CouponFrequency)
	})

	t.Run("fund with a subclass, once per subclass", func(t *testing.T) {
		fund := domain.Instrument{
			Class: domain.ClassFund, Name: "Fund A", ValuationMethod: domain.MethodMarked, TaxCategory: "fund",
			TaxBasis: domain.TaxBasisUnknown, CNPJ: "12.345.678/0001-95", Subclass: "A", MaturityClass: "long",
		}

		got, err := store.RegisterInstrument(ctx, fund)
		require.NoError(t, err)
		require.Equal(t, "12345678000195", got.CNPJ)

		_, err = store.RegisterInstrument(ctx, fund)
		require.ErrorIs(t, err, domain.ErrInstrumentExists)

		fund.Subclass = "B"
		_, err = store.RegisterInstrument(ctx, fund)
		require.NoError(t, err)
	})

	t.Run("a taken ticker", func(t *testing.T) {
		_, err := store.RegisterInstrument(ctx, domain.Instrument{
			Class: domain.ClassListed, Name: "Other", ValuationMethod: domain.MethodMarked, TaxCategory: "etf",
			TaxBasis: domain.TaxBasisAssumed, Ticker: "ABCD11",
		})
		require.ErrorIs(t, err, domain.ErrInstrumentExists)
	})

	t.Run("invalid input stores nothing", func(t *testing.T) {
		draft := cdb()
		draft.Name = "Bad"
		draft.Terms.IndexName = "DI"

		_, err := store.RegisterInstrument(ctx, draft)
		require.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("a liability against an asset", func(t *testing.T) {
		asset, err := store.RegisterInstrument(ctx, domain.Instrument{
			Class: domain.ClassStructuredNote, Name: "Note", ValuationMethod: domain.MethodManual, TaxCategory: "regressive",
			TaxBasis: domain.TaxBasisAssumed, Reference: "ibov",
		})
		require.NoError(t, err)
		require.Equal(t, "ibov", asset.Reference)

		debt := domain.Instrument{
			Class: domain.ClassLiability, Name: "Credit line", ValuationMethod: domain.MethodAccrual, TaxCategory: "none",
			TaxBasis: domain.TaxBasisDocumented, AgainstInstrumentID: asset.ID,
			Terms: &domain.AccrualTerms{IndexName: "CDI", IndexPercent: "120", IssueDate: day("2026-01-02")},
		}

		got, err := store.RegisterInstrument(ctx, debt)
		require.NoError(t, err)
		require.Equal(t, asset.ID, got.AgainstInstrumentID)

		debt.Name = "Debt on debt"
		debt.AgainstInstrumentID = got.ID
		_, err = store.RegisterInstrument(ctx, debt)
		require.ErrorIs(t, err, domain.ErrInvalidInput)

		debt.AgainstInstrumentID = 99999
		_, err = store.RegisterInstrument(ctx, debt)
		require.ErrorIs(t, err, domain.ErrInvalidInput)
	})
}

func TestGetInstrumentNotFound(t *testing.T) {
	_, err := newTestStore(t).GetInstrument(context.Background(), 1)
	require.ErrorIs(t, err, domain.ErrInstrumentNotFound)
}

func TestListInstruments(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)

	empty, err := store.ListInstruments(ctx)
	require.NoError(t, err)
	require.NotNil(t, empty)
	require.Empty(t, empty)

	second := cdb()
	second.Name = "B"

	first := cdb()
	first.Name = "A"

	_, err = store.RegisterInstrument(ctx, second)
	require.NoError(t, err)

	listed, err := store.RegisterInstrument(ctx, domain.Instrument{
		Class: domain.ClassListed, Name: "A", ValuationMethod: domain.MethodMarked, TaxCategory: "etf",
		TaxBasis: domain.TaxBasisAssumed, Ticker: "ABCD11",
	})
	require.NoError(t, err)

	_, err = store.RegisterInstrument(ctx, first)
	require.NoError(t, err)

	got, err := store.ListInstruments(ctx)
	require.NoError(t, err)
	require.Len(t, got, 3)
	require.Equal(t, []string{"A", "A", "B"}, []string{got[0].Name, got[1].Name, got[2].Name})
	require.Equal(t, listed.ID, got[0].ID, "equal names are ordered by id")
	require.Nil(t, got[0].Terms)
	require.NotNil(t, got[1].Terms)
	require.NotNil(t, got[2].Terms)
}
