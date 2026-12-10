package monitor

import "github.com/rthomazel/mcp/pkg/monitors"

// The capture of a run on demand lives in pkg/monitors, shared with the other servers.
type (
	EventSource     = monitors.EventSource
	CapturingEvents = monitors.CapturingEvents
)

// NewCapturingEvents wraps the outbox.
func NewCapturingEvents(source EventSource) *CapturingEvents {
	return monitors.NewCapturingEvents(source)
}
