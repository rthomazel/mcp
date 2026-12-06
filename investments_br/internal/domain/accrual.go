package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"

	shopspring "github.com/shopspring/decimal"

	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	businessDaysPerYear = 252
	// growthPlaces is the decimal places kept at every step of a growth.
	growthPlaces = 24
	// resultPlaces is the decimal places of a value handed back.
	resultPlaces = 10
)

var (
	one          = shopspring.NewFromInt(1)
	percentScale = shopspring.NewFromInt(100)
)

// Curve is what a holding's growth is read from: the business days and the rates of its index over
// a window. The store loads it; Growth reads it and never touches the store.
type Curve struct {
	Index   string
	Percent decimal.Decimal
	// Days are the business days of the window, ascending.
	Days []time.Time
	// Rates are the figures of the index in percent by date: the daily rate for CDI and SELIC, the
	// monthly change for IPCA, dated the first of its month.
	Rates map[time.Time]decimal.Decimal
	// StaleDays is how many days old the latest daily rate may be, counted to the end of the window, for the business
	// days after it to be left out of the missing ones: they are not yet published. Zero counts every missing day.
	StaleDays int
}

// Growth is how much a currency unit grows between two dates, and how many of the figures it
// needed were missing; a missing figure counts as no growth. The work runs over the business days
// in [from, to): the money works from the first day and the last day is not yet counted.
//
//	CDI and SELIC: the daily rate times the percent of the index, compounded day by day.
//	IPCA: the whole monthly figures that fall in the window, lagged two months so that every figure
//	  is published: the months from the one before the start month to two months before the end month.
//	All of them, and FIXED alone: the annual spread, as 252 business days a year.
func (c Curve) Growth(spread decimal.Decimal, from, to time.Time) (decimal.Decimal, int, error) {
	if !to.After(from) {
		return "1", 0, nil
	}

	percent, err := parse("index percent", c.Percent)
	if err != nil {
		return "", 0, err
	}

	rate, err := parse("spread", spread)
	if err != nil {
		return "", 0, err
	}

	first := sort.Search(len(c.Days), func(i int) bool { return !c.Days[i].Before(from) })
	last := sort.Search(len(c.Days), func(i int) bool { return !c.Days[i].Before(to) })
	days := c.Days[first:last]

	growth, gaps := one, 0

	switch c.Index {
	case IndexCDI, IndexSelic:
		growth, gaps, err = c.compoundDaily(days, percent, to)
	case IndexIPCA:
		growth, gaps, err = c.compoundMonthly(from, to)
	}

	if err != nil {
		return "", 0, err
	}

	if len(days) > 0 && !rate.IsZero() {
		factor, err := one.Add(rate.Div(percentScale)).PowWithPrecision(
			shopspring.NewFromInt(int64(len(days))).Div(shopspring.NewFromInt(businessDaysPerYear)), growthPlaces)
		if err != nil {
			return "", 0, fmt.Errorf("spread factor: %w", err)
		}

		growth = growth.Mul(factor)
	}

	return decimal.Decimal(growth.Round(growthPlaces).String()), gaps, nil
}

func (c Curve) compoundDaily(days []time.Time, percent shopspring.Decimal, to time.Time) (shopspring.Decimal, int, error) {
	growth, gaps, tail := one, 0, 0

	for _, day := range days {
		text, ok := c.Rates[day]
		if !ok {
			gaps++
			tail++

			continue
		}

		tail = 0

		rate, err := parse("index rate", text)
		if err != nil {
			return one, 0, err
		}

		growth = growth.Mul(one.Add(rate.Div(percentScale).Mul(percent).Div(percentScale))).Round(growthPlaces)
	}

	return growth, c.withoutUnpublished(days, gaps, tail, to), nil
}

// withoutUnpublished takes off the missing days at the end of the window when the latest rate is recent enough for them
// to be only not yet published. A window with no rate at all, or a hole before the latest rate, keeps its count.
func (c Curve) withoutUnpublished(days []time.Time, gaps, tail int, to time.Time) int {
	if tail == 0 || tail == len(days) || c.StaleDays <= 0 {
		return gaps
	}

	latest := days[len(days)-tail-1]
	if int(to.Sub(latest).Hours()/24) > c.StaleDays {
		return gaps
	}

	return gaps - tail
}

func (c Curve) compoundMonthly(from, to time.Time) (shopspring.Decimal, int, error) {
	growth, gaps := one, 0

	end := firstOfMonth(to).AddDate(0, -2, 0)
	for month := firstOfMonth(from).AddDate(0, -1, 0); !month.After(end); month = month.AddDate(0, 1, 0) {
		text, ok := c.Rates[month]
		if !ok {
			gaps++

			continue
		}

		rate, err := parse("index rate", text)
		if err != nil {
			return one, 0, err
		}

		growth = growth.Mul(one.Add(rate.Div(percentScale))).Round(growthPlaces)
	}

	return growth, gaps, nil
}

func firstOfMonth(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func parse(name string, text decimal.Decimal) (shopspring.Decimal, error) {
	if strings.TrimSpace(string(text)) == "" {
		return shopspring.Zero, nil
	}

	value, err := shopspring.NewFromString(strings.TrimSpace(string(text)))
	if err != nil {
		return shopspring.Zero, fmt.Errorf("%w: %s %q is not a number", ErrInvalidInput, name, text)
	}

	return value, nil
}

// Amount is a sum of money in the valuation, the one place Go does arithmetic on decimals.
type Amount struct{ value shopspring.Decimal }

// NewAmount reads a decimal text; empty reads as zero.
func NewAmount(text decimal.Decimal) (Amount, error) {
	value, err := parse("amount", text)

	return Amount{value}, err
}

// Times multiplies the amount by a factor given as text.
func (a Amount) Times(factor decimal.Decimal) (Amount, error) {
	value, err := parse("factor", factor)

	return Amount{a.value.Mul(value)}, err
}

// Plus and Minus add and subtract.
func (a Amount) Plus(b Amount) Amount  { return Amount{a.value.Add(b.value)} }
func (a Amount) Minus(b Amount) Amount { return Amount{a.value.Sub(b.value)} }

// Negated flips the sign.
func (a Amount) Negated() Amount { return Amount{a.value.Neg()} }

// Text is the amount to ten places, trailing zeros dropped.
func (a Amount) Text() decimal.Decimal {
	return decimal.Decimal(a.value.Round(resultPlaces).String())
}

// Fixed is the amount rounded to the given places, always written with them: for display.
func (a Amount) Fixed(places int32) decimal.Decimal {
	return decimal.Decimal(a.value.StringFixed(places))
}

// Percent is the amount times a rate in percent, over a hundred.
func (a Amount) Percent(rate decimal.Decimal) (Amount, error) {
	value, err := parse("rate", rate)

	return Amount{a.value.Mul(value).Div(percentScale)}, err
}

// Ratio is the amount times numerator over denominator, which must not be zero.
func (a Amount) Ratio(numerator, denominator Amount) Amount {
	return Amount{a.value.Mul(numerator.value).DivRound(denominator.value, growthPlaces)}
}

// Sign is -1, 0 or 1.
func (a Amount) Sign() int { return a.value.Sign() }

// Floor is the amount, or zero when it is negative.
func (a Amount) Floor() Amount {
	if a.value.Sign() < 0 {
		return Amount{}
	}

	return a
}
