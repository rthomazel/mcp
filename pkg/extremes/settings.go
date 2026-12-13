package extremes

import (
	"fmt"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
	"github.com/rthomazel/mcp/pkg/monitors"
)

// The settings of the monitors.
const (
	IncrementKey    = "increment_pct" // the drawdown step, a positive percent
	IntervalKey     = "interval"      // the least time between announced highs
	DefaultInterval = "15d"           // the interval of a monitor that sets none
)

// DrawdownSettings reads the increment of a drawdown monitor and refuses any setting other than it and the extra
// ones, which the caller reads.
func DrawdownSettings(params monitors.Params, extra ...string) (decimal.Decimal, error) {
	if err := params.Unknown(append([]string{IncrementKey}, extra...)...); err != nil {
		return "", err
	}

	increment, ok, err := params.Decimal(IncrementKey)
	if err != nil {
		return "", err
	}

	if !ok {
		return "", fmt.Errorf("setting %q is required", IncrementKey)
	}

	if increment.Sign() <= 0 {
		return "", fmt.Errorf("setting %q must be greater than zero, got %q", IncrementKey, increment)
	}

	return increment, nil
}

// HighSettings reads the interval of an all-time high monitor and refuses any setting other than it and the extra
// ones, which the caller reads.
func HighSettings(params monitors.Params, extra ...string) (duration.Duration, error) {
	if err := params.Unknown(append([]string{IntervalKey}, extra...)...); err != nil {
		return duration.Duration{}, err
	}

	return params.DurationOr(IntervalKey, DefaultInterval)
}
