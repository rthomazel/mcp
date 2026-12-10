package monitors

import "encoding/json"

// Where the settings of a run of a monitor on demand came from.
const (
	// SettingsGiven are the settings the caller gave.
	SettingsGiven = "given"
	// SettingsConfigured are the settings of the monitor's entry in the monitors file.
	SettingsConfigured = "configured"
	// SettingsDefault are the monitor's own defaults, when it has no entry and the caller gave none.
	SettingsDefault = "default"
)

// RunEvent is an event a monitor recorded, or in a dry run would have recorded, in a run on demand. New is false
// when an event of the type and subject already existed, so nothing was or would be added.
type RunEvent struct {
	Type    string
	Subject *string
	Data    json.RawMessage
	New     bool

	// Message is the plain text of the notification the event produces, empty when the server has no renderer for
	// the type or the text could not be built, in which case MessageFailure says why.
	Message        string
	MessageFailure string
}

// RunResult is what a run of a monitor on demand did: the events in the order the monitor recorded them, and the
// message of the monitor's own failure, empty when it did not fail.
type RunResult struct {
	Monitor  string
	DryRun   bool
	Settings string
	Events   []RunEvent
	Failure  string
}

// NewEvents is the number of events that were, or in a dry run would be, added.
func (r RunResult) NewEvents() int {
	count := 0

	for _, event := range r.Events {
		if event.New {
			count++
		}
	}

	return count
}
