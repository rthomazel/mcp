package notification

import (
	"strings"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const cents = 2

// BRL writes an amount of BRL the Brazilian way, `R$ 12.345,67`, rounded to cents. A text that is not a number is
// returned as it is, so a message is never lost to a malformed figure.
func BRL(brl decimal.Decimal) string {
	amount, err := domain.NewAmount(brl)
	if err != nil {
		return string(brl)
	}

	return "R$ " + group(string(amount.Fixed(cents)), ".", ",")
}

// SignedBRL writes an amount of BRL as BRL does, with its sign before the currency: `+R$ 1.000,00`, `-R$ 50,00`.
func SignedBRL(brl decimal.Decimal) string {
	if strings.HasPrefix(string(brl), "-") {
		return "-" + BRL(decimal.Decimal(strings.TrimPrefix(string(brl), "-")))
	}

	return "+" + BRL(brl)
}

// Percent writes a percent to one decimal with its sign: `-3.4%`, `+1.0%`.
func Percent(percent decimal.Decimal) string {
	return Points(percent) + "%"
}

// Plain writes a number to the given decimal places, without a sign added.
func Plain(number decimal.Decimal, places int32) string {
	amount, err := domain.NewAmount(number)
	if err != nil {
		return string(number)
	}

	return string(amount.Fixed(places))
}

// percentsAgainst rounds an allocation and the bound it is compared with to one decimal, and to two when that would
// show them equal, so a group outside its band never reads as exactly at the bound.
func percentsAgainst(allocation, bound decimal.Decimal) (allocationText, boundText string) {
	allocationText, boundText = Plain(allocation, 1), Plain(bound, 1)
	if allocationText == boundText {
		allocationText, boundText = Plain(allocation, 2), Plain(bound, 2)
	}

	return allocationText, boundText
}

// Points writes a number of percentage points to one decimal with its sign: `-3.3`, `+1.0`.
func Points(points decimal.Decimal) string {
	amount, err := domain.NewAmount(points)
	if err != nil {
		return string(points)
	}

	text := string(amount.Fixed(1))
	if !strings.HasPrefix(text, "-") {
		text = "+" + text
	}

	return text
}

// group writes a fixed-point decimal with the thousands separated and the given decimal separator.
func group(fixed, thousands, point string) string {
	sign := ""
	if strings.HasPrefix(fixed, "-") {
		sign, fixed = "-", fixed[1:]
	}

	whole, fraction, _ := strings.Cut(fixed, ".")

	var out strings.Builder

	for i, digit := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			out.WriteString(thousands)
		}

		out.WriteRune(digit)
	}

	if fraction != "" {
		out.WriteString(point + fraction)
	}

	return sign + out.String()
}
