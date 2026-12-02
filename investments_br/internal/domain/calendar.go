package domain

import (
	"slices"
	"time"

	"github.com/rthomazel/mcp/pkg/decimal"
)

// nationalAwarenessFrom is the first year Black Consciousness Day, 20 November, is a national holiday.
const nationalAwarenessFrom = 2024

// Holidays returns the national holidays of the year that are not business days of the fixed
// income market, ascending: the fixed ones, and Carnival, Good Friday and Corpus Christi, which
// follow Easter. Weekend holidays are included.
func Holidays(year int) []decimal.Date {
	easter := easterSunday(year)

	holidays := []decimal.Date{
		civil(year, time.January, 1),
		easter.AddDate(0, 0, -48), // Carnival Monday
		easter.AddDate(0, 0, -47), // Carnival Tuesday
		easter.AddDate(0, 0, -2),  // Good Friday
		civil(year, time.April, 21),
		civil(year, time.May, 1),
		easter.AddDate(0, 0, 60), // Corpus Christi
		civil(year, time.September, 7),
		civil(year, time.October, 12),
		civil(year, time.November, 2),
		civil(year, time.November, 15),
		civil(year, time.December, 25),
	}

	if year >= nationalAwarenessFrom {
		holidays = append(holidays, civil(year, time.November, 20))
	}

	slices.SortFunc(holidays, func(a, b decimal.Date) int { return a.Compare(b) })

	return holidays
}

// IsBusinessDay reports whether date is neither a weekend day nor a holiday.
func IsBusinessDay(date decimal.Date) bool {
	if date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
		return false
	}

	return !slices.ContainsFunc(Holidays(date.Year()), date.Equal)
}

// BusinessDays returns the business days of the year, ascending.
func BusinessDays(year int) []decimal.Date {
	var days []decimal.Date

	for date := civil(year, time.January, 1); date.Year() == year; date = date.AddDate(0, 0, 1) {
		if IsBusinessDay(date) {
			days = append(days, date)
		}
	}

	return days
}

// NextBusinessDay returns date if it is a business day, else the first one after it.
func NextBusinessDay(date decimal.Date) decimal.Date {
	for !IsBusinessDay(date) {
		date = date.AddDate(0, 0, 1)
	}

	return date
}

// PreviousBusinessDay returns the latest business day before date.
func PreviousBusinessDay(date decimal.Date) decimal.Date {
	for day := date.AddDate(0, 0, -1); ; day = day.AddDate(0, 0, -1) {
		if IsBusinessDay(day) {
			return day
		}
	}
}

func civil(year int, month time.Month, day int) decimal.Date {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// easterSunday computes Easter by the anonymous Gregorian algorithm.
func easterSunday(year int) decimal.Date {
	a := year % 19
	b, c := year/100, year%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := (h+l-7*m+114)%31 + 1

	return civil(year, time.Month(month), day)
}
