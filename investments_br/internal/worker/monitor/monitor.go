package monitor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/duration"
	"github.com/rthomazel/mcp/pkg/fileloader"
	"github.com/rthomazel/mcp/pkg/monitors"
	"github.com/rthomazel/mcp/pkg/scheduler"

	"github.com/rthomazel/mcp/pkg/decimal"
)

// The monitor framework lives in pkg/monitors, shared with the other servers.
type (
	Monitor   = monitors.Monitor
	Params    = monitors.Params
	Config    = monitors.Config
	Selection = monitors.Selection[int]
	direction = monitors.Direction
)

const (
	directionKey       = monitors.DirectionKey
	heldInstrumentsKey = monitors.HeldKey
	directionUp        = monitors.DirectionUp
	directionDown      = monitors.DirectionDown
	directionBoth      = monitors.DirectionBoth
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

func directionFrom(params Params) (direction, error) { return monitors.DirectionFrom(params) }

func lastEventDate(ctx context.Context, events domain.EventStore, eventType, subjectPrefix string) (*decimal.Date, error) {
	return monitors.LastEventDate(ctx, events, eventType, subjectPrefix)
}

func withinInterval(last *decimal.Date, interval duration.Duration, latest decimal.Date) bool {
	return monitors.WithinInterval(last, interval, latest)
}

// instrumentName reads the name of an instrument for a message. An instrument that is not registered is logged
// as a warning for the monitor and reported as not found, so the monitor skips it.
func instrumentName(ctx context.Context, instruments domain.InstrumentStore, monitor string, id int) (string, bool, error) {
	instrument, err := instruments.GetInstrument(ctx, id)
	if errors.Is(err, domain.ErrInstrumentNotFound) {
		slog.WarnContext(ctx, monitor+" monitor: not a registered instrument", "instrument", id)

		return "", false, nil
	}

	if err != nil {
		return "", false, fmt.Errorf("reading instrument: %w", err)
	}

	return instrument.Name, true, nil
}
