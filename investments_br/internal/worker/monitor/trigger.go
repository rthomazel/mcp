package monitor

import (
	"github.com/rthomazel/mcp/pkg/fileloader"
	"github.com/rthomazel/mcp/pkg/monitors"
)

// Trigger runs a monitor on demand, see pkg/monitors.
type Trigger = monitors.Trigger

// TriggerOption sets an optional part of a Trigger, see pkg/monitors.
type TriggerOption = monitors.TriggerOption

// WithRenderers gives the trigger the renderers of the notifications, so a run shows each event's message.
var WithRenderers = monitors.WithRenderers

// NewTrigger indexes the monitors by name.
func NewTrigger(list []Monitor, loader *fileloader.Loader[Config], options ...TriggerOption) *Trigger {
	return monitors.NewTrigger(list, loader, options...)
}
