# Types

## Movement

The content of a portfolio movement message: Rose, Percent (rounded, unsigned), Window, ValueLabel, From, To, Market, Trades, Gainers and Losers (each already written with its amount), and Note. Amounts are written by the server in its own currency.

# Functions

## Movement.Text() string

Join with newlines:

1. "Portfolio fell|rose {Percent}% over {Window}."
2. "{ValueLabel} value went from {From} to {To}: market {Market}, trades {Trades}."
3. "Largest gains: {Gainers joined by ", "}." when there are gainers.
4. "Largest losses: {Losers joined by ", "}." when there are losers.
5. Note when it is not empty.

## UnsignedPercent(percent Decimal) (string, error)

Round to one decimal place, halves away from zero, without the sign; an error when the text is not a decimal number.

## StdDevs(variation Decimal) (string, error)

As UnsignedPercent, with two decimal places.
