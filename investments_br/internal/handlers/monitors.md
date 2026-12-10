# Types

## runEventView

1. Type string
2. Subject \*string
3. Data RawMessage
4. New bool

An event of a run, snake_case keys, subject null when the event has none.

## monitorRunView

1. Monitor string
2. DryRun bool
3. Settings string
4. NewEvents int
5. Events []runEventView
6. Error \*string

The result of run_monitor. Error is null unless the monitor failed.

# Functions

## Handler.HandleRunMonitor(ctx Context, req CallToolRequest) (\*CallToolResult, error)

1. Read the required monitor name.
2. Read the optional params, an object; absent means the caller gave no settings, an empty object means none are set.
3. Read dry_run, true when absent.
4. Call Monitors.Run with the long timeout.
5. Return the run as a monitorRunView, events never null.

#### Errors

- **1.** if the name is missing, return the failure for a missing parameter.

---

- **2.** if params is present and not an object, return the failure.

---

- **4.** return the failure for an unknown monitor, refused settings and a real run of a monitor that is not enabled, which are the caller's; a timeout reports that nothing further was attempted.

## runMonitorTool(names []string) Tool

The tool definition: the monitor parameter is an enum of names, params an object, dry_run a boolean that defaults to true. The description says what a dry run and a real run do, that a real run is refused for a monitor not enabled in the monitors file, and that settings given replace the entry. Not read-only, not destructive, idempotent.
