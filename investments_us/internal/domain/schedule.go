package domain

import (
	"github.com/rthomazel/mcp/pkg/scheduler"
)

// The scheduler lives in pkg/scheduler, shared with the other servers.
type (
	ClockTime     = scheduler.ClockTime
	ScheduledTask = scheduler.Task
	Scheduler     = scheduler.Scheduler
)

// ParseClockTime reads a 24 hour HH:MM time of day.
func ParseClockTime(text string) (ClockTime, error) { return scheduler.ParseClockTime(text) }

// ParseClockTimes reads a comma separated list of HH:MM times, returned ascending.
func ParseClockTimes(text string) ([]ClockTime, error) { return scheduler.ParseClockTimes(text) }

// NewScheduler builds a Scheduler for the tasks in the given IANA timezone.
func NewScheduler(tasks []ScheduledTask, timezone string) (*Scheduler, error) {
	return scheduler.New(tasks, timezone)
}
