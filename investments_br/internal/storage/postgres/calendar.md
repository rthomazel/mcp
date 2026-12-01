# Functions

## Store.EnsureCalendar(ctx, from, to Date) error

For each year from the first date's year to the last date's, read whether the year is recorded in calendar_years; for a year that is not, insert its business days, from domain.BusinessDays, and the year in one transaction, ignoring rows already there. A stored year is never rewritten, so a holiday added to the calendar later needs the year's rows deleted by hand.

The tables are read by the SQL functions of the valuation, which count business days; a year missing from them would count none, so every path that values or checks rates ensures the years it spans first.

#### Errors

- wrap a database error naming the year.
