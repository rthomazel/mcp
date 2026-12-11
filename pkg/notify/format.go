package notify

import "time"

// ShortDateLayout is the layout of ShortDate: two-digit year, month and day.
const ShortDateLayout = "06-01-02"

// ShortDate writes a date as `26-12-07`, the compact form notification texts use.
func ShortDate(date time.Time) string {
	return date.Format(ShortDateLayout)
}

// LastAnnounced is the sentence naming the date of the last announced high, led by a space, or nothing when none was.
func LastAnnounced(date *time.Time) string {
	if date == nil {
		return ""
	}

	return " Last announced " + ShortDate(*date) + "."
}
