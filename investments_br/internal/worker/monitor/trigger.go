package monitor

import (
	"github.com/rthomazel/mcp/pkg/fileloader"
	"github.com/rthomazel/mcp/pkg/monitors"
)

// Trigger runs a monitor on demand, see pkg/monitors.
type Trigger = monitors.Trigger

// NewTrigger indexes the monitors by name.
func NewTrigger(list []Monitor, loader *fileloader.Loader[Config]) *Trigger {
	return monitors.NewTrigger(list, loader)
}
