package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

func day(value string) decimal.Date {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}

	return parsed
}

// fakes serve canned data and record the arguments of the calls under test; each embeds the interface it stands
// for, so a method a test does not expect panics.
type fakeInstruments struct {
	domain.InstrumentStore

	instruments []domain.Instrument
	registered  []domain.Instrument
	err         error
}

func (f *fakeInstruments) RegisterInstrument(_ context.Context, draft domain.Instrument) (domain.Instrument, error) {
	f.registered = append(f.registered, draft)
	draft.ID = len(f.instruments) + len(f.registered)

	return draft, f.err
}

func (f *fakeInstruments) ListInstruments(context.Context) ([]domain.Instrument, error) {
	return f.instruments, f.err
}

type fakeLedger struct {
	domain.LedgerStore

	recorded []domain.DraftTransaction
	filter   domain.TransactionFilter
	lotsOf   domain.LotFilter
	err      error
}

func (f *fakeLedger) RecordTransaction(_ context.Context, draft domain.DraftTransaction) (domain.RecordResult, error) {
	f.recorded = append(f.recorded, draft)

	return domain.RecordResult{Transaction: domain.Transaction{
		ID: 7, InstrumentID: draft.InstrumentID, EventType: draft.EventType, QuantityChange: draft.QuantityChange,
		CashAmount: draft.CashAmount, ExecutedAt: draft.ExecutedAt, EffectiveDate: draft.EffectiveDate,
	}}, f.err
}

func (f *fakeLedger) ListTransactions(_ context.Context, filter domain.TransactionFilter) ([]domain.Transaction, error) {
	f.filter = filter

	return []domain.Transaction{{ID: 1, InstrumentID: 2, LotID: 3, EventType: domain.EventSale, EffectiveDate: day("2026-02-03")}}, f.err
}

func (f *fakeLedger) ListLots(_ context.Context, filter domain.LotFilter) ([]domain.Lot, error) {
	f.lotsOf = filter

	return []domain.Lot{{ID: 3, InstrumentID: 2, OpenedOn: day("2026-01-05"), Principal: "1000", Units: "10"}}, f.err
}

type fakeValuations struct {
	domain.ValuationStore

	valuations []domain.Valuation
	date       decimal.Date
	reported   []domain.ReportedValue
	err        error
}

func (f *fakeValuations) GetValuations(_ context.Context, date decimal.Date, _ domain.ValuationFilter) ([]domain.Valuation, error) {
	f.date = date

	return f.valuations, f.err
}

func (f *fakeValuations) RecordReportedValue(_ context.Context, report domain.ReportedValue) error {
	f.reported = append(f.reported, report)

	return f.err
}

type fakePrices struct {
	domain.PriceStore

	upserted []domain.Price
	filter   domain.PriceFilter
	priced   []domain.PricedInstrument
	latest   map[int]*domain.Price
}

func (f *fakePrices) UpsertPrices(_ context.Context, prices []domain.Price) (int, error) {
	f.upserted = append(f.upserted, prices...)

	return len(prices), nil
}

func (f *fakePrices) ListPrices(_ context.Context, filter domain.PriceFilter) ([]domain.Price, error) {
	f.filter = filter
	volume := int64(900)

	return []domain.Price{{InstrumentID: filter.InstrumentID, Date: day("2026-03-02"), Price: "121.94", Volume: &volume}}, nil
}

func (f *fakePrices) PricedInstruments(context.Context) ([]domain.PricedInstrument, error) {
	return f.priced, nil
}

func (f *fakePrices) LatestPrice(_ context.Context, id int) (*domain.Price, error) {
	return f.latest[id], nil
}

type fakeRates struct {
	domain.RateStore

	upserted []domain.Rate
	filter   domain.RateFilter
	gaps     bool
	latest   map[string]*decimal.Date
}

func (f *fakeRates) UpsertRates(_ context.Context, rates []domain.Rate) (int, error) {
	f.upserted = append(f.upserted, rates...)

	return len(rates), nil
}

func (f *fakeRates) ListRates(_ context.Context, filter domain.RateFilter) ([]domain.Rate, error) {
	f.filter = filter

	return []domain.Rate{{IndexName: domain.IndexCDI, Date: day("2026-03-02"), Value: "0.0551"}}, nil
}

func (f *fakeRates) RateGaps(_ context.Context, index string, from, to decimal.Date) (domain.RateGaps, error) {
	f.gaps = true

	return domain.RateGaps{IndexName: index, From: from, To: to, Missing: []decimal.Date{day("2026-03-03")}}, nil
}

func (f *fakeRates) LatestRateDate(_ context.Context, index string) (*decimal.Date, error) {
	return f.latest[index], nil
}

type fakeSnapshots struct {
	domain.SnapshotStore

	rows   []domain.Snapshot
	filter domain.SnapshotFilter
	latest *decimal.Date
	first  *decimal.Date
}

func (f *fakeSnapshots) ListSnapshots(_ context.Context, filter domain.SnapshotFilter) ([]domain.Snapshot, error) {
	f.filter = filter

	return f.rows, nil
}

func (f *fakeSnapshots) LatestSnapshotDate(context.Context) (*decimal.Date, error) {
	return f.latest, nil
}

func (f *fakeSnapshots) FirstLotDate(context.Context) (*decimal.Date, error) { return f.first, nil }

type fakeUpdates struct {
	updates []updatelog.Update
	filter  updatelog.Filter
}

func (f *fakeUpdates) Record(context.Context, updatelog.Update) error { return nil }

func (f *fakeUpdates) List(_ context.Context, filter updatelog.Filter) ([]updatelog.Update, error) {
	f.filter = filter

	var matching []updatelog.Update

	for _, update := range f.updates {
		if filter.DataType == "" || update.DataType == filter.DataType {
			matching = append(matching, update)
		}
	}

	return matching, nil
}

type fakeEvents struct {
	givenUp, expired []domain.Event
	removed          []int64
	err              error
}

func (f *fakeEvents) GivenUp(context.Context, int) ([]domain.Event, error) { return f.givenUp, nil }
func (f *fakeEvents) Expired(context.Context, int) ([]domain.Event, error) { return f.expired, nil }

func (f *fakeEvents) Remove(_ context.Context, id int64) error {
	f.removed = append(f.removed, id)

	return f.err
}

type fakeRunner struct {
	runs int
	err  error
}

func (f *fakeRunner) Run(context.Context) error {
	f.runs++

	return f.err
}

type fakeRebuilder struct {
	from, to decimal.Date
	err      error
}

func (f *fakeRebuilder) Rebuild(_ context.Context, from, to decimal.Date) error {
	f.from, f.to = from, to

	return f.err
}

// rig is a handler over fakes, with the clock at 2026-03-03 noon in São Paulo, a Tuesday.
type rig struct {
	*Handler

	instruments *fakeInstruments
	ledger      *fakeLedger
	valuations  *fakeValuations
	prices      *fakePrices
	rates       *fakeRates
	snapshots   *fakeSnapshots
	updates     *fakeUpdates
	events      *fakeEvents
	ratesJob    *fakeRunner
	pricesJob   *fakeRunner
	rebuilder   *fakeRebuilder
}

func newRig(t *testing.T) *rig {
	t.Helper()

	location, err := time.LoadLocation("America/Sao_Paulo")
	require.NoError(t, err)

	r := &rig{
		instruments: &fakeInstruments{instruments: []domain.Instrument{{ID: 2, Name: "CDB bank"}, {ID: 4, Name: "IMAB11"}}},
		ledger:      &fakeLedger{}, valuations: &fakeValuations{}, prices: &fakePrices{}, rates: &fakeRates{},
		snapshots: &fakeSnapshots{}, updates: &fakeUpdates{}, events: &fakeEvents{}, ratesJob: &fakeRunner{}, pricesJob: &fakeRunner{},
		rebuilder: &fakeRebuilder{},
	}

	r.Handler = New(
		Stores{
			Instruments: r.instruments, Ledger: r.ledger, Valuations: r.valuations, Prices: r.prices, Rates: r.rates,
			Snapshots: r.snapshots, Updates: r.updates, Events: r.events,
		},
		Jobs{Rates: r.ratesJob, Prices: r.pricesJob, Snapshots: r.rebuilder},
		location, time.Second,
	)
	r.clock = func() time.Time { return time.Date(2026, 3, 3, 15, 0, 0, 0, time.UTC) }

	return r
}

func call(t *testing.T, handle func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error), arguments map[string]any) (*mcp.CallToolResult, map[string]any) {
	t.Helper()

	var req mcp.CallToolRequest

	req.Params.Arguments = arguments

	result, err := handle(context.Background(), req)
	require.NoError(t, err)

	text := result.Content[0].(mcp.TextContent).Text

	var decoded map[string]any
	if !result.IsError && json.Valid([]byte(text)) {
		if err := json.Unmarshal([]byte(text), &decoded); err != nil {
			decoded = map[string]any{"list": text}
		}
	}

	return result, decoded
}

func callList(t *testing.T, handle func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error), arguments map[string]any) []map[string]any {
	t.Helper()

	var req mcp.CallToolRequest

	req.Params.Arguments = arguments

	result, err := handle(context.Background(), req)
	require.NoError(t, err)
	require.False(t, result.IsError, result.Content)

	var decoded []map[string]any
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].(mcp.TextContent).Text), &decoded))

	return decoded
}

func errorText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()

	require.True(t, result.IsError)

	return result.Content[0].(mcp.TextContent).Text
}

func TestRegisterAddsEveryTool(t *testing.T) {
	r := newRig(t)
	s := server.NewMCPServer("test", "0")
	r.Register(s)

	want := []string{
		"add_instrument", "list_instruments", "add_transaction", "list_transactions", "list_lots", "get_portfolio",
		"record_value", "get_snapshots", "rebuild_snapshots", "get_prices", "record_price", "get_rates", "record_rate",
		"refresh_rates", "refresh_prices", "list_updates", "get_status", "remove_event",
	}

	tools := s.ListTools()
	require.Len(t, tools, len(want))

	for _, name := range want {
		require.Contains(t, tools, name)
	}

	for _, name := range []string{"list_instruments", "list_transactions", "list_lots", "get_portfolio", "get_snapshots", "get_prices", "get_rates", "list_updates", "get_status"} {
		require.True(t, *tools[name].Tool.Annotations.ReadOnlyHint, name)
	}

	require.True(t, *tools["rebuild_snapshots"].Tool.Annotations.DestructiveHint)
	require.True(t, *tools["remove_event"].Tool.Annotations.DestructiveHint)
	require.False(t, *tools["remove_event"].Tool.Annotations.IdempotentHint)
}

func TestAddInstrument(t *testing.T) {
	r := newRig(t)

	result, view := call(t, r.HandleAddInstrument, map[string]any{
		"class": "bank_fixed", "name": " CDB bank ", "valuation_method": "accrual", "tax_category": "regressive",
		"index_name": "cdi", "index_percent": 110.5, "issue_date": "2026-01-02", "maturity_date": "2028-01-02",
		"face_value": "1000", "coupon_frequency": "monthly", "coupon_day": 15,
	})
	require.False(t, result.IsError, result.Content)
	require.EqualValues(t, 3, view["id"])
	require.Equal(t, "CDB bank", view["name"])

	terms := r.instruments.registered[0].Terms
	require.NotNil(t, terms)
	require.EqualValues(t, "110.5", terms.IndexPercent)
	require.Equal(t, day("2028-01-02"), terms.MaturityDate)
	require.Equal(t, 15, terms.CouponDay)

	t.Run("no terms when none are given", func(t *testing.T) {
		_, _ = call(t, r.HandleAddInstrument, map[string]any{
			"class": "LISTED", "name": "IMAB11", "valuation_method": "MARKED", "tax_category": "ETF_FIXED_INCOME", "ticker": "imab11",
		})
		require.Nil(t, r.instruments.registered[1].Terms)
		require.Equal(t, "imab11", r.instruments.registered[1].Ticker)
	})

	t.Run("missing and malformed parameters are named", func(t *testing.T) {
		result, _ := call(t, r.HandleAddInstrument, map[string]any{"class": "LISTED"})
		require.Contains(t, errorText(t, result), "name")

		result, _ = call(t, r.HandleAddInstrument, map[string]any{
			"class": "LISTED", "name": "x", "valuation_method": "MARKED", "tax_category": "x", "issue_date": "02/01/2026",
		})
		require.Contains(t, errorText(t, result), "issue_date")
	})

	t.Run("a taken ticker reaches the caller", func(t *testing.T) {
		r.instruments.err = domain.ErrInstrumentExists

		result, _ := call(t, r.HandleAddInstrument, map[string]any{
			"class": "LISTED", "name": "x", "valuation_method": "MARKED", "tax_category": "x",
		})
		require.Contains(t, errorText(t, result), "already registered")
	})
}

func TestListInstruments(t *testing.T) {
	r := newRig(t)

	views := callList(t, r.HandleListInstruments, nil)
	require.Len(t, views, 2)
	require.Equal(t, "CDB bank", views[0]["name"])
}

func TestAddTransaction(t *testing.T) {
	r := newRig(t)
	args := map[string]any{
		"instrument_id": 2, "event_type": "purchase", "effective_date": "2026-02-10", "executed_at": "2026-02-10T10:00:00-03:00",
		"quantity_change": "10", "cash_amount": -1000.5, "notes": " first ",
	}

	t.Run("without snapshots there is nothing to rebuild", func(t *testing.T) {
		result, view := call(t, r.HandleAddTransaction, args)
		require.False(t, result.IsError, result.Content)
		require.Nil(t, view["rebuild_from"])

		draft := r.ledger.recorded[0]
		require.Equal(t, 2, draft.InstrumentID)
		require.EqualValues(t, "-1000.5", draft.CashAmount)
		require.Equal(t, "first", draft.Notes)
		require.Equal(t, day("2026-02-10"), draft.EffectiveDate)
	})

	t.Run("an entry inside the snapshots names the date to rebuild from", func(t *testing.T) {
		latest := day("2026-03-02")
		r.snapshots.latest = &latest

		_, view := call(t, r.HandleAddTransaction, args)
		require.Equal(t, "2026-02-10", view["rebuild_from"])
		require.Contains(t, view["note"], "rebuild_snapshots")
	})

	t.Run("an entry after the snapshots needs no rebuild", func(t *testing.T) {
		args := map[string]any{
			"instrument_id": 2, "event_type": "PURCHASE", "effective_date": "2026-03-03", "executed_at": "2026-03-03T10:00:00Z",
		}
		_, view := call(t, r.HandleAddTransaction, args)
		require.Nil(t, view["rebuild_from"])
	})

	t.Run("bad parameters", func(t *testing.T) {
		for name, arguments := range map[string]map[string]any{
			"no instrument":   {"event_type": "PURCHASE", "effective_date": "2026-03-03", "executed_at": "2026-03-03T10:00:00Z"},
			"no event":        {"instrument_id": 2, "effective_date": "2026-03-03", "executed_at": "2026-03-03T10:00:00Z"},
			"bad time":        {"instrument_id": 2, "event_type": "PURCHASE", "effective_date": "2026-03-03", "executed_at": "yesterday"},
			"negative lot":    {"instrument_id": 2, "event_type": "SALE", "effective_date": "2026-03-03", "executed_at": "2026-03-03T10:00:00Z", "lot_id": -1},
			"bad effective":   {"instrument_id": 2, "event_type": "PURCHASE", "effective_date": "3/3", "executed_at": "2026-03-03T10:00:00Z"},
			"negative instr.": {"instrument_id": -2, "event_type": "PURCHASE", "effective_date": "2026-03-03", "executed_at": "2026-03-03T10:00:00Z"},
		} {
			t.Run(name, func(t *testing.T) {
				result, _ := call(t, r.HandleAddTransaction, arguments)
				require.True(t, result.IsError)
			})
		}
	})

	t.Run("a lot that would go negative reaches the caller", func(t *testing.T) {
		r.ledger.err = domain.ErrNegativeBalance

		result, _ := call(t, r.HandleAddTransaction, args)
		require.Contains(t, errorText(t, result), "negative")
	})

	t.Run("anything else is hidden", func(t *testing.T) {
		r.ledger.err = errors.New("connection refused to 10.0.0.1")

		result, _ := call(t, r.HandleAddTransaction, args)
		require.Equal(t, "internal error, see the server logs", errorText(t, result))
	})
}

func TestListTransactionsAndLots(t *testing.T) {
	r := newRig(t)

	views := callList(t, r.HandleListTransactions, map[string]any{
		"instrument_id": 2, "lot_id": 3, "event_type": "SALE", "from": "2026-01-01", "to": "2026-03-01", "limit": 5,
	})
	require.Len(t, views, 1)
	require.EqualValues(t, 3, views[0]["lot_id"])

	filter := r.ledger.filter
	require.Equal(t, 2, *filter.InstrumentID)
	require.EqualValues(t, 3, *filter.LotID)
	require.Equal(t, "SALE", filter.EventType)
	require.Equal(t, day("2026-03-01"), *filter.To)
	require.Equal(t, 5, filter.Limit)

	lots := callList(t, r.HandleListLots, map[string]any{"instrument_id": 2})
	require.Equal(t, "10", lots[0]["units"])
	require.Equal(t, 2, *r.ledger.lotsOf.InstrumentID)

	result, _ := call(t, r.HandleListTransactions, map[string]any{"from": "soon"})
	require.Contains(t, errorText(t, result), "from")
}

func TestGetPortfolio(t *testing.T) {
	r := newRig(t)
	r.valuations.valuations = []domain.Valuation{
		{InstrumentID: 2, Class: domain.ClassBankFixed, Method: domain.MethodAccrual, GrossValue: "1100", EstimatedTax: "20", NetValue: "1080", ValueDate: day("2026-03-02")},
		{InstrumentID: 4, Class: domain.ClassListed, Method: domain.MethodMarked, Units: "3", GrossValue: "365.82", NetWithheld: "tax basis unknown", Incomplete: []string{"price is 6 days old"}},
	}

	result, view := call(t, r.HandleGetPortfolio, nil)
	require.False(t, result.IsError, result.Content)
	require.Equal(t, day("2026-03-03"), r.valuations.date, "today in São Paulo")
	require.Equal(t, "2026-03-03", view["date"])

	totals := view["totals"].(map[string]any)
	require.Equal(t, "1465.82", totals["gross_value"])
	require.NotContains(t, totals, "usd", "no foreign currency, no foreign figures")
	require.NotContains(t, view, "fx")
	require.Nil(t, totals["net_value"])
	require.EqualValues(t, 1, totals["net_withheld"])
	require.EqualValues(t, 1, totals["incomplete"])

	classes := view["classes"].([]any)
	require.Len(t, classes, 2)
	require.Equal(t, "BANK_FIXED", classes[0].(map[string]any)["class"])
	require.Equal(t, "1080.00", classes[0].(map[string]any)["net_value"])

	holdings := view["holdings"].([]any)
	require.Equal(t, "CDB bank", holdings[0].(map[string]any)["name"])
	require.Equal(t, "tax basis unknown", holdings[1].(map[string]any)["net_withheld"])

	_, _ = call(t, r.HandleGetPortfolio, map[string]any{"date": "2026-01-15"})
	require.Equal(t, day("2026-01-15"), r.valuations.date)

	result, _ = call(t, r.HandleGetPortfolio, map[string]any{"date": "15/01"})
	require.Contains(t, errorText(t, result), "date")
}

func TestRecordValue(t *testing.T) {
	r := newRig(t)
	latest := day("2026-03-02")
	r.snapshots.latest = &latest

	result, view := call(t, r.HandleRecordValue, map[string]any{
		"instrument_id": 2, "date": "2026-02-27", "gross_value": "5000.25", "market_value": 4990, "notes": "app",
	})
	require.False(t, result.IsError, result.Content)
	require.Equal(t, true, view["recorded"])
	require.Equal(t, "2026-02-27", view["rebuild_from"])

	report := r.valuations.reported[0]
	require.Equal(t, 2, report.InstrumentID)
	require.EqualValues(t, "5000.25", report.GrossValue)
	require.EqualValues(t, "4990", report.MarketValue)

	result, _ = call(t, r.HandleRecordValue, map[string]any{"instrument_id": 2, "date": "2026-02-27"})
	require.Contains(t, errorText(t, result), "gross_value")
}

func TestGetSnapshots(t *testing.T) {
	r := newRig(t)
	r.snapshots.rows = []domain.Snapshot{
		{BusinessDay: day("2026-03-02"), InstrumentID: 2, GrossValue: "1100", EstimatedTax: "20", NetValue: "1080", ValueDate: day("2026-03-02")},
		{BusinessDay: day("2026-03-02"), InstrumentID: 4, GrossValue: "300", EstimatedTax: "0", NetValue: "300", ValueDate: day("2026-02-27"), CarriedForward: true},
		{BusinessDay: day("2026-02-27"), InstrumentID: 2, GrossValue: "1090", NetWithheld: "no rule", ValueDate: day("2026-02-27")},
	}

	result, _ := call(t, r.HandleGetSnapshots, map[string]any{"instrument_id": 2, "from": "2026-02-01", "limit": 10})
	require.False(t, result.IsError, result.Content)
	require.Equal(t, 2, r.snapshots.filter.InstrumentID)
	require.Equal(t, 10, r.snapshots.filter.Limit)

	days := callList(t, r.HandleGetSnapshots, nil)
	require.Len(t, days, 2)
	require.Equal(t, "2026-03-02", days[0]["business_day"])
	require.Equal(t, "1400.00", days[0]["totals"].(map[string]any)["gross_value"])
	require.Equal(t, "1380.00", days[0]["totals"].(map[string]any)["net_value"])
	require.Len(t, days[0]["holdings"], 2)
	require.Nil(t, days[1]["totals"].(map[string]any)["net_value"])

	r.snapshots.rows = nil
	require.Empty(t, callList(t, r.HandleGetSnapshots, nil))
}

type fakeForeign struct {
	rates map[time.Time]*domain.FXRate
	asked []time.Time
	off   bool
}

func (f *fakeForeign) Enabled() bool { return !f.off }

func (f *fakeForeign) Rates(_ context.Context, dates []time.Time) map[time.Time]*domain.FXRate {
	f.asked = dates

	found := map[time.Time]*domain.FXRate{}

	for _, date := range dates {
		if rate, ok := f.rates[date]; ok {
			found[date] = rate
		}
	}

	return found
}

func TestPortfolioInTheForeignCurrency(t *testing.T) {
	r := newRig(t)
	r.valuations.valuations = []domain.Valuation{
		{InstrumentID: 2, Class: domain.ClassBankFixed, Method: domain.MethodAccrual, GrossValue: "1100.123456", EstimatedTax: "20", NetValue: "1080.123456", ValueDate: day("2026-03-02"),
			Lots: []domain.LotTax{{LotID: 1, OpenedOn: day("2026-01-02"), DaysHeld: 60, Gain: "100.456789", EstimatedTax: "20.5"}}},
		{InstrumentID: 4, Class: domain.ClassLiability, Method: domain.MethodAccrual, GrossValue: "-550", EstimatedTax: "0", NetValue: "-550", ValueDate: day("2026-03-02")},
	}
	foreign := &fakeForeign{rates: map[time.Time]*domain.FXRate{
		day("2026-03-03"): {Currency: "USD", Rate: "5.5", Date: day("2026-03-02")},
	}}
	r.SetForeignRates(foreign)

	result, view := call(t, r.HandleGetPortfolio, nil)
	require.False(t, result.IsError, result.Content)
	require.Equal(t, []time.Time{day("2026-03-03")}, foreign.asked)
	require.Equal(t, map[string]any{"currency": "USD", "rate": "5.5", "rate_date": "2026-03-02"}, view["fx"])

	totals := view["totals"].(map[string]any)
	require.Equal(t, "550.12", totals["gross_value"], "BRL to cents")
	require.Equal(t, map[string]any{
		"gross_value": "100.02", "estimated_tax": "3.64", "net_value": "96.39",
		"assets_gross": "200.02", "liabilities": "-100.00", "net_worth": "100.02",
	}, totals["usd"], "converted from the BRL total, not summed from rounded holdings")

	holdings := view["holdings"].([]any)
	first := holdings[0].(map[string]any)
	require.Equal(t, "1100.12", first["gross_value"])
	require.Equal(t, map[string]any{"gross_value": "200.02", "estimated_tax": "3.64", "net_value": "196.39", "market_value": nil}, first["usd"])
	require.Equal(t, "100.46", first["lots"].([]any)[0].(map[string]any)["gain"], "lots in BRL to cents")
	require.Equal(t, "-100.00", holdings[1].(map[string]any)["usd"].(map[string]any)["gross_value"])

	classes := view["classes"].([]any)
	require.Equal(t, "BANK_FIXED", classes[0].(map[string]any)["class"])
	require.Contains(t, classes[0], "usd")

	t.Run("another currency is another key", func(t *testing.T) {
		foreign.rates[day("2026-03-03")] = &domain.FXRate{Currency: "EUR", Rate: "6", Date: day("2026-03-02")}

		_, view := call(t, r.HandleGetPortfolio, nil)
		require.Contains(t, view["totals"], "eur")
		require.NotContains(t, view["totals"], "usd")
	})

	t.Run("no rate leaves BRL alone", func(t *testing.T) {
		delete(foreign.rates, day("2026-03-03"))

		_, view := call(t, r.HandleGetPortfolio, nil)
		require.NotContains(t, view, "fx")
		require.NotContains(t, view["totals"], "usd")
		require.Equal(t, "550.12", view["totals"].(map[string]any)["gross_value"])
	})

	t.Run("a foreign currency that is off asks no one", func(t *testing.T) {
		foreign.off, foreign.asked = true, nil

		_, view := call(t, r.HandleGetPortfolio, nil)
		require.Nil(t, foreign.asked)
		require.NotContains(t, view, "fx")
	})
}

func TestSnapshotsInTheForeignCurrency(t *testing.T) {
	r := newRig(t)
	r.snapshots.rows = []domain.Snapshot{
		{BusinessDay: day("2026-03-02"), InstrumentID: 2, GrossValue: "1100", EstimatedTax: "20", NetValue: "1080", ValueDate: day("2026-03-02")},
		{BusinessDay: day("2026-03-02"), InstrumentID: 4, GrossValue: "300", EstimatedTax: "0", NetValue: "300", ValueDate: day("2026-02-27")},
		{BusinessDay: day("2026-02-27"), InstrumentID: 2, GrossValue: "1090", EstimatedTax: "0", NetValue: "1090", ValueDate: day("2026-02-27")},
	}
	foreign := &fakeForeign{rates: map[time.Time]*domain.FXRate{
		day("2026-03-02"): {Currency: "USD", Rate: "5", Date: day("2026-03-02")},
		day("2026-02-27"): {Currency: "USD", Rate: "4", Date: day("2026-02-27")},
	}}
	r.SetForeignRates(foreign)

	days := callList(t, r.HandleGetSnapshots, nil)
	require.Equal(t, []time.Time{day("2026-03-02"), day("2026-02-27")}, foreign.asked, "one lookup for every day")
	require.Len(t, days, 2)

	require.Equal(t, map[string]any{"currency": "USD", "rate": "5", "rate_date": "2026-03-02"}, days[0]["fx"])
	require.Equal(t, "280.00", days[0]["totals"].(map[string]any)["usd"].(map[string]any)["gross_value"])
	require.Equal(t, "220.00", days[0]["holdings"].([]any)[0].(map[string]any)["usd"].(map[string]any)["gross_value"])

	require.Equal(t, "4", days[1]["fx"].(map[string]any)["rate"], "each day at its own close")
	require.Equal(t, "272.50", days[1]["totals"].(map[string]any)["usd"].(map[string]any)["gross_value"])
}

func TestRebuildSnapshots(t *testing.T) {
	r := newRig(t)
	r.updates.updates = []updatelog.Update{{ID: 9, DataType: domain.DataTypeSnapshots, Status: updatelog.StatusCompleted, RecordsUpdated: 4, Reason: "rebuild"}}

	_, view := call(t, r.HandleRebuildSnapshots, map[string]any{"from": "2026-02-01", "to": "2026-02-28"})
	require.Equal(t, day("2026-02-01"), r.rebuilder.from)
	require.Equal(t, day("2026-02-28"), r.rebuilder.to)
	require.Equal(t, "rebuild", view["update"].(map[string]any)["reason"])
	require.Equal(t, domain.DataTypeSnapshots, r.updates.filter.DataType)

	r.rebuilder.err = domain.ErrInvalidInput

	result, _ := call(t, r.HandleRebuildSnapshots, map[string]any{"from": "2026-02-01", "to": "2026-02-28"})
	require.True(t, result.IsError)

	result, _ = call(t, r.HandleRebuildSnapshots, map[string]any{"from": "2026-02-01"})
	require.Contains(t, errorText(t, result), "to")
}

func TestPrices(t *testing.T) {
	r := newRig(t)

	views := callList(t, r.HandleGetPrices, map[string]any{"instrument_id": 4, "from": "2026-03-01"})
	require.Equal(t, "121.94", views[0]["price"])
	require.EqualValues(t, 900, views[0]["volume"])
	require.Equal(t, 4, r.prices.filter.InstrumentID)

	result, _ := call(t, r.HandleGetPrices, map[string]any{})
	require.Contains(t, errorText(t, result), "instrument_id")

	latest := day("2026-03-02")
	r.snapshots.latest = &latest

	_, view := call(t, r.HandleRecordPrice, map[string]any{
		"instrument_id": 4, "date": "2026-03-02", "price": 121.94, "high": "122.5", "low": "121", "volume": 0,
	})
	require.Equal(t, "2026-03-02", view["rebuild_from"])

	price := r.prices.upserted[0]
	require.EqualValues(t, "121.94", price.Price)
	require.EqualValues(t, "122.5", price.High)
	require.Equal(t, int64(0), *price.Volume)

	_, _ = call(t, r.HandleRecordPrice, map[string]any{"instrument_id": 4, "date": "2026-03-03", "price": "122"})
	require.Nil(t, r.prices.upserted[1].Volume)

	result, _ = call(t, r.HandleRecordPrice, map[string]any{"instrument_id": 4, "date": "2026-03-03"})
	require.Contains(t, errorText(t, result), "price")
}

func TestRates(t *testing.T) {
	r := newRig(t)

	_, view := call(t, r.HandleGetRates, map[string]any{"index_name": "cdi"})
	require.Nil(t, view["gaps"], "no range, no gaps")
	require.False(t, r.rates.gaps)
	require.Equal(t, "cdi", r.rates.filter.IndexName)

	_, view = call(t, r.HandleGetRates, map[string]any{"index_name": "CDI", "from": "2026-03-01", "to": "2026-03-04"})
	require.True(t, r.rates.gaps)
	require.Equal(t, []any{"2026-03-03"}, view["gaps"].(map[string]any)["missing"])
	require.Equal(t, "0.0551", view["rates"].([]any)[0].(map[string]any)["value"])

	_, view = call(t, r.HandleRecordRate, map[string]any{"index_name": "cdi", "date": "2026-03-03", "value": 0.0551})
	require.Equal(t, true, view["recorded"])
	require.EqualValues(t, "0.0551", r.rates.upserted[0].Value)

	result, _ := call(t, r.HandleRecordRate, map[string]any{"index_name": "cdi", "value": "0.05"})
	require.Contains(t, errorText(t, result), "date")
}

func TestRefresh(t *testing.T) {
	r := newRig(t)
	r.updates.updates = []updatelog.Update{
		{ID: 1, DataType: domain.DataTypeRates, Status: updatelog.StatusCompleted, RecordsUpdated: 3},
		{ID: 2, DataType: domain.DataTypePrices, Status: updatelog.StatusIncomplete, ErrorMessage: "one instrument failed"},
	}

	_, view := call(t, r.HandleRefreshRates, nil)
	require.Equal(t, 1, r.ratesJob.runs)
	require.EqualValues(t, 3, view["update"].(map[string]any)["records_updated"])

	_, view = call(t, r.HandleRefreshPrices, nil)
	require.Equal(t, 1, r.pricesJob.runs)
	require.Equal(t, "incomplete", view["update"].(map[string]any)["status"])

	r.pricesJob.err = errors.New("brapi: 500")

	result, _ := call(t, r.HandleRefreshPrices, nil)
	require.Equal(t, "internal error, see the server logs", errorText(t, result))
}

func TestListUpdates(t *testing.T) {
	r := newRig(t)
	provider := "bcb"
	from := day("2026-03-01")
	r.updates.updates = []updatelog.Update{{
		ID: 1, Provider: &provider, DataType: domain.DataTypeRates, Status: updatelog.StatusCompleted,
		StartedAt: time.Date(2026, 3, 3, 11, 0, 0, 0, time.UTC), CompletedAt: time.Date(2026, 3, 3, 11, 1, 0, 0, time.UTC), DateFrom: &from,
	}}

	views := callList(t, r.HandleListUpdates, map[string]any{"data_type": "rates", "status": "completed", "limit": 3})
	require.Equal(t, "bcb", views[0]["provider"])
	require.Equal(t, "2026-03-01", views[0]["date_from"])
	require.Nil(t, views[0]["date_to"])
	require.Equal(t, updatelog.Filter{DataType: "rates", Status: "completed", Limit: 3}, r.updates.filter)
}

func TestGetStatus(t *testing.T) {
	healthy := func(r *rig) {
		latest := day("2026-03-02")
		r.snapshots.latest, r.snapshots.first = &latest, &latest
		r.rates.latest = map[string]*decimal.Date{domain.IndexCDI: &latest, domain.IndexSelic: &latest, domain.IndexIPCA: &latest}
		r.prices.priced = []domain.PricedInstrument{{ID: 4, Name: "IMAB11"}}
		r.prices.latest = map[int]*domain.Price{4: {Date: day("2026-03-02")}}
		r.updates.updates = []updatelog.Update{{DataType: domain.DataTypeRates, Status: updatelog.StatusCompleted}}
	}

	t.Run("healthy", func(t *testing.T) {
		r := newRig(t)
		healthy(r)

		_, view := call(t, r.HandleGetStatus, nil)
		require.Equal(t, true, view["healthy"], view["problems"])
		require.Equal(t, "2026-03-02", view["snapshots_expected_through"], "the business day before Tuesday the 3rd")
		require.Equal(t, "2026-03-02", view["latest_price_date"])
		require.EqualValues(t, 2, view["instruments"])
	})

	t.Run("problems", func(t *testing.T) {
		r := newRig(t)
		healthy(r)

		old := day("2026-02-20")
		r.snapshots.latest = &old
		r.rates.latest[domain.IndexIPCA] = nil
		r.prices.priced = append(r.prices.priced, domain.PricedInstrument{ID: 5, Name: "Fund"})
		r.updates.updates = []updatelog.Update{{DataType: domain.DataTypeRates, Status: updatelog.StatusFailed}}

		_, view := call(t, r.HandleGetStatus, nil)
		require.Equal(t, false, view["healthy"])
		require.Len(t, view["problems"], 4)
	})

	t.Run("events given up on make it unhealthy, expired ones do not", func(t *testing.T) {
		r := newRig(t)
		healthy(r)

		subject := "2026-12-01"
		created := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
		r.events.expired = []domain.Event{{ID: 4, Type: "notification.price.target", CreatedAt: created}}

		_, view := call(t, r.HandleGetStatus, nil)
		require.Equal(t, true, view["healthy"], view["problems"])
		require.Len(t, view["expired_events"], 1)
		require.Empty(t, view["given_up_events"])

		r.events.givenUp = []domain.Event{{ID: 9, Type: "notification.snapshot.incomplete", Subject: &subject, CreatedAt: created, Failures: 10}}

		_, view = call(t, r.HandleGetStatus, nil)
		require.Equal(t, false, view["healthy"])

		event := view["given_up_events"].([]any)[0].(map[string]any)
		require.EqualValues(t, 9, event["id"])
		require.Equal(t, "2026-12-01", event["subject"])
		require.Equal(t, "2026-12-02T12:00:00Z", event["recorded_at"])
		require.NotContains(t, event, "data", "an event's own data is never shown")
	})

	t.Run("nothing held yet", func(t *testing.T) {
		r := newRig(t)
		healthy(r)

		r.snapshots.latest, r.snapshots.first = nil, nil

		_, view := call(t, r.HandleGetStatus, nil)
		require.Equal(t, true, view["healthy"], view["problems"])
	})
}

func TestRemoveEvent(t *testing.T) {
	r := newRig(t)

	_, view := call(t, r.HandleRemoveEvent, map[string]any{"id": 9})
	require.EqualValues(t, 9, view["removed"])
	require.Equal(t, []int64{9}, r.events.removed)

	result, _ := call(t, r.HandleRemoveEvent, map[string]any{})
	require.Contains(t, errorText(t, result), "id")

	r.events.err = domain.ErrEventNotRemovable

	result, _ = call(t, r.HandleRemoveEvent, map[string]any{"id": 3})
	require.Contains(t, errorText(t, result), "not")

	r.events.err = domain.ErrEventNotFound

	result, _ = call(t, r.HandleRemoveEvent, map[string]any{"id": 3})
	require.Contains(t, errorText(t, result), "not found")
}
