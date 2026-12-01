package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/listing"
)

// Event types of the ledger.
const (
	EventPurchase     = "PURCHASE"
	EventSale         = "SALE"
	EventRedemption   = "REDEMPTION"
	EventAmortization = "AMORTIZATION"
	EventQuotaCut     = "QUOTA_CUT"
	EventCoupon       = "COUPON"
	EventTax          = "TAX"
	EventBorrow       = "BORROW"
	EventRepayment    = "REPAYMENT"
)

const maxNotesLength = 1000

// How an event moves units, cash and its lot.
const (
	unitsNone = iota
	unitsIn
	unitsOut
)

const (
	lotOpens = iota
	lotRequired
	lotOptional
)

// eventRule is what an event type allows. cash is the sign of the cash amount: 1 in, -1 out, 0 none.
type eventRule struct {
	units int
	cash  int
	lot   int
	fee   bool
	// allowed reports whether the instrument may have the event.
	allowed func(Instrument) bool
}

func marked(i Instrument) bool    { return i.ValuationMethod == MethodMarked }
func asset(i Instrument) bool     { return i.Class != ClassLiability }
func liability(i Instrument) bool { return i.Class == ClassLiability }
func fund(i Instrument) bool      { return i.Class == ClassFund }
func hasTerms(i Instrument) bool  { return i.Terms != nil }

var eventRules = map[string]eventRule{
	EventPurchase:     {units: unitsIn, cash: -1, lot: lotOpens, fee: true, allowed: asset},
	EventSale:         {units: unitsOut, cash: 1, lot: lotRequired, fee: true, allowed: marked},
	EventRedemption:   {units: unitsOut, cash: 1, lot: lotRequired, fee: true, allowed: asset},
	EventAmortization: {units: unitsNone, cash: 1, lot: lotRequired, allowed: asset},
	EventQuotaCut:     {units: unitsOut, cash: 0, lot: lotRequired, allowed: fund},
	EventCoupon:       {units: unitsNone, cash: 1, lot: lotOptional, allowed: hasTerms},
	EventTax:          {units: unitsNone, cash: -1, lot: lotOptional, allowed: asset},
	EventBorrow:       {units: unitsNone, cash: 1, lot: lotOpens, allowed: liability},
	EventRepayment:    {units: unitsNone, cash: -1, lot: lotRequired, allowed: liability},
}

// Transaction is a stored ledger entry. LotID is the lot the event opened or acts on, 0 for
// a coupon or tax on the whole holding.
type Transaction struct {
	ID             int64
	InstrumentID   int
	LotID          int64
	EventType      string
	QuantityChange decimal.Decimal
	CashAmount     decimal.Decimal
	Fee            decimal.Decimal // part of CashAmount, never additional
	ExecutedAt     time.Time
	EffectiveDate  decimal.Date
	Notes          string
}

// DraftTransaction is caller input that is not yet saved. An empty amount means zero. LotID is
// 0 for an event that opens a lot. YieldAtPurchase is for a purchase whose lot has one.
type DraftTransaction struct {
	InstrumentID    int
	LotID           int64
	EventType       string
	QuantityChange  decimal.Decimal
	CashAmount      decimal.Decimal
	Fee             decimal.Decimal
	ExecutedAt      time.Time
	EffectiveDate   decimal.Date
	Notes           string
	YieldAtPurchase decimal.Decimal
}

// RecordResult is the outcome of recording a transaction.
type RecordResult struct {
	Transaction Transaction
}

// Lot is one investment: its opening, and what it holds now.
type Lot struct {
	ID              int64
	InstrumentID    int
	OpenedOn        decimal.Date
	YieldAtPurchase decimal.Decimal // empty when none
	Principal       decimal.Decimal // the cash that opened the lot, positive
	Units           decimal.Decimal // held now, zero for holdings not valued by units
}

// TransactionFilter selects ledger entries to list.
type TransactionFilter struct {
	InstrumentID *int
	LotID        *int64
	EventType    string        // empty for any
	From         *decimal.Date // inclusive effective date
	To           *decimal.Date // inclusive effective date
	Limit        int           // zero means the default, capped at the maximum
}

// LotFilter selects lots to list.
type LotFilter struct {
	InstrumentID *int
}

// Normalize trims and upper-cases the event type and fills the defaults: zero amounts.
func (d DraftTransaction) Normalize() DraftTransaction {
	d.EventType = upper(d.EventType)
	d.Notes = strings.TrimSpace(d.Notes)
	d.QuantityChange = zeroIfEmpty(d.QuantityChange)
	d.CashAmount = zeroIfEmpty(d.CashAmount)
	d.Fee = zeroIfEmpty(d.Fee)
	d.YieldAtPurchase = decimal.Decimal(strings.TrimSpace(string(d.YieldAtPurchase)))

	return d
}

func zeroIfEmpty(value decimal.Decimal) decimal.Decimal {
	if trimmed := decimal.Decimal(strings.TrimSpace(string(value))); trimmed != "" {
		return trimmed
	}

	return "0"
}

// Validate checks a normalized draft on its own: the type, amounts, dates, notes, fee, cash sign and lot.
func (d DraftTransaction) Validate() error {
	rule, ok := eventRules[d.EventType]
	if !ok {
		return fmt.Errorf("%w: unknown event type %q", ErrInvalidInput, d.EventType)
	}

	if d.InstrumentID < 1 {
		return fmt.Errorf("%w: instrument id is required", ErrInvalidInput)
	}

	if d.ExecutedAt.IsZero() || d.EffectiveDate.IsZero() {
		return fmt.Errorf("%w: executed_at and effective_date are required", ErrInvalidInput)
	}

	if utf8.RuneCountInString(d.Notes) > maxNotesLength {
		return fmt.Errorf("%w: notes exceed %d characters", ErrInvalidInput, maxNotesLength)
	}

	cash, err := decimal.Parse(string(d.CashAmount))
	if err != nil {
		return fmt.Errorf("cash_amount: %w", err)
	}

	if cash.Sign() != rule.cash {
		return fmt.Errorf("%w: cash amount of a %s must be %s", ErrInvalidInput, d.EventType, signWord(rule.cash))
	}

	if err := d.validateFee(rule); err != nil {
		return err
	}

	if err := d.validateLot(rule); err != nil {
		return err
	}

	return d.validateYield()
}

func (d DraftTransaction) validateFee(rule eventRule) error {
	fee, err := decimal.Parse(string(d.Fee))
	if err != nil {
		return fmt.Errorf("fee: %w", err)
	}

	if fee.Sign() < 0 {
		return fmt.Errorf("%w: fee must not be negative", ErrInvalidInput)
	}

	if fee.Sign() > 0 && !rule.fee {
		return fmt.Errorf("%w: a %s has no fee", ErrInvalidInput, d.EventType)
	}

	return nil
}

func (d DraftTransaction) validateLot(rule eventRule) error {
	switch {
	case d.LotID < 0:
		return fmt.Errorf("%w: lot id must be positive", ErrInvalidInput)
	case rule.lot == lotOpens && d.LotID != 0:
		return fmt.Errorf("%w: a %s opens a lot, so it names none", ErrInvalidInput, d.EventType)
	case rule.lot == lotRequired && d.LotID == 0:
		return fmt.Errorf("%w: a %s needs the lot it acts on", ErrInvalidInput, d.EventType)
	}

	return nil
}

func (d DraftTransaction) validateYield() error {
	if d.YieldAtPurchase == "" {
		return nil
	}

	if d.EventType != EventPurchase {
		return fmt.Errorf("%w: a yield at purchase is only for a %s", ErrInvalidInput, EventPurchase)
	}

	yield, err := decimal.Parse(string(d.YieldAtPurchase))
	if err != nil {
		return fmt.Errorf("yield_at_purchase: %w", err)
	}

	if yield.Sign() <= 0 {
		return fmt.Errorf("%w: yield at purchase must be over zero", ErrInvalidInput)
	}

	return nil
}

// ValidateFor checks a validated draft against the instrument: the event is allowed for it and the
// units are zero unless it is marked, and then move in the direction of the event.
func (d DraftTransaction) ValidateFor(instrument Instrument) error {
	rule := eventRules[d.EventType]

	if !rule.allowed(instrument) {
		return fmt.Errorf("%w: a %s is not allowed for %s instrument %q (%s)",
			ErrInvalidInput, d.EventType, instrument.Class, instrument.Name, instrument.ValuationMethod)
	}

	units, err := decimal.Parse(string(d.QuantityChange))
	if err != nil {
		return fmt.Errorf("quantity_change: %w", err)
	}

	want := unitsNone
	if marked(instrument) {
		want = rule.units
	}

	switch {
	case want == unitsNone && units.Sign() != 0:
		return fmt.Errorf("%w: units move only on marked instruments, and a %s moves none", ErrInvalidInput, d.EventType)
	case want == unitsIn && units.Sign() <= 0:
		return fmt.Errorf("%w: units of a %s must be positive", ErrInvalidInput, d.EventType)
	case want == unitsOut && units.Sign() >= 0:
		return fmt.Errorf("%w: units of a %s must be negative", ErrInvalidInput, d.EventType)
	}

	return nil
}

// Opens reports whether the event type opens a lot.
func (d DraftTransaction) Opens() bool { return eventRules[d.EventType].lot == lotOpens }

func signWord(sign int) string {
	switch sign {
	case 1:
		return "positive"
	case -1:
		return "negative"
	}

	return "zero"
}

// Normalize trims and upper-cases the event type and applies the list limit.
func (f TransactionFilter) Normalize() (TransactionFilter, error) {
	if err := listing.ValidateLimit(f.Limit); err != nil {
		return f, err
	}

	f.Limit = listing.ResolveLimit(f.Limit)
	f.EventType = upper(f.EventType)

	if f.EventType != "" {
		if _, ok := eventRules[f.EventType]; !ok {
			return f, fmt.Errorf("%w: unknown event type %q", ErrInvalidInput, f.EventType)
		}
	}

	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return f, fmt.Errorf("%w: from is after to", ErrInvalidInput)
	}

	return f, nil
}
