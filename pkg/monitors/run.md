# Constants

SettingsGiven = "given", SettingsConfigured = "configured" and SettingsDefault = "default": where the settings of a run on demand came from, the caller, the monitor's entry in the monitors file, or the monitor's own defaults.

# Types

## RunEvent

1. Type string
2. Subject \*string
3. Data RawMessage
4. New bool
5. Message string
6. MessageFailure string

An event a monitor recorded, or in a dry run would have recorded, in a run on demand. New is false when an event of the type and subject already existed, so nothing was or would be added. Message is the plain text of the notification the event produces, empty when the server has no renderer for the type or the text could not be built; MessageFailure then holds the reason in the second case.

## RunResult

1. Monitor string
2. DryRun bool
3. Settings string
4. Events []RunEvent
5. Failure string

What a run of a monitor on demand did: the events in the order the monitor recorded them, and the monitor's own failure message when it failed, empty when it did not. The count of new events is derived by the caller.

# Functions

## RunResult.NewEvents() int

The number of events with New set.
