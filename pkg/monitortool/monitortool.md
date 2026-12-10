# Interfaces

## Runner

1. Names() []string
2. Run(ctx Context, name string, given Params, dryRun bool) (RunResult, error)

Runs a monitor on demand; given are the settings the caller gave, nil when it gave none. Implemented by monitors.Trigger.

### Names() []string

The monitors the server has, sorted.

# Types

## runEventView

1. Type string
2. Subject \*string
3. Data RawMessage
4. New bool
5. Message \*string
6. MessageError \*string

An event of a run, snake_case keys, subject null when the event has none. message is the plain text of its notification and message_error the reason it could not be built; each is omitted when empty, so an event without text keeps the keys it always had.

## monitorRunView

1. Monitor string
2. DryRun bool
3. Settings string
4. NewEvents int
5. Events []runEventView
6. Error \*string

The result of run_monitor. Error is null unless the monitor failed.

# Functions

## Tool(names []string) Tool

The tool definition of run_monitor: the monitor parameter is an enum of names, params an object, dry_run a boolean that defaults to true. The description says what a dry run and a real run do, that each event carries the text of its message, that a real run is refused for a monitor not enabled in the monitors file, and that settings given replace the entry. Not read-only, not destructive, idempotent.

## Handler(runner Runner, timeout Duration) ToolHandlerFunc

Return the handler of run_monitor over the runner, with the deadline the servers give the tools that call providers or run a monitor.

1. Read the required monitor name.
2. Read the optional params, an object; absent means the caller gave no settings, an empty object means none are set.
3. Read dry_run, true when absent.
4. Call runner.Run with the timeout.
5. Return the run as a monitorRunView, events never null.

#### Errors

- **1.** if the name is missing, return the failure for a missing parameter.

---

- **2.** if params is present and not an object, return the failure.

---

- **4.** return the failure for an unknown monitor, refused settings and a real run of a monitor that is not enabled, which are the caller's; a timeout reports that nothing further was attempted.

Failures are mcptool.Failure with the shared caller errors, so the callers' mistakes carry their message and anything else is logged and hidden.

## viewOf(run RunResult) monitorRunView

The view of a run, with the new events counted, each event's message and message error omitted when empty, an empty list of events when there are none and the failure as Error when the monitor failed.
