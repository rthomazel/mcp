package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestHolidays(t *testing.T) {
	format := func(year int) []string {
		var days []string
		for _, day := range Holidays(year) {
			days = append(days, day.Format(time.DateOnly))
		}

		return days
	}

	require.Equal(t, []string{
		"2026-01-01", "2026-02-16", "2026-02-17", "2026-04-03", "2026-04-21", "2026-05-01", "2026-06-04",
		"2026-09-07", "2026-10-12", "2026-11-02", "2026-11-15", "2026-11-20", "2026-12-25",
	}, format(2026), "Easter 2026 is 5 April")
	require.Equal(t, []string{
		"2025-01-01", "2025-03-03", "2025-03-04", "2025-04-18", "2025-04-21", "2025-05-01", "2025-06-19",
		"2025-09-07", "2025-10-12", "2025-11-02", "2025-11-15", "2025-11-20", "2025-12-25",
	}, format(2025), "Easter 2025 is 20 April")
	require.NotContains(t, format(2023), "2023-11-20", "not a national holiday before 2024")
	require.Contains(t, format(2024), "2024-03-29", "Good Friday, Easter 2024 is 31 March")
}

func TestIsBusinessDay(t *testing.T) {
	for date, want := range map[string]bool{
		"2026-11-26": true,  // Thursday, the day of the verified CDI figure
		"2026-11-27": true,  // Friday
		"2026-11-28": false, // Saturday
		"2026-11-29": false, // Sunday
		"2026-11-20": false, // Black Consciousness Day
		"2026-02-16": false, // Carnival Monday
		"2026-12-24": true,
		"2026-12-31": true,
	} {
		require.Equal(t, want, IsBusinessDay(date2(date)), date)
	}
}

func TestBusinessDays(t *testing.T) {
	days := BusinessDays(2026)
	require.Equal(t, "2026-01-02", days[0].Format(time.DateOnly))
	require.Equal(t, "2026-12-31", days[len(days)-1].Format(time.DateOnly))
	require.Len(t, days, 249, "261 weekdays less the 12 holidays that fall on one")
	for index := 1; index < len(days); index++ {
		require.True(t, days[index].After(days[index-1]))
	}
}

func TestNextBusinessDay(t *testing.T) {
	require.Equal(t, "2026-11-23", NextBusinessDay(date2("2026-11-20")).Format(time.DateOnly), "a holiday Friday goes to Monday")
	require.Equal(t, "2026-11-26", NextBusinessDay(date2("2026-11-26")).Format(time.DateOnly))
}

func TestPreviousBusinessDay(t *testing.T) {
	require.Equal(t, "2026-03-02", PreviousBusinessDay(date2("2026-03-03")).Format(time.DateOnly))
	require.Equal(t, "2026-02-27", PreviousBusinessDay(date2("2026-03-02")).Format(time.DateOnly), "over the weekend")
	require.Equal(t, "2026-02-13", PreviousBusinessDay(date2("2026-02-18")).Format(time.DateOnly), "over carnival")
	require.Equal(t, "2026-03-02", PreviousBusinessDay(date2("2026-03-03")).Format(time.DateOnly))
}

func date2(value string) time.Time {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}

	return parsed
}
