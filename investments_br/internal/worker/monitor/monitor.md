# Types

## Monitor, Params, Config, Selection

Aliases of the monitor framework of pkg/monitors, shared with the other servers; see its model. Selection is monitors.Selection of instrument ids.

## Today = func() Date

The current date in the market timezone, a function so a monitor can be tested on any day.

# Functions

## NewToday(location Location) Today

A Today that reads the clock in the location, at midnight UTC of the date there.

## Task(monitor Monitor, at ClockTime, timeout Duration, loader \*Loader[Config]) Task

The monitor as a task for the scheduler, daily at the time: monitors.Task. The same time for every monitor.

## NewConfigLoader(path string, list []Monitor) \*Loader[Config]

The loader of the monitors file: monitors.NewConfigLoader. An empty path means no monitor runs.

## instrumentName(ctx Context, instruments InstrumentStore, monitor string, id int) (string, bool, error)

Read the name of an instrument for a message. An instrument that is not registered is logged as a warning for the monitor and reported as not found, so the monitor skips it.

#### Errors

- Return the wrapped error for any other failure.
