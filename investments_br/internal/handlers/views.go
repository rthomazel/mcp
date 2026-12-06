package handlers

import (
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

// View types render domain values for the agent: snake_case keys, exact decimal strings, YYYY-MM-DD dates and
// null for absent values.

func formatDate(date decimal.Date) string { return date.Format(time.DateOnly) }

func optionalDateText(date decimal.Date) *string {
	if date.IsZero() {
		return nil
	}

	text := formatDate(date)

	return &text
}

func optionalDatePointer(date *decimal.Date) *string {
	if date == nil {
		return nil
	}

	return optionalDateText(*date)
}

func optionalText(value decimal.Decimal) *string {
	if value == "" {
		return nil
	}

	text := string(value)

	return &text
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

type termsView struct {
	IndexName       string  `json:"index_name"`
	IndexPercent    string  `json:"index_percent"`
	SpreadRate      string  `json:"spread_rate"`
	IssueDate       *string `json:"issue_date"`
	MaturityDate    *string `json:"maturity_date"`
	FaceValue       *string `json:"face_value"`
	CouponFrequency string  `json:"coupon_frequency"`
	CouponDay       int     `json:"coupon_day"`
	Amortization    string  `json:"amortization"`
}

type instrumentView struct {
	ID                  int        `json:"id"`
	Class               string     `json:"class"`
	Name                string     `json:"name"`
	ValuationMethod     string     `json:"valuation_method"`
	TaxCategory         string     `json:"tax_category"`
	TaxBasis            string     `json:"tax_basis"`
	Ticker              *string    `json:"ticker"`
	CNPJ                *string    `json:"cnpj"`
	Subclass            *string    `json:"subclass"`
	MaturityClass       *string    `json:"maturity_class"`
	Reference           *string    `json:"reference"`
	AgainstInstrumentID *int       `json:"against_instrument_id"`
	Terms               *termsView `json:"terms"`
}

func toInstrumentView(i domain.Instrument) instrumentView {
	view := instrumentView{
		ID: i.ID, Class: i.Class, Name: i.Name, ValuationMethod: i.ValuationMethod, TaxCategory: i.TaxCategory,
		TaxBasis: i.TaxBasis, Ticker: optionalString(i.Ticker), CNPJ: optionalString(i.CNPJ),
		Subclass: optionalString(i.Subclass), MaturityClass: optionalString(i.MaturityClass),
		Reference: optionalString(i.Reference),
	}

	if i.AgainstInstrumentID != 0 {
		view.AgainstInstrumentID = &i.AgainstInstrumentID
	}

	if t := i.Terms; t != nil {
		view.Terms = &termsView{
			IndexName: t.IndexName, IndexPercent: string(t.IndexPercent), SpreadRate: string(t.SpreadRate),
			IssueDate: optionalDateText(t.IssueDate), MaturityDate: optionalDateText(t.MaturityDate),
			FaceValue: optionalText(t.FaceValue), CouponFrequency: t.CouponFrequency, CouponDay: t.CouponDay,
			Amortization: t.Amortization,
		}
	}

	return view
}

type transactionView struct {
	ID             int64   `json:"id"`
	InstrumentID   int     `json:"instrument_id"`
	LotID          *int64  `json:"lot_id"`
	EventType      string  `json:"event_type"`
	QuantityChange string  `json:"quantity_change"`
	CashAmount     string  `json:"cash_amount"`
	Fee            string  `json:"fee"`
	ExecutedAt     string  `json:"executed_at"`
	EffectiveDate  string  `json:"effective_date"`
	Notes          *string `json:"notes"`
}

func toTransactionView(t domain.Transaction) transactionView {
	view := transactionView{
		ID: t.ID, InstrumentID: t.InstrumentID, EventType: t.EventType, QuantityChange: string(t.QuantityChange),
		CashAmount: string(t.CashAmount), Fee: string(t.Fee), ExecutedAt: t.ExecutedAt.Format(time.RFC3339),
		EffectiveDate: formatDate(t.EffectiveDate), Notes: optionalString(t.Notes),
	}

	if t.LotID != 0 {
		view.LotID = &t.LotID
	}

	return view
}

type lotView struct {
	ID              int64   `json:"id"`
	InstrumentID    int     `json:"instrument_id"`
	OpenedOn        string  `json:"opened_on"`
	YieldAtPurchase *string `json:"yield_at_purchase"`
	Principal       string  `json:"principal"`
	Units           string  `json:"units"`
}

func toLotView(l domain.Lot) lotView {
	return lotView{
		ID: l.ID, InstrumentID: l.InstrumentID, OpenedOn: formatDate(l.OpenedOn),
		YieldAtPurchase: optionalText(l.YieldAtPurchase), Principal: string(l.Principal), Units: string(l.Units),
	}
}

type totalsView struct {
	GrossValue   *string `json:"gross_value"`
	EstimatedTax *string `json:"estimated_tax"`
	NetValue     *string `json:"net_value"`
	AssetsGross  *string `json:"assets_gross"`
	Liabilities  *string `json:"liabilities"`
	NetWorth     *string `json:"net_worth"`
	Holdings     int     `json:"holdings"`
	Unvalued     int     `json:"unvalued"`
	NetWithheld  int     `json:"net_withheld"`
	Incomplete   int     `json:"incomplete"`

	// currency and foreign are the totals in the display currency, written under its lower case code.
	currency string
	foreign  *foreignTotals
}

func toTotalsView(t domain.Totals, c converter) totalsView {
	view := totalsView{
		GrossValue: cents(t.GrossValue), EstimatedTax: cents(t.EstimatedTax),
		NetValue: cents(t.NetValue), AssetsGross: cents(t.AssetsGross),
		Liabilities: cents(t.Liabilities), NetWorth: cents(t.NetWorth),
		Holdings: t.Holdings, Unvalued: t.Unvalued,
		NetWithheld: t.NetWithheld, Incomplete: t.Incomplete,
	}

	if c.on() {
		view.currency = c.rate.Currency
		view.foreign = &foreignTotals{
			GrossValue: c.amount(t.GrossValue), EstimatedTax: c.amount(t.EstimatedTax), NetValue: c.amount(t.NetValue),
			AssetsGross: c.amount(t.AssetsGross), Liabilities: c.amount(t.Liabilities), NetWorth: c.amount(t.NetWorth),
		}
	}

	return view
}

type lotTaxView struct {
	LotID        int64  `json:"lot_id"`
	OpenedOn     string `json:"opened_on"`
	DaysHeld     int    `json:"days_held"`
	Gain         string `json:"gain"`
	IOF          string `json:"iof"`
	IncomeTax    string `json:"income_tax"`
	Credit       string `json:"credit"`
	EstimatedTax string `json:"estimated_tax"`
}

type curveCheckView struct {
	Date     string `json:"date"`
	Computed string `json:"computed"`
	Reported string `json:"reported"`
}

type holdingView struct {
	InstrumentID   int             `json:"instrument_id"`
	Name           string          `json:"name"`
	Class          string          `json:"class"`
	Method         string          `json:"method"`
	Units          *string         `json:"units"`
	GrossValue     *string         `json:"gross_value"`
	EstimatedTax   *string         `json:"estimated_tax"`
	NetValue       *string         `json:"net_value"`
	NetWithheld    *string         `json:"net_withheld"`
	MarketValue    *string         `json:"market_value"`
	ValueDate      *string         `json:"value_date"`
	CarriedForward bool            `json:"carried_forward"`
	Lots           []lotTaxView    `json:"lots"`
	CurveCheck     *curveCheckView `json:"curve_check"`
	Incomplete     []string        `json:"incomplete"`

	// currency and foreign are the holding in the display currency, written under its lower case code.
	currency string
	foreign  *foreignHolding
}

func toHoldingView(v domain.Valuation, name string, c converter) holdingView {
	view := holdingView{
		InstrumentID: v.InstrumentID, Name: name, Class: v.Class, Method: v.Method, Units: optionalText(v.Units),
		GrossValue: cents(v.GrossValue), EstimatedTax: cents(v.EstimatedTax),
		NetValue: cents(v.NetValue), NetWithheld: optionalString(v.NetWithheld),
		MarketValue: cents(v.MarketValue), ValueDate: optionalDateText(v.ValueDate),
		CarriedForward: v.CarriedForward, Lots: []lotTaxView{}, Incomplete: orEmpty(v.Incomplete),
	}

	if c.on() {
		view.currency = c.rate.Currency
		view.foreign = &foreignHolding{
			GrossValue: c.amount(v.GrossValue), EstimatedTax: c.amount(v.EstimatedTax),
			NetValue: c.amount(v.NetValue), MarketValue: c.amount(v.MarketValue),
		}
	}

	for _, lot := range v.Lots {
		view.Lots = append(view.Lots, lotTaxView{
			LotID: lot.LotID, OpenedOn: formatDate(lot.OpenedOn), DaysHeld: lot.DaysHeld, Gain: centsText(lot.Gain),
			IOF: centsText(lot.IOF), IncomeTax: centsText(lot.IncomeTax), Credit: centsText(lot.Credit),
			EstimatedTax: centsText(lot.EstimatedTax),
		})
	}

	if check := v.CurveCheck; check != nil {
		view.CurveCheck = &curveCheckView{Date: formatDate(check.Date), Computed: centsText(check.Computed), Reported: centsText(check.Reported)}
	}

	return view
}

func orEmpty(reasons []string) []string {
	if reasons == nil {
		return []string{}
	}

	return reasons
}

type classTotalsView struct {
	Class string `json:"class"`
	totalsView
}

type portfolioView struct {
	Date     string            `json:"date"`
	FX       *fxView           `json:"fx,omitempty"`
	Totals   totalsView        `json:"totals"`
	Classes  []classTotalsView `json:"classes"`
	Holdings []holdingView     `json:"holdings"`
}

type snapshotView struct {
	InstrumentID   int      `json:"instrument_id"`
	Method         string   `json:"method"`
	Units          *string  `json:"units"`
	GrossValue     *string  `json:"gross_value"`
	EstimatedTax   *string  `json:"estimated_tax"`
	NetValue       *string  `json:"net_value"`
	NetWithheld    *string  `json:"net_withheld"`
	MarketValue    *string  `json:"market_value"`
	ValueDate      string   `json:"value_date"`
	CarriedForward bool     `json:"carried_forward"`
	Incomplete     []string `json:"incomplete"`

	// currency and foreign are the snapshot in the display currency, written under its lower case code.
	currency string
	foreign  *foreignHolding
}

type snapshotDayView struct {
	BusinessDay string         `json:"business_day"`
	FX          *fxView        `json:"fx,omitempty"`
	Totals      totalsView     `json:"totals"`
	Holdings    []snapshotView `json:"holdings"`
}

func toSnapshotView(s domain.Snapshot, c converter) snapshotView {
	view := snapshotView{
		InstrumentID: s.InstrumentID, Method: s.Method, Units: optionalText(s.Units),
		GrossValue: cents(s.GrossValue), EstimatedTax: cents(s.EstimatedTax),
		NetValue: cents(s.NetValue), NetWithheld: optionalString(s.NetWithheld),
		MarketValue: cents(s.MarketValue), ValueDate: formatDate(s.ValueDate),
		CarriedForward: s.CarriedForward, Incomplete: orEmpty(s.Incomplete),
	}

	if c.on() {
		view.currency = c.rate.Currency
		view.foreign = &foreignHolding{
			GrossValue: c.amount(s.GrossValue), EstimatedTax: c.amount(s.EstimatedTax),
			NetValue: c.amount(s.NetValue), MarketValue: c.amount(s.MarketValue),
		}
	}

	return view
}

type priceView struct {
	InstrumentID   int     `json:"instrument_id"`
	Date           string  `json:"date"`
	Price          string  `json:"price"`
	High           *string `json:"high"`
	Low            *string `json:"low"`
	Volume         *int64  `json:"volume"`
	CarriedForward bool    `json:"carried_forward"`
}

func toPriceView(p domain.Price) priceView {
	return priceView{
		InstrumentID: p.InstrumentID, Date: formatDate(p.Date), Price: string(p.Price), High: optionalText(p.High),
		Low: optionalText(p.Low), Volume: p.Volume, CarriedForward: p.CarriedForward,
	}
}

type rateView struct {
	IndexName string `json:"index_name"`
	Date      string `json:"date"`
	Value     string `json:"value"`
}

type gapsView struct {
	Missing    []string `json:"missing"`
	Unexpected []string `json:"unexpected"`
}

type ratesView struct {
	Rates []rateView `json:"rates"`
	Gaps  *gapsView  `json:"gaps"`
}

func dateTexts(dates []decimal.Date) []string {
	texts := make([]string, 0, len(dates))
	for _, date := range dates {
		texts = append(texts, formatDate(date))
	}

	return texts
}

type updateView struct {
	ID             int64   `json:"id"`
	Provider       *string `json:"provider"`
	DataType       string  `json:"data_type"`
	StartedAt      string  `json:"started_at"`
	CompletedAt    string  `json:"completed_at"`
	Status         string  `json:"status"`
	RecordsUpdated int     `json:"records_updated"`
	ErrorMessage   *string `json:"error_message"`
	DateFrom       *string `json:"date_from"`
	DateTo         *string `json:"date_to"`
	Reason         *string `json:"reason"`
}

func toUpdateView(u updatelog.Update) updateView {
	return updateView{
		ID: u.ID, Provider: u.Provider, DataType: u.DataType, StartedAt: u.StartedAt.Format(time.RFC3339),
		CompletedAt: u.CompletedAt.Format(time.RFC3339), Status: u.Status, RecordsUpdated: u.RecordsUpdated,
		ErrorMessage: optionalString(u.ErrorMessage), DateFrom: optionalDatePointer(u.DateFrom),
		DateTo: optionalDatePointer(u.DateTo), Reason: optionalString(u.Reason),
	}
}

func toUpdateViews(updates []updatelog.Update) []updateView {
	views := make([]updateView, 0, len(updates))
	for _, update := range updates {
		views = append(views, toUpdateView(update))
	}

	return views
}
