package notify

import (
	"fmt"
	"strings"
	"time"
)

// Drawdown is the content of a message announcing a level of drawdown. Amounts and percents arrive already
// written in the server's currency, signed as they should read.
type Drawdown struct {
	Lead     string    // what is measured and how, for example `QQQ closed at` or `Assets worth`
	Value    string    // the latest value
	Date     time.Time // of the latest value
	Percent  string    // the drawdown from the high, for example `-7.2%`
	High     string    // the all-time high
	HighDate time.Time
	Level    string    // the negative percent announced, for example `-6`
	Since    time.Time // first date of the stay at or below the level
	Note     string    // closing line, omitted when empty
}

// Text writes the drawdown on a line, then the note on its own.
func (d Drawdown) Text() string {
	text := fmt.Sprintf("%s %s %s, %s drawdown from %s %s. Below %s%% since %s.",
		d.Lead, d.Value, ShortDate(d.Date), d.Percent, d.High, ShortDate(d.HighDate), d.Level, ShortDate(d.Since))

	return withNote(text, d.Note)
}

// NewHigh is the content of a message announcing a new all-time high, written as Drawdown is.
type NewHigh struct {
	Lead         string    // what is measured and how, for example `QQQ closed at all-time high` or `Assets at all-time high`
	Value        string    // the new high
	Date         time.Time // of the new high
	Gain         string    // the increase in the currency, signed, omitted when empty
	Percent      string    // the increase over the previous high, for example `+10.0%`
	Previous     string    // the previous high
	PreviousDate time.Time
	Last         *time.Time // date of the last announced high, nil when none
	Note         string     // closing line, omitted when empty
}

// Text writes the high on a line, with the date of the last announced one, then the note on its own.
func (h NewHigh) Text() string {
	increase := h.Percent
	if h.Gain != "" {
		increase = h.Gain + " (" + h.Percent + ")"
	}

	text := fmt.Sprintf("%s %s %s, %s over %s %s.%s",
		h.Lead, h.Value, ShortDate(h.Date), increase, h.Previous, ShortDate(h.PreviousDate), LastAnnounced(h.Last))

	return withNote(text, h.Note)
}

// Recovery is the content of a message announcing a level the value rose back above, written as Drawdown is.
type Recovery struct {
	Lead       string    // what is measured and how, for example `QQQ closed at` or `Assets worth`
	Value      string    // the latest value
	Date       time.Time // of the latest value
	Percent    string    // the distance from the high, for example `-4.0%`
	High       string    // the all-time high
	HighDate   time.Time
	Level      string    // the negative percent recovered, for example `-6`
	Since      time.Time // the date the value rose above the level
	LowPercent string    // the low since the high as a percent of it, for example `-11.2%`
	LowDate    time.Time
	Note       string // closing line, omitted when empty
}

// Text writes the recovery on a line, then the note on its own.
func (r Recovery) Text() string {
	text := fmt.Sprintf("%s %s %s, %s from %s %s. Above %s%% since %s, after a low of %s on %s.",
		r.Lead, r.Value, ShortDate(r.Date), r.Percent, r.High, ShortDate(r.HighDate), r.Level, ShortDate(r.Since),
		r.LowPercent, ShortDate(r.LowDate))

	return withNote(text, r.Note)
}

func withNote(text, note string) string {
	if note == "" {
		return text
	}

	return strings.Join([]string{text, note}, "\n")
}
