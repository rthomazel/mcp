package monitor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

type holdingInstruments struct {
	domain.InstrumentStore

	list []domain.Instrument
}

func (h holdingInstruments) ListInstruments(context.Context) ([]domain.Instrument, error) {
	return h.list, nil
}

type holdingValuations struct {
	domain.ValuationStore

	valuations []domain.Valuation
}

func (h holdingValuations) GetValuations(_ context.Context, _ decimal.Date, filter domain.ValuationFilter) ([]domain.Valuation, error) {
	var out []domain.Valuation

	for _, valuation := range h.valuations {
		if filter.InstrumentID == nil || *filter.InstrumentID == valuation.InstrumentID {
			out = append(out, valuation)
		}
	}

	return out, nil
}

type holdingLedger struct {
	domain.LedgerStore

	coupons []domain.Transaction
	lots    []domain.Lot
}

func (h holdingLedger) ListTransactions(context.Context, domain.TransactionFilter) ([]domain.Transaction, error) {
	return h.coupons, nil
}

func (h holdingLedger) ListLots(context.Context, domain.LotFilter) ([]domain.Lot, error) {
	return h.lots, nil
}

func held(id int, method string) domain.Valuation {
	return domain.Valuation{InstrumentID: id, Class: domain.ClassBankFixed, Method: method, GrossValue: "1000", NetValue: "950"}
}

func TestHoldingMaturity(t *testing.T) {
	ctx := context.Background()
	list := holdingInstruments{list: []domain.Instrument{
		{ID: 1, Name: "CDB A", Terms: &domain.AccrualTerms{MaturityDate: day("2026-12-20")}},
		{ID: 2, Name: "CDB B", Terms: &domain.AccrualTerms{MaturityDate: day("2026-12-03")}},
		{ID: 3, Name: "no maturity", Terms: &domain.AccrualTerms{}},
		{ID: 4, Name: "sold", Terms: &domain.AccrualTerms{MaturityDate: day("2026-12-05")}},
		{ID: 5, Name: "dust", Terms: &domain.AccrualTerms{MaturityDate: day("2026-12-05")}},
	}}
	valuations := holdingValuations{valuations: []domain.Valuation{
		held(1, domain.MethodAccrual), held(2, domain.MethodAccrual), held(3, domain.MethodAccrual),
		{InstrumentID: 4, Class: domain.ClassBankFixed, GrossValue: "0"},
		{InstrumentID: 5, Class: domain.ClassBankFixed, GrossValue: "0.01"},
	}}

	rec := &events{}
	require.NoError(t, NewHoldingMaturity(valuations, list, rec, noFX{}, at("2026-12-03")).Run(ctx, Params{}))

	subjects := map[string]int{}

	for _, draft := range rec.recorded {
		subjects[*draft.Subject]++
	}

	// 1 is 17 days out: the 30 step. 2 matures today: all three steps.
	require.Equal(t, map[string]int{"1@30": 1, "2@30": 1, "2@7": 1, "2@0": 1}, subjects)

	var data domain.HoldingMaturityData
	require.NoError(t, json.Unmarshal(rec.recorded[0].Data, &data))
	require.Equal(t, "CDB A", data.Name)
	require.Equal(t, 17, data.DaysRemaining)

	// a second run records nothing new
	before := len(rec.recorded)
	require.NoError(t, NewHoldingMaturity(valuations, list, rec, noFX{}, at("2026-12-03")).Run(ctx, Params{}))
	require.Len(t, rec.recorded, before)
}

func TestHolds(t *testing.T) {
	for gross, want := range map[string]bool{"": false, "0": false, "0.01": false, "0.09": false, "0.10": true, "0.11": true, "1000": true} {
		got, err := holds(domain.Valuation{Class: domain.ClassBankFixed, GrossValue: decimal.Decimal(gross)})
		require.NoError(t, err)
		require.Equal(t, want, got, "gross %q", gross)
	}

	got, err := holds(domain.Valuation{Class: domain.ClassLiability, GrossValue: "1000"})
	require.NoError(t, err)
	require.False(t, got)
}

func TestHoldingMaturityParams(t *testing.T) {
	m := NewHoldingMaturity(nil, nil, nil, noFX{}, at("2026-12-03"))

	require.NoError(t, m.ValidateParams(Params{"days": []any{14, 0}}))
	require.Error(t, m.ValidateParams(Params{"days": []any{}}))
	require.Error(t, m.ValidateParams(Params{"days": []any{-1}}))
	require.Error(t, m.ValidateParams(Params{"bogus": 1}))
}

func TestHoldingCouponDue(t *testing.T) {
	ctx := context.Background()
	// coupon on the 15th; 2026-11-15 is a Sunday, so it is due Monday the 16th, inside the window of today.
	terms := &domain.AccrualTerms{
		IndexName: domain.IndexFixed, SpreadRate: "12", IssueDate: day("2026-01-02"), MaturityDate: day("2027-12-15"),
		FaceValue: "1200", CouponFrequency: domain.CouponMonthly, CouponDay: 15,
	}
	list := holdingInstruments{list: []domain.Instrument{{ID: 1, Name: "Debenture", Terms: terms}}}
	valuations := holdingValuations{valuations: []domain.Valuation{held(1, domain.MethodAccrual)}}

	rec := &events{}
	require.NoError(t, NewHoldingCouponDue(valuations, list, holdingLedger{}, rec, noFX{}, at("2026-12-03")).Run(ctx, Params{}))
	require.Len(t, rec.recorded, 1)
	require.Equal(t, "1@2026-11-16", *rec.recorded[0].Subject)

	var data domain.HoldingCouponDueData
	require.NoError(t, json.Unmarshal(rec.recorded[0].Data, &data))
	require.Equal(t, 17, data.DaysAgo)
	require.Equal(t, decimal.Decimal("12.00"), data.Expected, "1200 at 12% a year over 12 coupons")

	// a recorded coupon near the date covers it
	covered := &events{}
	ledger := holdingLedger{coupons: []domain.Transaction{{}}}
	require.NoError(t, NewHoldingCouponDue(valuations, list, ledger, covered, noFX{}, at("2026-12-03")).Run(ctx, Params{}))
	require.Empty(t, covered.recorded)

	// a holding not held on the date is not judged
	none := &events{}
	sold := holdingValuations{valuations: []domain.Valuation{{InstrumentID: 1, Class: domain.ClassBankFixed, GrossValue: "0"}}}
	require.NoError(t, NewHoldingCouponDue(sold, list, holdingLedger{}, none, noFX{}, at("2026-12-03")).Run(ctx, Params{}))
	require.Empty(t, none.recorded)
}

func TestHoldingCouponDueParams(t *testing.T) {
	m := NewHoldingCouponDue(nil, nil, nil, nil, noFX{}, at("2026-12-03"))

	require.NoError(t, m.ValidateParams(Params{"grace": "2d", "lookback": "20d", "tolerance": "3d"}))
	require.Error(t, m.ValidateParams(Params{"grace": "10d", "lookback": "5d"}), "the look-back may not be shorter than the grace")
	require.Error(t, m.ValidateParams(Params{"bogus": 1}))
}

func TestReportStale(t *testing.T) {
	ctx := context.Background()
	list := holdingInstruments{list: []domain.Instrument{
		{ID: 1, Name: "Old report"}, {ID: 2, Name: "Fresh report"}, {ID: 3, Name: "No report"}, {ID: 4, Name: "Accrued"},
	}}

	old, fresh := held(1, domain.MethodManual), held(2, domain.MethodManual)
	old.ValueDate, fresh.ValueDate = day("2026-11-10"), day("2026-12-01")
	noReport := domain.Valuation{InstrumentID: 3, Class: domain.ClassStructuredNote, Method: domain.MethodManual}
	valuations := holdingValuations{valuations: []domain.Valuation{old, fresh, noReport, held(4, domain.MethodAccrual)}}
	ledger := holdingLedger{lots: []domain.Lot{{InstrumentID: 3, OpenedOn: day("2026-11-01")}}}

	rec := &events{}
	require.NoError(t, NewReportStale(valuations, list, ledger, rec, noFX{}, at("2026-12-03")).Run(ctx, Params{}))

	subjects := []string{}
	for _, draft := range rec.recorded {
		subjects = append(subjects, *draft.Subject)
	}

	require.ElementsMatch(t, []string{"1@2026-12-03", "3@2026-12-03"}, subjects)

	// a reminder within the interval is not repeated
	again := &events{last: map[string]string{"1@": "2026-12-01", "3@": "2026-12-01"}}
	require.NoError(t, NewReportStale(valuations, list, ledger, again, noFX{}, at("2026-12-03")).Run(ctx, Params{}))
	require.Empty(t, again.recorded)
}

func TestReportStaleParams(t *testing.T) {
	m := NewReportStale(nil, nil, nil, nil, noFX{}, at("2026-12-03"))

	require.NoError(t, m.ValidateParams(Params{"days": 5, "interval": "3d"}))
	require.Error(t, m.ValidateParams(Params{"days": 0}))
	require.Error(t, m.ValidateParams(Params{"bogus": 1}))
}
