package monitor

import (
	"github.com/rthomazel/mcp/pkg/fileloader"
	"github.com/rthomazel/mcp/pkg/monitors"
)

// The capture and the trigger of a run on demand live in pkg/monitors, shared with the other servers.
type (
	EventSource     = monitors.EventSource
	CapturingEvents = monitors.CapturingEvents
	Trigger         = monitors.Trigger
)

// NewCapturingEvents wraps the outbox, so a run on demand can divert what the monitors record.
func NewCapturingEvents(source EventSource) *CapturingEvents {
	return monitors.NewCapturingEvents(source)
}

// TriggerOption sets an optional part of a Trigger, see pkg/monitors.
type TriggerOption = monitors.TriggerOption

// WithRenderers gives the trigger the renderers of the notifications, so a run shows each event's message.
var WithRenderers = monitors.WithRenderers

// NewTrigger indexes the monitors by name.
func NewTrigger(list []Monitor, loader *fileloader.Loader[Config], options ...TriggerOption) *Trigger {
	return monitors.NewTrigger(list, loader, options...)
}
