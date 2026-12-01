package domain

import "github.com/rthomazel/mcp/pkg/decimal"

// Decimal, Date and ParseDecimal live in pkg/decimal, shared with the other servers.
type (
	Decimal = decimal.Decimal
	Date    = decimal.Date
)

// ParseDecimal validates s as a plain decimal number.
func ParseDecimal(s string) (Decimal, error) { return decimal.Parse(s) }
