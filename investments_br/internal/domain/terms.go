package domain

import (
	"fmt"
	"slices"
	"strings"

	"github.com/rthomazel/mcp/pkg/decimal"
)

// Indexes an accrual instrument pays against.
const (
	IndexCDI   = "CDI"
	IndexSelic = "SELIC"
	IndexIPCA  = "IPCA"
	IndexFixed = "FIXED"
)

// Coupon frequencies.
const (
	CouponNone       = "NONE"
	CouponMonthly    = "MONTHLY"
	CouponSemiannual = "SEMIANNUAL"
	CouponAnnual     = "ANNUAL"
)

// Amortizations: how the principal is repaid.
const (
	AmortizationBullet     = "BULLET"
	AmortizationAmortizing = "AMORTIZING"
)

const hundred decimal.Decimal = "100"

// AccrualTerms are the contract terms of an accrual instrument. Empty text, zero dates and
// empty decimals mean not set, except where a field is required. The percent defaults to
// 100, the spread to 0, the coupon frequency to NONE and the amortization to BULLET.
type AccrualTerms struct {
	IndexName       string
	IndexPercent    decimal.Decimal // of the index; 100 is the index itself
	SpreadRate      decimal.Decimal // annual percent over the index, or the fixed rate
	IssueDate       decimal.Date
	MaturityDate    decimal.Date // zero for daily liquidity
	FaceValue       decimal.Decimal
	CouponFrequency string
	CouponDay       int // 1 to 31, 0 when there is no coupon
	Amortization    string
}

// Normalize upper-cases the keys and fills the defaults.
func (t AccrualTerms) Normalize() AccrualTerms {
	t.IndexName = upper(t.IndexName)
	t.CouponFrequency = upper(t.CouponFrequency)
	t.Amortization = upper(t.Amortization)
	t.IndexPercent = decimal.Decimal(strings.TrimSpace(string(t.IndexPercent)))
	t.SpreadRate = decimal.Decimal(strings.TrimSpace(string(t.SpreadRate)))
	t.FaceValue = decimal.Decimal(strings.TrimSpace(string(t.FaceValue)))

	if t.IndexPercent == "" {
		t.IndexPercent = hundred
	}

	if t.SpreadRate == "" {
		t.SpreadRate = "0"
	}

	if t.CouponFrequency == "" {
		t.CouponFrequency = CouponNone
	}

	if t.Amortization == "" {
		t.Amortization = AmortizationBullet
	}

	return t
}

// Validate checks normalized terms; it does not normalize.
func (t AccrualTerms) Validate() error {
	if !slices.Contains([]string{IndexCDI, IndexSelic, IndexIPCA, IndexFixed}, t.IndexName) {
		return fmt.Errorf("%w: unknown index %q", ErrInvalidInput, t.IndexName)
	}

	if err := t.validateRates(); err != nil {
		return err
	}

	if err := t.validateDates(); err != nil {
		return err
	}

	return t.validateSchedule()
}

func (t AccrualTerms) validateRates() error {
	percent, err := decimal.Parse(string(t.IndexPercent))
	if err != nil {
		return fmt.Errorf("index percent: %w", err)
	}

	spread, err := decimal.Parse(string(t.SpreadRate))
	if err != nil {
		return fmt.Errorf("spread rate: %w", err)
	}

	if percent.Sign() <= 0 {
		return fmt.Errorf("%w: index percent must be over zero", ErrInvalidInput)
	}

	if t.IndexName != IndexCDI && t.IndexName != IndexSelic && percent.Compare(hundred) != 0 {
		return fmt.Errorf("%w: index percent is 100 unless the index is %s or %s", ErrInvalidInput, IndexCDI, IndexSelic)
	}

	if spread.Sign() < 0 || (t.IndexName == IndexFixed && spread.Sign() == 0) {
		return fmt.Errorf("%w: spread rate must be zero or more, and over zero for a fixed rate", ErrInvalidInput)
	}

	return nil
}

func (t AccrualTerms) validateDates() error {
	if t.IssueDate.IsZero() {
		return fmt.Errorf("%w: issue date is required", ErrInvalidInput)
	}

	if !t.MaturityDate.IsZero() && !t.MaturityDate.After(t.IssueDate) {
		return fmt.Errorf("%w: maturity date must be after the issue date", ErrInvalidInput)
	}

	if t.FaceValue == "" {
		return nil
	}

	face, err := decimal.Parse(string(t.FaceValue))
	if err != nil {
		return fmt.Errorf("face value: %w", err)
	}

	if face.Sign() <= 0 {
		return fmt.Errorf("%w: face value must be over zero", ErrInvalidInput)
	}

	return nil
}

func (t AccrualTerms) validateSchedule() error {
	if !slices.Contains([]string{CouponNone, CouponMonthly, CouponSemiannual, CouponAnnual}, t.CouponFrequency) {
		return fmt.Errorf("%w: unknown coupon frequency %q", ErrInvalidInput, t.CouponFrequency)
	}

	if t.CouponFrequency == CouponNone {
		if t.CouponDay != 0 {
			return fmt.Errorf("%w: a coupon day needs a coupon frequency", ErrInvalidInput)
		}
	} else if t.CouponDay < 1 || t.CouponDay > 31 || t.MaturityDate.IsZero() {
		return fmt.Errorf("%w: a coupon needs a day from 1 to 31 and a maturity date", ErrInvalidInput)
	}

	if t.Amortization != AmortizationBullet && t.Amortization != AmortizationAmortizing {
		return fmt.Errorf("%w: unknown amortization %q", ErrInvalidInput, t.Amortization)
	}

	return nil
}
