# Constants

ErrMissingRates is returned when an index has no figure for a date a benchmark needs, so the benchmark is not worked out rather than guessed.

# Types

## Benchmark

1. Index string, CDI, SELIC or IPCA
2. InstrumentID int, another instrument, when the index is empty

What an instrument's return is compared with.

## Performance

1. Date Date, the latest price date
2. StartDate Date, the last price date on or before the window start
3. Close Decimal, the latest price
4. Return Decimal, the percent change of the instrument's price
5. BenchmarkReturn Decimal, the benchmark's percent change over the same dates
6. Spread Decimal, the return minus the benchmark's, in percentage points
7. AtLeastUp, AtLeastDown bool, whether the spread reaches the threshold either way

Price returns on unadjusted prices: they leave out what an instrument paid out.

# Functions

## PercentChange(start Decimal, end Decimal) (Decimal, error)

The change from start to end in percent, with the Amount arithmetic.

#### Errors

- Return ErrInvalidInput for a start that is not above zero, and the parse error for a figure that is not a number.

## GrowthPercent(growth Decimal) (Decimal, error)

A growth factor, such as 1.0125, as a percent change.

#### Errors

- Return the parse error for a figure that is not a number.

## NewPerformance(instrumentReturn Decimal, benchmarkReturn Decimal, threshold Decimal) (Performance, error)

Work out the spread of the return over the benchmark's and whether it is at or above the threshold, or at or below minus it.

#### Errors

- Return the parse error for a figure that is not a number.
