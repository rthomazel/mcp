package notify

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDrawdownText(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	drawdown := Drawdown{
		Lead: "Assets worth", Value: "R$ 910,00", Date: day, Percent: "-9.0%", High: "R$ 1.000,00",
		HighDate: day.AddDate(0, -6, 0), Level: "-6", Since: day.AddDate(0, 0, -6),
	}

	assert.Equal(t, "Assets worth R$ 910,00 26-12-01, -9.0% drawdown from R$ 1.000,00 26-06-01. Below -6% since 26-11-25.", drawdown.Text())

	drawdown.Note = "Includes deposits."
	assert.Equal(t, "Assets worth R$ 910,00 26-12-01, -9.0% drawdown from R$ 1.000,00 26-06-01. Below -6% since 26-11-25.\nIncludes deposits.", drawdown.Text())
}

func TestNewHighText(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	last := day.AddDate(0, 0, -21)
	high := NewHigh{
		Lead: "QQQ closed at all-time high", Value: "$110.00", Date: day, Percent: "+10.0%",
		Previous: "$100.00", PreviousDate: day.AddDate(0, -6, 0),
	}

	assert.Equal(t, "QQQ closed at all-time high $110.00 26-12-01, +10.0% over $100.00 26-06-01.", high.Text())

	high.Gain, high.Last, high.Note = "+$10.00", &last, "Includes deposits."
	assert.Equal(t, "QQQ closed at all-time high $110.00 26-12-01, +$10.00 (+10.0%) over $100.00 26-06-01. Last announced 26-11-10.\nIncludes deposits.", high.Text())
}
