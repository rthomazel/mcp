package notification

import (
	"fmt"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const cents = 2

// Reais writes an amount of reais the Brazilian way, `R$ 12.345,67`, rounded to cents. A text that is not a number is
// returned as it is, so a message is never lost to a malformed figure.
func Reais(reais decimal.Decimal) string {
	amount, err := domain.NewAmount(reais)
	if err != nil {
		return string(reais)
	}

	return "R$ " + group(string(amount.Fixed(cents)), ".", ",")
}

// Money writes an amount of reais and, when the event has a rate, the same amount in the display currency with the
// rate and its date: `R$ 12.345,67 (US$ 2,215.42 at 5.5726 on 2026-11-27)`.
func Money(reais decimal.Decimal, rate *domain.FXRate) string {
	text := Reais(reais)
	if rate == nil {
		return text
	}

	converted, err := domain.ToCurrency(reais, rate.Rate)
	if err != nil {
		return text
	}

	symbol := rate.Currency + " "

	switch rate.Currency {
	case domain.CurrencyUSD:
		symbol = "US$ "
	case domain.CurrencyEUR:
		symbol = "€ "
	}

	return fmt.Sprintf("%s (%s%s at %s on %s)", text, symbol, group(string(converted.Fixed(cents)), ",", "."),
		rate.Rate, rate.Date.Format(time.DateOnly))
}

// Percent writes a percent to one decimal with its sign: `-3.4%`, `+1.0%`.
func Percent(percent decimal.Decimal) string {
	amount, err := domain.NewAmount(percent)
	if err != nil {
		return string(percent) + "%"
	}

	text := string(amount.Fixed(1))
	if !strings.HasPrefix(text, "-") {
		text = "+" + text
	}

	return text + "%"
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
