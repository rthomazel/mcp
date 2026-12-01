package postgres

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

func etf(t *testing.T, store *Store) domain.Instrument {
	t.Helper()

	got, err := store.RegisterInstrument(context.Background(), domain.Instrument{
		Class: domain.ClassListed, Name: "ETF", ValuationMethod: domain.MethodMarked, TaxCategory: "etf",
		TaxBasis: domain.TaxBasisAssumed, Ticker: "ABCD11",
	})
	require.NoError(t, err)

	return got
}

func event(instrumentID int, eventType, units, cash, effective string) domain.DraftTransaction {
	return domain.DraftTransaction{
		InstrumentID: instrumentID, EventType: eventType, QuantityChange: decimal.Decimal(units),
		CashAmount: decimal.Decimal(cash), ExecutedAt: day(effective).Add(13 * time.Hour), EffectiveDate: day(effective),
	}
}

func TestRecordTransactionLots(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)

	first := event(asset.ID, "purchase", "10", "-100.50", "2026-01-02")
	first.Fee = "0.50"
	first.Notes = " first fill "

	opened, err := store.RecordTransaction(ctx, first)
	require.NoError(t, err)
	require.NotZero(t, opened.Transaction.LotID)
	require.Equal(t, domain.EventPurchase, opened.Transaction.EventType)
	require.EqualValues(t, "-100.50", opened.Transaction.CashAmount)
	require.EqualValues(t, "0.50", opened.Transaction.Fee)
	require.Equal(t, "first fill", opened.Transaction.Notes)
	require.True(t, opened.Transaction.EffectiveDate.Equal(day("2026-01-02")))

	second, err := store.RecordTransaction(ctx, event(asset.ID, "PURCHASE", "5", "-60", "2026-02-02"))
	require.NoError(t, err)
	require.NotEqual(t, opened.Transaction.LotID, second.Transaction.LotID, "each purchase is its own lot")

	sale := event(asset.ID, "SALE", "-4", "50", "2026-03-02")
	sale.LotID = opened.Transaction.LotID

	sold, err := store.RecordTransaction(ctx, sale)
	require.NoError(t, err)
	require.Equal(t, opened.Transaction.LotID, sold.Transaction.LotID)

	lots, err := store.ListLots(ctx, domain.LotFilter{})
	require.NoError(t, err)
	require.Len(t, lots, 2)
	require.Equal(t, opened.Transaction.LotID, lots[0].ID)
	require.EqualValues(t, "6", lots[0].Units)
	require.EqualValues(t, "100.50", lots[0].Principal)
	require.Empty(t, lots[0].YieldAtPurchase)
	require.True(t, lots[0].OpenedOn.Equal(day("2026-01-02")))
	require.EqualValues(t, "5", lots[1].Units)

	t.Run("a lot cannot go negative", func(t *testing.T) {
		over := event(asset.ID, "SALE", "-7", "70", "2026-04-02")
		over.LotID = opened.Transaction.LotID

		_, err := store.RecordTransaction(ctx, over)
		require.ErrorIs(t, err, domain.ErrNegativeBalance)

		got, err := store.ListTransactions(ctx, domain.TransactionFilter{LotID: &opened.Transaction.LotID})
		require.NoError(t, err)
		require.Len(t, got, 2, "the rejected event left nothing behind")
	})

	t.Run("a sale dated before the lot opened", func(t *testing.T) {
		early := event(asset.ID, "SALE", "-1", "10", "2026-01-01")
		early.LotID = opened.Transaction.LotID

		_, err := store.RecordTransaction(ctx, early)
		require.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("a backdated sale that would overdraw the history", func(t *testing.T) {
		backdated := event(asset.ID, "SALE", "-6", "60", "2026-01-15")
		backdated.LotID = opened.Transaction.LotID

		// 10 - 6 = 4 is fine at that date, but the later sale of 4 then leaves 0: allowed
		_, err := store.RecordTransaction(ctx, backdated)
		require.NoError(t, err)

		again := event(asset.ID, "SALE", "-1", "10", "2026-01-20")
		again.LotID = opened.Transaction.LotID

		_, err = store.RecordTransaction(ctx, again)
		require.ErrorIs(t, err, domain.ErrNegativeBalance, "the later sale would have been short")
	})

	t.Run("a lot of another instrument or none", func(t *testing.T) {
		other, err := store.RegisterInstrument(ctx, domain.Instrument{
			Class: domain.ClassListed, Name: "Other", ValuationMethod: domain.MethodMarked, TaxCategory: "etf",
			TaxBasis: domain.TaxBasisAssumed, Ticker: "WXYZ11",
		})
		require.NoError(t, err)

		wrong := event(other.ID, "SALE", "-1", "10", "2026-05-02")
		wrong.LotID = second.Transaction.LotID
		_, err = store.RecordTransaction(ctx, wrong)
		require.ErrorIs(t, err, domain.ErrInvalidInput)

		wrong.LotID = 99999
		_, err = store.RecordTransaction(ctx, wrong)
		require.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("an unknown instrument", func(t *testing.T) {
		_, err := store.RecordTransaction(ctx, event(99999, "PURCHASE", "1", "-1", "2026-05-02"))
		require.ErrorIs(t, err, domain.ErrInstrumentNotFound)
	})

	t.Run("invalid for the instrument", func(t *testing.T) {
		_, err := store.RecordTransaction(ctx, event(asset.ID, "PURCHASE", "0", "-10", "2026-05-02"))
		require.ErrorIs(t, err, domain.ErrInvalidInput)

		_, err = store.RecordTransaction(ctx, event(asset.ID, "COUPON", "0", "10", "2026-05-02"))
		require.ErrorIs(t, err, domain.ErrInvalidInput)
	})
}

func TestRecordTransactionAccrualAndLiability(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)

	deposit, err := store.RegisterInstrument(ctx, cdb())
	require.NoError(t, err)

	bought := event(deposit.ID, "PURCHASE", "0", "-1000", "2026-01-02")
	bought.YieldAtPurchase = "13.25"

	opened, err := store.RecordTransaction(ctx, bought)
	require.NoError(t, err)

	coupon, err := store.RecordTransaction(ctx, event(deposit.ID, "COUPON", "0", "9.5", "2026-02-15"))
	require.NoError(t, err)
	require.Zero(t, coupon.Transaction.LotID)

	taxed := event(deposit.ID, "TAX", "0", "-1.5", "2026-02-15")
	taxed.LotID = opened.Transaction.LotID

	_, err = store.RecordTransaction(ctx, taxed)
	require.NoError(t, err)

	redeem := event(deposit.ID, "REDEMPTION", "0", "400", "2026-03-02")
	redeem.LotID = opened.Transaction.LotID
	_, err = store.RecordTransaction(ctx, redeem)
	require.NoError(t, err)

	lots, err := store.ListLots(ctx, domain.LotFilter{InstrumentID: &deposit.ID})
	require.NoError(t, err)
	require.Len(t, lots, 1)
	require.EqualValues(t, "13.25", lots[0].YieldAtPurchase)
	require.EqualValues(t, "1000", lots[0].Principal)
	require.EqualValues(t, "0", lots[0].Units)

	_, err = store.RecordTransaction(ctx, event(deposit.ID, "PURCHASE", "5", "-1000", "2026-03-03"))
	require.ErrorIs(t, err, domain.ErrInvalidInput, "units only on marked instruments")

	note, err := store.RegisterInstrument(ctx, domain.Instrument{
		Class: domain.ClassStructuredNote, Name: "Note", ValuationMethod: domain.MethodManual, TaxCategory: "regressive",
		TaxBasis: domain.TaxBasisAssumed,
	})
	require.NoError(t, err)

	_, err = store.RecordTransaction(ctx, event(note.ID, "COUPON", "0", "9", "2026-03-03"))
	require.ErrorIs(t, err, domain.ErrInvalidInput, "no terms, no coupons")

	debt, err := store.RegisterInstrument(ctx, domain.Instrument{
		Class: domain.ClassLiability, Name: "Credit line", ValuationMethod: domain.MethodAccrual, TaxCategory: "none",
		TaxBasis: domain.TaxBasisDocumented, AgainstInstrumentID: note.ID,
		Terms: &domain.AccrualTerms{IndexName: "CDI", IndexPercent: "120", IssueDate: day("2026-01-02")},
	})
	require.NoError(t, err)

	borrowed, err := store.RecordTransaction(ctx, event(debt.ID, "BORROW", "0", "5000", "2026-01-05"))
	require.NoError(t, err)

	repay := event(debt.ID, "REPAYMENT", "0", "-1000", "2026-06-05")
	repay.LotID = borrowed.Transaction.LotID
	_, err = store.RecordTransaction(ctx, repay)
	require.NoError(t, err)

	_, err = store.RecordTransaction(ctx, event(debt.ID, "PURCHASE", "0", "-1", "2026-06-06"))
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	history, err := store.ListTransactions(ctx, domain.TransactionFilter{InstrumentID: &debt.ID})
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, domain.EventRepayment, history[0].EventType, "newest first")
	require.Equal(t, domain.EventBorrow, history[1].EventType)
	require.Equal(t, borrowed.Transaction.LotID, history[1].LotID, "the opening event reports the lot it opened")
}

func TestRecordTransactionSerializesWriters(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)

	opened, err := store.RecordTransaction(ctx, event(asset.ID, "PURCHASE", "10", "-100", "2026-01-02"))
	require.NoError(t, err)

	var (
		wait      sync.WaitGroup
		mutex     sync.Mutex
		succeeded int
	)

	for range 4 {
		wait.Go(func() {
			sale := event(asset.ID, "SALE", "-4", "40", "2026-02-02")
			sale.LotID = opened.Transaction.LotID

			if _, err := store.RecordTransaction(ctx, sale); err == nil {
				mutex.Lock()
				succeeded++
				mutex.Unlock()
			}
		})
	}

	wait.Wait()
	require.Equal(t, 2, succeeded, "10 units cover two sales of 4 and not a third")

	lots, err := store.ListLots(ctx, domain.LotFilter{})
	require.NoError(t, err)
	require.EqualValues(t, "2", lots[0].Units)
}

func TestListTransactions(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	asset := etf(t, store)

	for _, day := range []string{"2026-01-02", "2026-02-02", "2026-03-02"} {
		_, err := store.RecordTransaction(ctx, event(asset.ID, "PURCHASE", "1", "-10", day))
		require.NoError(t, err)
	}

	empty, err := store.ListTransactions(ctx, domain.TransactionFilter{EventType: "SALE"})
	require.NoError(t, err)
	require.NotNil(t, empty)
	require.Empty(t, empty)

	all, err := store.ListTransactions(ctx, domain.TransactionFilter{})
	require.NoError(t, err)
	require.Len(t, all, 3)
	require.True(t, all[0].EffectiveDate.Equal(day("2026-03-02")), "newest first")

	from, to := day("2026-02-01"), day("2026-02-28")
	ranged, err := store.ListTransactions(ctx, domain.TransactionFilter{From: &from, To: &to})
	require.NoError(t, err)
	require.Len(t, ranged, 1)

	limited, err := store.ListTransactions(ctx, domain.TransactionFilter{Limit: 2, EventType: "purchase", InstrumentID: &asset.ID})
	require.NoError(t, err)
	require.Len(t, limited, 2)

	byLot, err := store.ListTransactions(ctx, domain.TransactionFilter{LotID: &all[1].LotID})
	require.NoError(t, err)
	require.Len(t, byLot, 1)

	_, err = store.ListTransactions(ctx, domain.TransactionFilter{Limit: -1})
	require.ErrorIs(t, err, domain.ErrInvalidInput)
}
