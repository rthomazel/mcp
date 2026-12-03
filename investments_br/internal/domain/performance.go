package domain

import (
	"errors"
	"fmt"

	"github.com/rthomazel/mcp/pkg/decimal"
)

// ErrMissingRates is returned when an index has no figure for a date a benchmark needs, so the benchmark is not
// worked out rather than guessed.
var ErrMissingRates = errors.New("rates are missing for the window")

// Benchmark is what an instrument's return is compared with: an index of the stored rates, or another instrument.
type Benchmark struct {
	Index        string // CDI, SELIC or IPCA
	InstrumentID int    // another instrument, when Index is empty
}

// Performance is the return of an instrument over a window against its benchmark's, on the latest price date.
// Returns are price returns, in percent, on unadjusted prices.
type Performance struct {
	Date            decimal.Date
	StartDate       decimal.Date // last price date on or before the window start
	Close           decimal.Decimal
	Return          decimal.Decimal // percent change of the instrument's price
	BenchmarkReturn decimal.Decimal // percent
	Spread          decimal.Decimal // Return minus BenchmarkReturn, in percentage points
	AtLeastUp       bool            // Spread is at or above the threshold
	AtLeastDown     bool            // Spread is at or below minus the threshold
}

// PercentChange is the change from start to end in percent. Start must be above zero.
func PercentChange(start, end decimal.Decimal) (decimal.Decimal, error) {
	from, err := NewAmount(start)
	if err != nil {
		return "", err
	}

	if from.Sign() <= 0 {
		return "", fmt.Errorf("%w: the start price %q must be above zero", ErrInvalidInput, start)
	}

	to, err := NewAmount(end)
	if err != nil {
		return "", err
	}

	one, _ := NewAmount("1")

	change, err := one.Ratio(to, from).Minus(one).Times("100")
	if err != nil {
		return "", err
	}

	return change.Text(), nil
}

// GrowthPercent is a growth factor, such as 1.0125, as a percent change.
func GrowthPercent(growth decimal.Decimal) (decimal.Decimal, error) {
	factor, err := NewAmount(growth)
	if err != nil {
		return "", err
	}

	one, _ := NewAmount("1")

	change, err := factor.Minus(one).Times("100")
	if err != nil {
		return "", err
	}

	return change.Text(), nil
}

// NewPerformance works out the spread of a return over a benchmark's and whether it reaches the threshold, in
// percentage points, either way.
func NewPerformance(instrumentReturn, benchmarkReturn, threshold decimal.Decimal) (Performance, error) {
	own, err := NewAmount(instrumentReturn)
	if err != nil {
		return Performance{}, err
	}

	benchmark, err := NewAmount(benchmarkReturn)
	if err != nil {
		return Performance{}, err
	}

	limit, err := NewAmount(threshold)
	if err != nil {
		return Performance{}, err
	}

	spread := own.Minus(benchmark)

	return Performance{
		Return: instrumentReturn, BenchmarkReturn: benchmarkReturn, Spread: spread.Text(),
		AtLeastUp: spread.Minus(limit).Sign() >= 0, AtLeastDown: spread.Plus(limit).Sign() <= 0,
	}, nil
}
