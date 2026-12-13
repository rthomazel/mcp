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

func TestRecoveryText(t *testing.T) {
	r := Recovery{
		Lead: "SOXX closed at", Value: "$190.00", Date: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
		Percent: "-4.9%", High: "$200.00", HighDate: time.Date(2026, 6, 22, 0, 0, 0, 0, time.UTC),
		Level: "-6", Since: time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
		LowPercent: "-11.2%", LowDate: time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC),
	}

	assert.Equal(t, "SOXX closed at $190.00 26-12-07, -4.9% from $200.00 26-06-22. Above -6% since 26-12-05, after a low of -11.2% on 26-11-20.", r.Text())

	r.Note = "a note"
	assert.Contains(t, r.Text(), ".\na note")
}
