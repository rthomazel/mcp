# Constants

businessDaysPerYear = 252.

growthPlaces = 24, the places kept at every step of a growth.

resultPlaces = 10, the places of an Amount's text.

# Types

## Curve

What a growth is read from: the business days and the index figures of a window. The store loads it; Growth never touches the store.

1. Index string
2. Percent Decimal, the percent of the index
3. Days []Date, the business days of the window, ascending
4. Rates map[Date]Decimal, the figures in percent: the daily rate of CDI and SELIC by date, the monthly change of IPCA dated the first of its month
5. StaleDays int, how many days old the latest daily rate may be, counted to the end of the window, for the days after it not to count as missing; zero counts every missing day

### Growth(spread, from, to) (Decimal, int, error)

How much one unit grows over the business days in [from, to) and how many figures were missing. A missing figure counts as no growth.

1. When to is not after from the growth is 1 with no gaps.
2. CDI and SELIC: the product over the days of 1 + rate/100 × percent/100, a day without a rate a gap. The gaps at the end of the window, after the latest day that has a rate, are not counted (withoutUnpublished) when StaleDays is above zero and that day is at most StaleDays before the end of the window: they are only not yet published. A hole before the latest rate, a window with no rate at all and an older latest rate keep their gaps. The growth is the same either way.
3. IPCA: the product of 1 + figure/100 over the months from the month before from's to two months before to's, a month without a figure a gap.
4. FIXED: 1.
5. When the window has days and the spread is not zero, the product is multiplied by (1 + spread/100) ^ (days / 252).
6. Empty percent or spread read as zero. Returns ErrInvalidInput for text that is not a number.

## Amount

A sum of money in the valuation and the tax, the one place Go does arithmetic on decimals.

1. NewAmount(text) reads a decimal text; empty reads as zero. Returns ErrInvalidInput.
2. Times(factor text), Plus, Minus and Negated.
3. Text gives the amount to ten places, trailing zeros dropped.
4. Percent(rate text) is the amount times the rate over a hundred. Returns ErrInvalidInput.
5. Ratio(numerator, denominator Amount) is the amount times the numerator over the denominator, to 24 places; the denominator must not be zero.
6. Sign is -1, 0 or 1.
7. Floor is the amount, or zero when it is negative.

## Amount.Fixed(places int32) Decimal

The amount rounded to the places and always written with them, for display.
