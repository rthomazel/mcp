package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func draft(event, quantity, cash string) DraftTransaction {
	return DraftTransaction{
		InstrumentID: 1, EventType: event, QuantityChange: decimalOf(quantity), CashAmount: decimalOf(cash),
		ExecutedAt: time.Date(2026, 1, 2, 13, 0, 0, 0, time.UTC), EffectiveDate: date("2026-01-02"),
	}
}

func TestDraftNormalize(t *testing.T) {
	got := DraftTransaction{EventType: " purchase ", Notes: " n ", Fee: " 1 "}.Normalize()

	require.Equal(t, "PURCHASE", got.EventType)
	require.Equal(t, "n", got.Notes)
	require.EqualValues(t, "0", got.QuantityChange)
	require.EqualValues(t, "0", got.CashAmount)
	require.EqualValues(t, "1", got.Fee)
	require.Empty(t, got.YieldAtPurchase)
}

func TestDraftValidate(t *testing.T) {
	withLot := func(d DraftTransaction) DraftTransaction { d.LotID = 7; return d }

	valid := []DraftTransaction{
		draft(EventPurchase, "10", "-100"),
		withLot(draft(EventSale, "-10", "100")),
		withLot(draft(EventRedemption, "0", "100")),
		withLot(draft(EventAmortization, "0", "10")),
		withLot(draft(EventQuotaCut, "-1", "0")),
		draft(EventCoupon, "0", "5"),
		withLot(draft(EventCoupon, "0", "5")),
		draft(EventTax, "0", "-5"),
		draft(EventBorrow, "0", "100"),
		withLot(draft(EventRepayment, "0", "-10")),
	}

	for _, item := range valid {
		require.NoError(t, item.Normalize().Validate(), item.EventType)
	}

	feeOn := func(event string) DraftTransaction {
		item := draft(event, "10", "-100")
		if event != EventPurchase {
			item = withLot(draft(event, "-10", "100"))
		}

		item.Fee = "2"

		return item
	}
	require.NoError(t, feeOn(EventPurchase).Normalize().Validate())
	require.NoError(t, feeOn(EventSale).Normalize().Validate())

	yield := draft(EventPurchase, "0", "-100")
	yield.YieldAtPurchase = "13.5"
	require.NoError(t, yield.Normalize().Validate())

	invalid := map[string]DraftTransaction{
		"unknown type":            draft("GIFT", "0", "1"),
		"no instrument":           func() DraftTransaction { d := draft(EventTax, "0", "-1"); d.InstrumentID = 0; return d }(),
		"purchase cash in":        draft(EventPurchase, "10", "100"),
		"sale cash out":           withLot(draft(EventSale, "-10", "-100")),
		"quota cut with cash":     withLot(draft(EventQuotaCut, "-1", "5")),
		"coupon cash out":         draft(EventCoupon, "0", "-5"),
		"purchase names a lot":    withLot(draft(EventPurchase, "10", "-100")),
		"borrow names a lot":      withLot(draft(EventBorrow, "0", "100")),
		"sale without a lot":      draft(EventSale, "-10", "100"),
		"repayment without a lot": draft(EventRepayment, "0", "-10"),
		"negative lot":            func() DraftTransaction { d := draft(EventSale, "-1", "1"); d.LotID = -1; return d }(),
		"cash not a number":       draft(EventPurchase, "0", "x"),
		"no dates":                func() DraftTransaction { d := draft(EventTax, "0", "-1"); d.EffectiveDate = time.Time{}; return d }(),
		"long notes": func() DraftTransaction {
			d := draft(EventTax, "0", "-1")
			for range maxNotesLength + 1 {
				d.Notes += "x"
			}

			return d
		}(),
		"negative fee":       func() DraftTransaction { d := draft(EventPurchase, "0", "-1"); d.Fee = "-1"; return d }(),
		"fee on a tax":       func() DraftTransaction { d := draft(EventTax, "0", "-5"); d.Fee = "1"; return d }(),
		"yield on a sale":    func() DraftTransaction { d := withLot(draft(EventSale, "-1", "1")); d.YieldAtPurchase = "1"; return d }(),
		"zero yield":         func() DraftTransaction { d := draft(EventPurchase, "0", "-1"); d.YieldAtPurchase = "0"; return d }(),
		"yield not a number": func() DraftTransaction { d := draft(EventPurchase, "0", "-1"); d.YieldAtPurchase = "x"; return d }(),
	}

	for name, item := range invalid {
		t.Run(name, func(t *testing.T) { require.ErrorIs(t, item.Normalize().Validate(), ErrInvalidInput) })
	}
}

func TestDraftValidateFor(t *testing.T) {
	etf := listed().Normalize()
	cdb := bank().Normalize()
	cra := Instrument{Class: ClassCreditSecurity, ValuationMethod: MethodManual, Terms: cdb.Terms}
	note := Instrument{Class: ClassStructuredNote, ValuationMethod: MethodManual}
	fundX := Instrument{Class: ClassFund, ValuationMethod: MethodMarked, CNPJ: "12345678000195"}
	debt := Instrument{Class: ClassLiability, ValuationMethod: MethodAccrual, Terms: cdb.Terms}

	for name, tc := range map[string]struct {
		instrument Instrument
		draft      DraftTransaction
		ok         bool
	}{
		"marked purchase with units":    {etf, draft(EventPurchase, "10", "-100"), true},
		"marked purchase without units": {etf, draft(EventPurchase, "0", "-100"), false},
		"marked sale":                   {etf, draft(EventSale, "-5", "50"), true},
		"marked sale with positive":     {etf, draft(EventSale, "5", "50"), false},
		"marked redemption out":         {fundX, draft(EventRedemption, "-5", "50"), true},
		"marked redemption without":     {fundX, draft(EventRedemption, "0", "50"), false},
		"accrual purchase has no units": {cdb, draft(EventPurchase, "0", "-100"), true},
		"accrual purchase with units":   {cdb, draft(EventPurchase, "10", "-100"), false},
		"accrual redemption":            {cdb, draft(EventRedemption, "0", "100"), true},
		"sale of an accrual":            {cdb, draft(EventSale, "-1", "100"), false},
		"quota cut on a fund":           {fundX, draft(EventQuotaCut, "-1", "0"), true},
		"quota cut on a listed":         {etf, draft(EventQuotaCut, "-1", "0"), false},
		"coupon with terms":             {cdb, draft(EventCoupon, "0", "5"), true},
		"coupon on a reported credit":   {cra, draft(EventCoupon, "0", "5"), true},
		"coupon without terms":          {note, draft(EventCoupon, "0", "5"), false},
		"purchase of a manual note":     {note, draft(EventPurchase, "0", "-100"), true},
		"purchase of a liability":       {debt, draft(EventPurchase, "0", "-100"), false},
		"borrow on a liability":         {debt, draft(EventBorrow, "0", "100"), true},
		"borrow on an asset":            {cdb, draft(EventBorrow, "0", "100"), false},
		"repayment on a liability":      {debt, draft(EventRepayment, "0", "-10"), true},
		"tax on a liability":            {debt, draft(EventTax, "0", "-1"), false},
		"tax on an asset":               {cdb, draft(EventTax, "0", "-1"), true},
		"amortization on a listed":      {etf, draft(EventAmortization, "0", "5"), true},
	} {
		t.Run(name, func(t *testing.T) {
			item := tc.draft
			if eventRules[item.EventType].lot == lotRequired {
				item.LotID = 1
			}

			err := item.Normalize().ValidateFor(tc.instrument)
			if tc.ok {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, ErrInvalidInput)
			}
		})
	}
}

func TestDraftOpens(t *testing.T) {
	require.True(t, draft(EventPurchase, "0", "-1").Opens())
	require.True(t, draft(EventBorrow, "0", "1").Opens())
	require.False(t, draft(EventSale, "-1", "1").Opens())
}

func TestTransactionFilterNormalize(t *testing.T) {
	got, err := TransactionFilter{EventType: " sale "}.Normalize()
	require.NoError(t, err)
	require.Equal(t, "SALE", got.EventType)
	require.Equal(t, 100, got.Limit)

	got, err = TransactionFilter{Limit: 9999}.Normalize()
	require.NoError(t, err)
	require.Equal(t, 500, got.Limit)

	from, to := date("2026-02-01"), date("2026-01-01")
	for _, filter := range []TransactionFilter{{Limit: -1}, {EventType: "GIFT"}, {From: &from, To: &to}} {
		_, err := filter.Normalize()
		require.ErrorIs(t, err, ErrInvalidInput)
	}
}
