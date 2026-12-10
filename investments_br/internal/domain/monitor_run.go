package domain

import "github.com/rthomazel/mcp/pkg/monitors"

// The result of a run of a monitor on demand is shared with the other servers, see pkg/monitors.
type (
	RunEvent   = monitors.RunEvent
	MonitorRun = monitors.RunResult
)

// Where the settings of a run of a monitor on demand came from.
const (
	SettingsGiven      = monitors.SettingsGiven
	SettingsConfigured = monitors.SettingsConfigured
	SettingsDefault    = monitors.SettingsDefault
)
