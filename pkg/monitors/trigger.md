# Types

## Trigger

1. monitors map[string]Monitor
2. names []string
3. loader \*Loader[Config]

Runs a monitor on demand: the monitor list and the loader of the monitors file the scheduled tasks use.

# Functions

## NewTrigger(list []Monitor, loader \*Loader[Config]) \*Trigger

Index the monitors by name and keep the names sorted.

## Trigger.Names() []string

The names, sorted.

## Trigger.Run(ctx Context, name string, given Params, dryRun bool) (RunResult, error)

1. Find the monitor by name.
2. Read the current monitors configuration and the monitor's entry.
3. Choose the settings and where they came from: given when it is not nil, else the entry's when there is one, else none, the monitor's defaults.
4. Ask the monitor to validate the settings.
5. If this is not a dry run and there is no entry or it is disabled, refuse.
6. Put a capture on the context for the mode and call the monitor's Run with the settings.
7. If the context is done, return its error.
8. Return the monitor, the mode, the source of the settings, the captured events and the failure message of the run, empty when it succeeded.

#### Errors

- **1.** if the name is unknown, return ErrInvalidInput naming the monitors the server has.

---

- **2.** if the configuration cannot be read, return the wrapped error.

---

- **4.** if the settings are refused, return ErrInvalidInput wrapping the monitor's reason.

---

- **5.** return ErrInvalidInput saying the monitor is not enabled in the monitors file, so it can only be dry run.

---

- **6.** a failure of the monitor is not returned: it goes to the result, with the events listed until then.

Unlike the scheduler, a run on demand does not skip a monitor that is disabled or has no entry when it is dry run: the point is to see what it would do. The monitors must have been built with a CapturingEvents for the capture to divert anything.
