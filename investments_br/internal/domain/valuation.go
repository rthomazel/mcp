package domain

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rthomazel/mcp/pkg/decimal"
)

// ValuationSettings are the valuation's tunables, taken from the server configuration.
type ValuationSettings struct {
	// StalePriceDays is the age in days of a price or quota past which the value is flagged.
	StalePriceDays int
	// StaleReportDays is the age in days of a reported value past which the value is flagged.
	StaleReportDays int
	// StaleRateDays is how many days old the latest rate of a daily index may be before the business days after it count
	// as missing; within it they are only not yet published.
	StaleRateDays int
	// TaxRules are the tax rules by category the net values are worked out from.
	TaxRules TaxRules
}

// Valuation is the value of one holding on a date. A liability has a negative value.
type Valuation struct {
	InstrumentID int
	Class        string
	Method       string
	Date         decimal.Date
	// Units held, for a marked holding; empty for the others.
	Units decimal.Decimal
	// GrossValue is empty when there is no source value at all.
	GrossValue decimal.Decimal
	// ValueDate is the date of the price, quota, rate or report the value rests on.
	ValueDate decimal.Date
	// CarriedForward is set when no new source value arrived that day and the last one is kept.
	CarriedForward bool
	// MarketValue is what a sale would fetch, from the latest report, for a holding with a reported pair.
	MarketValue decimal.Decimal
	// EstimatedTax is the tax a redemption of every lot on the date would cost, and NetValue the gross less it;
	// both are empty when NetWithheld says why the net is not known.
	EstimatedTax decimal.Decimal
	NetValue     decimal.Decimal
	NetWithheld  string
	// Lots are the tax of each lot, for a holding with a net worked out lot by lot.
	Lots []LotTax
	// CurveCheck compares the curve derived from the terms with the operator's own figure.
	CurveCheck *CurveCheck
	// Incomplete lists why the value cannot be trusted as it stands, empty when it can.
	Incomplete []string
}

// CurveCheck is the curve derived from the contract terms on the date of a report, beside the
// curve value the operator reported then. The difference is shown, not hidden.
type CurveCheck struct {
	Date     decimal.Date
	Computed decimal.Decimal
	Reported decimal.Decimal
}

// ValuationFilter selects the holdings to value.
type ValuationFilter struct {
	InstrumentID *int
}

// ReportedValue is a value the operator reported for a holding with no source, or the curve and
// market pair of a credit security. A liability's debt is entered as a positive amount.
type ReportedValue struct {
	InstrumentID int
	Date         decimal.Date
	// GrossValue is the curve value of a credit security, the reported value of a manual holding.
	GrossValue decimal.Decimal
	// MarketValue is what a sale would fetch, for credit securities; empty for none.
	MarketValue decimal.Decimal
	EnteredAt   time.Time
	Notes       string
}

// ValuationStore values the holdings and keeps the values the operator reports.
type ValuationStore interface {
	// GetValuations values every holding opened on or before date, ordered by name then id. A holding
	// that cannot be valued completely is returned with the reasons. Returns ErrInvalidInput.
	GetValuations(ctx context.Context, date decimal.Date, filter ValuationFilter) ([]Valuation, error)
	// RecordReportedValue validates and stores a reported value, replacing the one for the same
	// holding and date. Returns ErrInvalidInput or ErrInstrumentNotFound.
	RecordReportedValue(ctx context.Context, report ReportedValue) error
}

// Normalize trims the notes and the amounts.
func (r ReportedValue) Normalize() ReportedValue {
	r.GrossValue = decimal.Decimal(strings.TrimSpace(string(r.GrossValue)))
	r.MarketValue = decimal.Decimal(strings.TrimSpace(string(r.MarketValue)))
	r.Notes = strings.TrimSpace(r.Notes)

	return r
}

// Validate checks a normalized report on its own: the holding, the date, positive amounts and the notes.
func (r ReportedValue) Validate() error {
	if r.InstrumentID < 1 {
		return fmt.Errorf("%w: instrument id is required", ErrInvalidInput)
	}

	if r.Date.IsZero() {
		return fmt.Errorf("%w: as of date is required", ErrInvalidInput)
	}

	if err := positive("gross value", r.GrossValue, true); err != nil {
		return err
	}

	if err := positive("market value", r.MarketValue, false); err != nil {
		return err
	}

	if len([]rune(r.Notes)) > maxNotesLength {
		return fmt.Errorf("%w: notes exceed %d characters", ErrInvalidInput, maxNotesLength)
	}

	return nil
}

// ValidateFor checks the report against the instrument: manual holdings and accrual holdings, whose
// curve the report checks, take reports; a market value is for credit securities.
func (r ReportedValue) ValidateFor(instrument Instrument) error {
	if instrument.ValuationMethod == MethodMarked {
		return fmt.Errorf("%w: a marked instrument takes its value from prices, not reports", ErrInvalidInput)
	}

	if r.MarketValue != "" && instrument.Class != ClassCreditSecurity {
		return fmt.Errorf("%w: a market value is only for a %s", ErrInvalidInput, ClassCreditSecurity)
	}

	return nil
}

func positive(name string, value decimal.Decimal, required bool) error {
	if value == "" {
		if required {
			return fmt.Errorf("%w: %s is required", ErrInvalidInput, name)
		}

		return nil
	}

	parsed, err := decimal.Parse(string(value))
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}

	if parsed.Sign() <= 0 {
		return fmt.Errorf("%w: %s must be over zero", ErrInvalidInput, name)
	}

	return nil
}
