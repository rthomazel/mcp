package monitor

import (
	"context"
	"time"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
	"github.com/rthomazel/mcp/pkg/duration"
	"github.com/rthomazel/mcp/pkg/fileloader"
	"github.com/rthomazel/mcp/pkg/monitors"
)

// The monitor framework lives in pkg/monitors, shared with the other servers.
type (
	Monitor   = monitors.Monitor
	Params    = monitors.Params
	Config    = monitors.Config
	Entry     = monitors.Entry
	Selection = monitors.Selection[string]
	direction = monitors.Direction
)

const (
	directionKey       = monitors.DirectionKey
	heldInstrumentsKey = monitors.HeldKey
	directionUp        = monitors.DirectionUp
	directionDown      = monitors.DirectionDown
	directionBoth      = monitors.DirectionBoth
)

// Task is the monitor as a task for the scheduler, run daily at the given time
// of day when the monitors configuration enables it.
func Task(monitor Monitor, at domain.ClockTime, timeout time.Duration, loader *fileloader.Loader[Config]) domain.ScheduledTask {
	return monitors.Task(monitor, at, timeout, loader)
}

// NewConfigLoader builds the loader of the monitors file; an empty path means
// no monitor runs.
func NewConfigLoader(path string, list []Monitor) *fileloader.Loader[Config] {
	return monitors.NewConfigLoader(path, list)
}

func directionFrom(params Params) (direction, error) { return monitors.DirectionFrom(params) }

func lastEventDate(ctx context.Context, events domain.EventStore, eventType, subjectPrefix string) (*domain.Date, error) {
	return monitors.LastEventDate(ctx, events, eventType, subjectPrefix)
}

func withinInterval(last *domain.Date, interval duration.Duration, latest domain.Date) bool {
	return monitors.WithinInterval(last, interval, latest)
}
