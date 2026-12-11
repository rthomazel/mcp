package monitors

import (
	"math/big"
	"strings"

	"github.com/rthomazel/mcp/pkg/decimal"
)

// MinVolatilityMovePercent is the smallest move, in percent and in either direction, a price volatility monitor
// announces however many standard deviations it is: a move of a tenth of a percent in a quiet instrument is noise.
const MinVolatilityMovePercent decimal.Decimal = "0.2"

// MoveReachesMinimum reports whether a move percent is at least MinVolatilityMovePercent away from zero.
func MoveReachesMinimum(movePercent decimal.Decimal) bool {
	move, ok := new(big.Rat).SetString(strings.TrimSpace(string(movePercent)))
	if !ok {
		return false
	}

	return new(big.Rat).Abs(move).Cmp(mustRat(MinVolatilityMovePercent)) >= 0
}

func mustRat(value decimal.Decimal) *big.Rat {
	rat, _ := new(big.Rat).SetString(string(value))

	return rat
}
