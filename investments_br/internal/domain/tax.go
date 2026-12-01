package domain

import (
	"bytes"
	_ "embed" // the default rules ship in the binary
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/rthomazel/mcp/pkg/decimal"
)

// Kinds of tax rule.
const (
	TaxKindExempt   = "exempt"
	TaxKindBands    = "bands"
	TaxKindWithheld = "withheld"
)

// iofPercent is the transaction tax on the gain by days held, 1 to 29; from the thirtieth day it is zero.
var iofPercent = [...]string{
	"96", "93", "90", "86", "83", "80", "76", "73", "70", "66", "63", "60", "56", "53", "50",
	"46", "43", "40", "36", "33", "30", "26", "23", "20", "16", "13", "10", "6", "3",
}

//go:embed taxrules.json
var defaultTaxRules []byte

// TaxBand is a rate in percent up to a number of days held; the last band has no limit.
type TaxBand struct {
	MaxDays *int            `json:"max_days"`
	Rate    decimal.Decimal `json:"rate"`
}

// TaxRule is what a tax category names.
type TaxRule struct {
	Kind string `json:"kind"`
	// IOF charges the transaction tax on the gain of the first thirty days.
	IOF bool `json:"iof"`
	// Credit counts the value withheld by come-cotas as income tax already paid.
	Credit bool      `json:"credit"`
	Bands  []TaxBand `json:"bands"`
	Note   string    `json:"note"`
}

// TaxRules are the rules by tax category, upper case.
type TaxRules map[string]TaxRule

// LotFacts are the figures a lot's tax is worked out from.
type LotFacts struct {
	LotID    int64
	OpenedOn decimal.Date
	// Cost is the cost that remains of the lot.
	Cost decimal.Decimal
	// Value is what the lot would fetch today plus the value come-cotas withheld from it.
	Value decimal.Decimal
	// Paid is the value come-cotas withheld, counted as income tax already paid.
	Paid decimal.Decimal
}

// LotTax is the estimated tax of one lot on a date.
type LotTax struct {
	LotID        int64
	OpenedOn     decimal.Date
	DaysHeld     int
	Gain         decimal.Decimal // negative for a loss
	IOF          decimal.Decimal
	IncomeTax    decimal.Decimal
	Credit       decimal.Decimal
	EstimatedTax decimal.Decimal
}

// DefaultTaxRules returns the rules that ship with the server.
func DefaultTaxRules() TaxRules {
	rules, err := ParseTaxRules(bytes.NewReader(defaultTaxRules))
	if err != nil {
		panic(fmt.Sprintf("default tax rules: %v", err))
	}

	return rules
}

// ParseTaxRules reads rules from JSON and checks them: a known kind, bands for a bands rule in ascending order of
// days with only the last unlimited, and rates from 0 to 100.
func ParseTaxRules(reader io.Reader) (TaxRules, error) {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()

	var raw map[string]TaxRule
	if err := decoder.Decode(&raw); err != nil {
		return nil, fmt.Errorf("%w: reading tax rules: %v", ErrInvalidInput, err)
	}

	rules := make(TaxRules, len(raw))

	for category, rule := range raw {
		key := strings.ToUpper(strings.TrimSpace(category))
		if err := rule.validate(); err != nil {
			return nil, fmt.Errorf("tax rule %s: %w", key, err)
		}

		rules[key] = rule
	}

	return rules, nil
}

func (r TaxRule) validate() error {
	switch r.Kind {
	case TaxKindExempt, TaxKindWithheld:
		return nil
	case TaxKindBands:
	default:
		return fmt.Errorf("%w: unknown kind %q", ErrInvalidInput, r.Kind)
	}

	if len(r.Bands) == 0 {
		return fmt.Errorf("%w: a bands rule needs bands", ErrInvalidInput)
	}

	previous := 0

	for index, band := range r.Bands {
		last := index == len(r.Bands)-1

		if last != (band.MaxDays == nil) {
			return fmt.Errorf("%w: only the last band has no limit in days", ErrInvalidInput)
		}

		if band.MaxDays != nil {
			if *band.MaxDays <= previous {
				return fmt.Errorf("%w: bands must ascend in days", ErrInvalidInput)
			}

			previous = *band.MaxDays
		}

		rate, err := decimal.Parse(string(band.Rate))
		if err != nil || rate.Sign() < 0 || rate.Compare("100") > 0 {
			return fmt.Errorf("%w: band rate %q is not from 0 to 100", ErrInvalidInput, band.Rate)
		}
	}

	return nil
}

// Rule returns the rule of a tax category, ignoring case.
func (r TaxRules) Rule(category string) (TaxRule, bool) {
	rule, ok := r[strings.ToUpper(strings.TrimSpace(category))]

	return rule, ok
}

// rate is the band rate for the days held.
func (r TaxRule) rate(days int) decimal.Decimal {
	for _, band := range r.Bands {
		if band.MaxDays == nil || days <= *band.MaxDays {
			return band.Rate
		}
	}

	return "0"
}

// Tax works out the estimated tax of a lot redeemed on the date, under a bands rule: the transaction
// tax on the gain of the first thirty days, then the band rate on the rest, less the come-cotas credit
// for a rule that has it. A lot with no gain owes nothing.
func (r TaxRule) Tax(facts LotFacts, date decimal.Date) (LotTax, error) {
	result := LotTax{
		LotID: facts.LotID, OpenedOn: facts.OpenedOn, DaysHeld: int(date.Sub(facts.OpenedOn).Hours() / 24),
		IOF: "0", IncomeTax: "0", Credit: "0", EstimatedTax: "0",
	}

	value, err := NewAmount(facts.Value)
	if err != nil {
		return result, err
	}

	cost, err := NewAmount(facts.Cost)
	if err != nil {
		return result, err
	}

	gain := value.Minus(cost)
	result.Gain = gain.Text()

	if gain.Sign() <= 0 {
		return result, nil
	}

	iof := Amount{}

	if r.IOF {
		if pct := iofRate(result.DaysHeld); pct != "" {
			if iof, err = gain.Percent(pct); err != nil {
				return result, err
			}
		}
	}

	income, err := gain.Minus(iof).Percent(r.rate(result.DaysHeld))
	if err != nil {
		return result, err
	}

	if r.Credit {
		paid, err := NewAmount(facts.Paid)
		if err != nil {
			return result, err
		}

		result.Credit = paid.Text()
		income = income.Minus(paid).Floor()
	}

	result.IOF, result.IncomeTax, result.EstimatedTax = iof.Text(), income.Text(), income.Plus(iof).Text()

	return result, nil
}

// iofRate is the transaction tax percent for the days held, empty from the thirtieth day. The day
// of the purchase counts as the first.
func iofRate(days int) decimal.Decimal {
	if days < 1 {
		days = 1
	}

	if days > len(iofPercent) {
		return ""
	}

	return decimal.Decimal(iofPercent[days-1])
}
