# Constants

nationalAwarenessFrom = 2024, the first year Black Consciousness Day (20 November) is a national holiday.

# Functions

## Holidays(year int) []Date

Return the national holidays of the year, ascending, weekends included: 1 January, Carnival Monday and Tuesday (48 and 47 days before Easter), Good Friday (2 days before), 21 April, 1 May, Corpus Christi (60 days after), 7 September, 12 October, 2 November, 15 November, 25 December, and from 2024 on 20 November. 24 and 31 December are business days.

Easter is computed with the anonymous Gregorian algorithm. The list is the national fixed income calendar; the rate gap check compares it with the days the Central Bank publishes a daily rate for, which would show a holiday it has wrong.

## IsBusinessDay(date Date) bool

Return false for a Saturday, a Sunday or a holiday.

## BusinessDays(year int) []Date

Return the business days of the year, ascending.

## NextBusinessDay(date Date) Date

Return date if it is a business day, else the first business day after it.

## PreviousBusinessDay(date Date) Date

Return the latest business day before date, which is never date itself.
