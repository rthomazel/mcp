# Types

## Drawdown

The content of a message announcing a level of drawdown: Lead (what is measured and how, such as `QQQ closed at` or `Assets worth`), Value, Date, Percent (signed, such as `-7.2%`), High, HighDate, Level (the negative percent announced), Since (first date of the stay at or below the level) and Note. Amounts and percents are written by the server in its own currency.

## NewHigh

The content of a message announcing a new all-time high: Lead (such as `QQQ closed at all-time high`), Value, Date, Gain (the increase in the currency, signed, optional), Percent (signed), Previous, PreviousDate, Last (date of the last announced high, nil when none) and Note. Written by the server as Drawdown is.

## Recovery

The content of a message announcing a recovery: Lead (what recovered and to where, such as `QQQ recovered to` or `Assets recovered to`), Value, Below (the distance below the high, unsigned, such as `4.0%`), AtHigh (the value is back at the high, Below is ignored), High, HighDate, LowPercent (signed), LowDate and Note. No date for the value, which is the day the message is received. Written by the server as Drawdown is.

# Functions

## Drawdown.Text() string

1. "{Lead} {Value} {Date}, {Percent} drawdown from {High} {HighDate}. Below {Level}% since {Since}." with ShortDate for dates.
2. Note on its own line when it is not empty.

## NewHigh.Text() string

1. "{Lead} {Value} {Date}, {increase} over {Previous} {PreviousDate}." followed by LastAnnounced(Last); the increase is Percent, or "{Gain} ({Percent})" when there is a Gain.
2. Note on its own line when it is not empty.

## Recovery.Text() string

1. "{Lead} {Value}, {Below} below high {High} {HighDate}. {LowPercent} low on {LowDate}." with ShortDate for dates; "at high" in place of "{Below} below high" when AtHigh.
2. Note on its own line when it is not empty.
