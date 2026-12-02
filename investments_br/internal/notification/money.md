# Functions

## Reais(reais Decimal) string

Write an amount of reais the Brazilian way, `R$ 12.345,67`: rounded to cents, thousands separated by dots and a comma before the cents. A text that is not a number is returned as it is, so a message is never lost to a malformed figure.

## Money(reais Decimal, rate \*FXRate) string

Write the amount with Reais and, when the event has a rate, the same amount in the display currency, converted with ToCurrency and written the English way, with the rate and its date: `R$ 12.345,67 (US$ 2,215.42 at 5.5726 on 2026-11-27)`. The symbols are US$ and €, and the code for any other. A rate that cannot convert, such as zero, shows reais alone.

## Percent(percent Decimal) string

Write a percent to one decimal with its sign, `-3.4%` and `+1.0%`; a text that is not a number is returned with the sign.

## group(fixed string, thousands string, point string) string

Write a fixed-point decimal with the thousands separated by `thousands` and `point` before the fraction, keeping a leading minus.

Amounts of events are reais and the display currency is only shown beside them; no renderer calculates with the rate except to convert for display.
