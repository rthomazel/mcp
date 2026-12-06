package handlers

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

// ForeignRates gives the rate of the foreign currency on each of a set of dates, for the figures the tools show in
// it beside BRL. A date with no rate is left out; with none at all, the tools answer in BRL alone.
type ForeignRates interface {
	// Enabled reports whether there can be a rate.
	Enabled() bool
	// Rates returns the rate on each date, the close of the latest day on or before it.
	Rates(ctx context.Context, dates []decimal.Date) map[decimal.Date]*domain.FXRate
}

// SetForeignRates gives the tools the rates of the foreign currency; without it they answer in BRL alone.
func (h *Handler) SetForeignRates(rates ForeignRates) { h.foreign = rates }

// foreignRates returns the rate on each date, or none when the foreign currency is off.
func (h *Handler) foreignRates(ctx context.Context, dates []decimal.Date) map[decimal.Date]*domain.FXRate {
	if h.foreign == nil || !h.foreign.Enabled() {
		return nil
	}

	return h.foreign.Rates(ctx, dates)
}

// cents writes an amount in BRL rounded to cents; an empty amount is absent.
func cents(value decimal.Decimal) *string {
	if value == "" {
		return nil
	}

	text := centsText(value)

	return &text
}

// centsText writes an amount rounded to cents; text that is not a number is kept as it is.
func centsText(value decimal.Decimal) string {
	amount, err := domain.NewAmount(value)
	if err != nil {
		return string(value)
	}

	return string(amount.Fixed(2))
}

// converter turns BRL amounts into the foreign currency at one rate; without a rate it gives nothing.
type converter struct{ rate *domain.FXRate }

// on reports whether there is a rate.
func (c converter) on() bool { return c.rate != nil }

// amount is the BRL amount in the foreign currency, rounded to cents; absent without a rate or an amount.
func (c converter) amount(brl decimal.Decimal) *string {
	if c.rate == nil || brl == "" {
		return nil
	}

	converted, err := domain.ToCurrency(brl, c.rate.Rate)
	if err != nil {
		return nil
	}

	text := string(converted.Fixed(2))

	return &text
}

func (c converter) view() *fxView {
	if c.rate == nil {
		return nil
	}

	return &fxView{Currency: c.rate.Currency, Rate: string(c.rate.Rate), RateDate: formatDate(c.rate.Date)}
}

// fxView is the rate the foreign figures of a response were converted at.
type fxView struct {
	Currency string `json:"currency"`
	Rate     string `json:"rate"`
	RateDate string `json:"rate_date"`
}

type foreignTotals struct {
	GrossValue   *string `json:"gross_value"`
	EstimatedTax *string `json:"estimated_tax"`
	NetValue     *string `json:"net_value"`
	AssetsGross  *string `json:"assets_gross"`
	Liabilities  *string `json:"liabilities"`
	NetWorth     *string `json:"net_worth"`
}

type foreignHolding struct {
	GrossValue   *string `json:"gross_value"`
	EstimatedTax *string `json:"estimated_tax"`
	NetValue     *string `json:"net_value"`
	MarketValue  *string `json:"market_value"`
}

// withCurrencyKey writes base as a JSON object with one more member at the end: the foreign figures, under the
// currency in lower case (usd, eur). The currency is a value, not a field, so it cannot be a tag.
func withCurrencyKey(base any, currency string, foreign any) ([]byte, error) {
	data, err := json.Marshal(base)
	if err != nil || foreign == nil || currency == "" {
		return data, err
	}

	extra, err := json.Marshal(foreign)
	if err != nil {
		return nil, err
	}

	key, err := json.Marshal(strings.ToLower(currency))
	if err != nil {
		return nil, err
	}

	out := make([]byte, 0, len(data)+len(key)+len(extra)+2)
	out = append(out, data[:len(data)-1]...)
	out = append(out, ',')
	out = append(out, key...)
	out = append(out, ':')
	out = append(out, extra...)

	return append(out, '}'), nil
}

// MarshalJSON adds the totals in the foreign currency, when there are any.
func (v totalsView) MarshalJSON() ([]byte, error) {
	type plain totalsView

	var foreign any
	if v.foreign != nil {
		foreign = v.foreign
	}

	return withCurrencyKey(plain(v), v.currency, foreign)
}

// MarshalJSON adds the holding in the foreign currency, when there is any.
func (v holdingView) MarshalJSON() ([]byte, error) {
	type plain holdingView

	var foreign any
	if v.foreign != nil {
		foreign = v.foreign
	}

	return withCurrencyKey(plain(v), v.currency, foreign)
}

// MarshalJSON adds the snapshot in the foreign currency, when there is any.
func (v snapshotView) MarshalJSON() ([]byte, error) {
	type plain snapshotView

	var foreign any
	if v.foreign != nil {
		foreign = v.foreign
	}

	return withCurrencyKey(plain(v), v.currency, foreign)
}

// MarshalJSON puts the class before the totals, whose own encoding the embedded view would otherwise take over.
func (v classTotalsView) MarshalJSON() ([]byte, error) {
	totals, err := v.totalsView.MarshalJSON()
	if err != nil {
		return nil, err
	}

	class, err := json.Marshal(v.Class)
	if err != nil {
		return nil, err
	}

	out := append([]byte(`{"class":`), class...)
	out = append(out, ',')

	return append(out, totals[1:]...), nil
}
