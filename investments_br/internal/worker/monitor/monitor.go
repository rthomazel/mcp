package monitor

import (
	"time"

	"github.com/rthomazel/mcp/pkg/fileloader"
	"github.com/rthomazel/mcp/pkg/monitors"
	"github.com/rthomazel/mcp/pkg/scheduler"

	"github.com/rthomazel/mcp/pkg/decimal"
)

// The monitor framework lives in pkg/monitors, shared with the other servers.
type (
	Monitor     = monitors.Monitor
	Params      = monitors.Params
	Config      = monitors.Config
	IDSelection = monitors.IDSelection
)

// Today gives the current date in the market timezone, so a monitor can be tested at any day.
type Today func() decimal.Date

// NewToday builds a Today that reads the clock in the location.
func NewToday(location *time.Location) Today { return todayFrom(time.Now, location) }

func todayFrom(clock func() time.Time, location *time.Location) Today {
	return func() decimal.Date {
		now := clock().In(location)

		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	}
}

// Task is the monitor as a task for the scheduler, run daily at the given time of day when the monitors
// configuration enables it.
func Task(monitor Monitor, at scheduler.ClockTime, timeout time.Duration, loader *fileloader.Loader[Config]) scheduler.Task {
	return monitors.Task(monitor, at, timeout, loader)
}

// NewConfigLoader builds the loader of the monitors file; an empty path means no monitor runs.
func NewConfigLoader(path string, list []Monitor) *fileloader.Loader[Config] {
	return monitors.NewConfigLoader(path, list)
}
