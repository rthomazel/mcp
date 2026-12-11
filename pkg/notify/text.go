package notify

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/rthomazel/mcp/pkg/decimal"
)

// Movement is the content of a portfolio movement message. Amounts and contributors arrive already
// written in the server's currency.
type Movement struct {
	Rose       bool
	Percent    string   // rounded and unsigned, as UnsignedPercent writes it
	Window     string   // for example 1d
	ValueLabel string   // what the value is of, for example Securities
	From, To   string   // value at the start and at the end
	Market     string   // change caused by prices
	Trades     string   // change caused by trades
	Gainers    []string // each written as `SYMBOL +$1.00`
	Losers     []string
	Note       string // closing line, omitted when empty
}

// Text writes the movement on a line each: the headline, the values, the largest gains and losses, the note.
func (m Movement) Text() string {
	verb := "fell"
	if m.Rose {
		verb = "rose"
	}

	lines := []string{
		fmt.Sprintf("Portfolio %s %s%% over %s.", verb, m.Percent, m.Window),
		fmt.Sprintf("%s value went from %s to %s: market %s, trades %s.", m.ValueLabel, m.From, m.To, m.Market, m.Trades),
	}

	if len(m.Gainers) > 0 {
		lines = append(lines, "Largest gains: "+strings.Join(m.Gainers, ", ")+".")
	}

	if len(m.Losers) > 0 {
		lines = append(lines, "Largest losses: "+strings.Join(m.Losers, ", ")+".")
	}

	if m.Note != "" {
		lines = append(lines, m.Note)
	}

	return strings.Join(lines, "\n")
}

// UnsignedPercent rounds a percent to one decimal place, halves away from zero, and drops its sign.
func UnsignedPercent(percent decimal.Decimal) (string, error) {
	return unsigned(percent, 1)
}

// StdDevs rounds a number of standard deviations to two decimal places, halves away from zero, and drops its sign.
func StdDevs(variation decimal.Decimal) (string, error) {
	return unsigned(variation, 2)
}

func unsigned(value decimal.Decimal, places int) (string, error) {
	rat, ok := new(big.Rat).SetString(string(value))
	if !ok {
		return "", fmt.Errorf("%q is not a decimal number", value)
	}

	return new(big.Rat).Abs(rat).FloatString(places), nil
}
