package notify

import (
	"testing"

	"github.com/rthomazel/mcp/pkg/decimal"
)

func TestMovementText(t *testing.T) {
	movement := Movement{
		Percent: "3.4", Window: "1d", ValueLabel: "Securities", From: "$59529.86", To: "$57478.36",
		Market: "-$2051.50", Trades: "+$0.00", Losers: []string{"PANW -$335.00", "AMD -$334.40"}, Note: "A note.",
	}

	want := "Portfolio fell 3.4% over 1d.\n" +
		"Securities value went from $59529.86 to $57478.36: market -$2051.50, trades +$0.00.\n" +
		"Largest losses: PANW -$335.00, AMD -$334.40.\nA note."
	if got := movement.Text(); got != want {
		t.Fatalf("Text = %q, want %q", got, want)
	}

	movement.Rose, movement.Losers, movement.Gainers, movement.Note = true, nil, []string{"GLD +$1.00"}, ""

	want = "Portfolio rose 3.4% over 1d.\n" +
		"Securities value went from $59529.86 to $57478.36: market -$2051.50, trades +$0.00.\nLargest gains: GLD +$1.00."
	if got := movement.Text(); got != want {
		t.Fatalf("Text = %q, want %q", got, want)
	}
}

func TestUnsignedRounding(t *testing.T) {
	for _, test := range []struct{ in, percent, stdDevs string }{
		{"-3.449", "3.4", "3.45"},
		{"5.7742470608942830663350535264855054094369", "5.8", "5.77"},
		{"0.05", "0.1", "0.05"},
		{"-0.04", "0.0", "0.04"},
	} {
		percent, err := UnsignedPercent(decimal.Decimal(test.in))
		if err != nil || percent != test.percent {
			t.Fatalf("UnsignedPercent(%q) = %q, %v, want %q", test.in, percent, err, test.percent)
		}

		stdDevs, err := StdDevs(decimal.Decimal(test.in))
		if err != nil || stdDevs != test.stdDevs {
			t.Fatalf("StdDevs(%q) = %q, %v, want %q", test.in, stdDevs, err, test.stdDevs)
		}
	}

	if _, err := StdDevs("x"); err == nil {
		t.Fatal("StdDevs(x) has no error")
	}
}
