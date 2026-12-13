# Functions

## BRL(brl Decimal) string

Write an amount of BRL the Brazilian way, `R$ 12.345,67`: rounded to cents, thousands separated by dots and a comma before the cents. A text that is not a number is returned as it is, so a message is never lost to a malformed figure.

## SignedBRL(brl Decimal) string

Write an amount of BRL as BRL does with its sign before the currency, `+R$ 1.000,00` and `-R$ 50,00`; zero and positive amounts have a plus.

## Percent(percent Decimal) string

Write a percent to one decimal with its sign, `-3.4%` and `+1.0%`; a text that is not a number is returned with the sign.

## group(fixed string, thousands string, point string) string

Write a fixed-point decimal with the thousands separated by `thousands` and `point` before the fraction, keeping a leading minus.

Amounts of events are BRL and messages show BRL alone: the foreign currency conversion was dropped as noise. Events still carry the rate of their date.
