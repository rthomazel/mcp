package domain

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Classes of holding.
const (
	ClassListed         = "LISTED"
	ClassBankFixed      = "BANK_FIXED"
	ClassCreditSecurity = "CREDIT_SECURITY"
	ClassFund           = "FUND"
	ClassPensionPlan    = "PENSION_PLAN"
	ClassStructuredNote = "STRUCTURED_NOTE"
	ClassLiability      = "LIABILITY"
)

// cnpjLength is the digits of a CNPJ.
const cnpjLength = 14

// Valuation methods.
const (
	MethodMarked  = "MARKED"
	MethodAccrual = "ACCRUAL"
	MethodManual  = "MANUAL"
)

// Tax bases: where the tax category of an instrument comes from.
const (
	TaxBasisDocumented = "DOCUMENTED"
	TaxBasisAssumed    = "ASSUMED"
	TaxBasisUnknown    = "UNKNOWN"
)

// classMethods lists the valuation methods each class allows.
// IsClass reports whether name is an instrument class.
func IsClass(name string) bool {
	_, ok := classMethods[name]

	return ok
}

var classMethods = map[string][]string{
	ClassListed:         {MethodMarked},
	ClassBankFixed:      {MethodAccrual, MethodManual},
	ClassCreditSecurity: {MethodAccrual, MethodManual},
	ClassFund:           {MethodMarked},
	ClassPensionPlan:    {MethodMarked, MethodManual},
	ClassStructuredNote: {MethodManual},
	ClassLiability:      {MethodAccrual, MethodManual},
}

// Instrument is a registered holding. It also serves as an unsaved draft, whose ID is
// ignored and assigned on insert. An empty text, a zero AgainstInstrumentID and nil Terms
// mean the field is not set.
type Instrument struct {
	ID              int
	Class           string
	Name            string
	ValuationMethod string
	TaxCategory     string
	TaxBasis        string

	Ticker        string // LISTED
	CNPJ          string // FUND, and PENSION_PLAN when MARKED
	Subclass      string // with a CNPJ
	MaturityClass string // FUND
	Reference     string // MANUAL: the index the value tracks, for display

	AgainstInstrumentID int // LIABILITY: the asset the debt was taken against

	Terms *AccrualTerms // required for ACCRUAL, optional for MANUAL
}

// Normalize trims the texts, upper-cases the keys and reduces the CNPJ to its digits.
func (i Instrument) Normalize() Instrument {
	i.Class = upper(i.Class)
	i.Name = strings.TrimSpace(i.Name)
	i.ValuationMethod = upper(i.ValuationMethod)
	i.TaxCategory = upper(i.TaxCategory)
	i.TaxBasis = upper(i.TaxBasis)
	i.Ticker = upper(i.Ticker)
	i.CNPJ = strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}

		return -1
	}, i.CNPJ)
	i.Subclass = strings.TrimSpace(i.Subclass)
	i.MaturityClass = upper(i.MaturityClass)
	i.Reference = strings.TrimSpace(i.Reference)

	if i.Terms != nil {
		terms := i.Terms.Normalize()
		i.Terms = &terms
	}

	return i
}

// Validate checks a normalized instrument; it does not normalize.
func (i Instrument) Validate() error {
	if err := i.validateKeys(); err != nil {
		return err
	}

	if err := i.validateIdentity(); err != nil {
		return err
	}

	if i.Reference != "" && i.ValuationMethod != MethodManual {
		return fmt.Errorf("%w: a reference is only for %s instruments", ErrInvalidInput, MethodManual)
	}

	if i.AgainstInstrumentID != 0 && i.Class != ClassLiability {
		return fmt.Errorf("%w: the asset a debt is against is only for a %s", ErrInvalidInput, ClassLiability)
	}

	if i.AgainstInstrumentID < 0 {
		return fmt.Errorf("%w: against instrument id must be positive", ErrInvalidInput)
	}

	return i.validateTerms()
}

func (i Instrument) validateKeys() error {
	if i.Name == "" || i.TaxCategory == "" {
		return fmt.Errorf("%w: name and tax category are required", ErrInvalidInput)
	}

	methods, ok := classMethods[i.Class]
	if !ok {
		return fmt.Errorf("%w: unknown class %q", ErrInvalidInput, i.Class)
	}

	if !slices.Contains(methods, i.ValuationMethod) {
		return fmt.Errorf("%w: valuation method %q is not allowed for class %s", ErrInvalidInput, i.ValuationMethod, i.Class)
	}

	switch i.TaxBasis {
	case TaxBasisDocumented, TaxBasisAssumed, TaxBasisUnknown:
		return nil
	}

	return fmt.Errorf("%w: unknown tax basis %q", ErrInvalidInput, i.TaxBasis)
}

// validateIdentity checks the ticker, CNPJ, subclass and maturity class against the class.
func (i Instrument) validateIdentity() error {
	if (i.Class == ClassListed) != (i.Ticker != "") {
		return fmt.Errorf("%w: a ticker is required for %s and for no other class", ErrInvalidInput, ClassListed)
	}

	wantsCNPJ := i.Class == ClassFund || (i.Class == ClassPensionPlan && i.ValuationMethod == MethodMarked)
	if wantsCNPJ != (i.CNPJ != "") {
		return fmt.Errorf("%w: a CNPJ is required for %s and a marked %s, and for nothing else",
			ErrInvalidInput, ClassFund, ClassPensionPlan)
	}

	if i.CNPJ != "" && len(i.CNPJ) != cnpjLength {
		return fmt.Errorf("%w: a CNPJ has %d digits, got %d", ErrInvalidInput, cnpjLength, len(i.CNPJ))
	}

	if i.Subclass != "" && i.CNPJ == "" {
		return fmt.Errorf("%w: a subclass needs a CNPJ", ErrInvalidInput)
	}

	if i.MaturityClass != "" && i.Class != ClassFund {
		return fmt.Errorf("%w: a maturity class is only for a %s", ErrInvalidInput, ClassFund)
	}

	return nil
}

// validateTerms checks that terms are present, absent or optional as the method says.
func (i Instrument) validateTerms() error {
	switch {
	case i.ValuationMethod == MethodAccrual && i.Terms == nil:
		return fmt.Errorf("%w: terms are required for an %s instrument", ErrInvalidInput, MethodAccrual)
	case i.ValuationMethod == MethodMarked && i.Terms != nil:
		return fmt.Errorf("%w: terms are not allowed for a %s instrument", ErrInvalidInput, MethodMarked)
	case i.Terms == nil:
		return nil
	}

	return i.Terms.Validate()
}

func upper(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }
