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

// Percent writes a percent to one decimal with its sign: `-3.4%`, `+1.0%`.
func Percent(percent decimal.Decimal) string {
	return Points(percent) + "%"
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
