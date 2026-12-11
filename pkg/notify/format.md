# Constants

ShortDateLayout = "06-01-02", the layout of a date written as yy-mm-dd.

# Functions

## ShortDate(date Time) string

Return the date as yy-mm-dd, for example 26-12-07, the compact form notification texts use.

## LastAnnounced(date *Time) string

1. if date is nil, return an empty string.
2. Return a space, "Last announced ", the short date of date and a period.

The leading space lets a renderer append it to the sentence of an all-time high; nil gives nothing to append.
