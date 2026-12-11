package monitors

import (
	"testing"

	"github.com/rthomazel/mcp/pkg/decimal"
)

func TestMoveReachesMinimum(t *testing.T) {
	for move, want := range map[string]bool{
		"0.1": false, "-0.19": false, "0": false, "0.2": true, "-0.2": true, "2.43": true, "-4.3": true, "x": false,
	} {
		if got := MoveReachesMinimum(decimal.Decimal(move)); got != want {
			t.Errorf("MoveReachesMinimum(%q) = %v, want %v", move, got, want)
		}
	}
}
