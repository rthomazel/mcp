# Types

## Monitor, Params, Config, IDSelection

Aliases of the monitor framework of pkg/monitors, shared with the other servers; see its model.

## Today = func() Date

The current date in the market timezone, a function so a monitor can be tested on any day.

# Functions

## NewToday(location Location) Today

A Today that reads the clock in the location, at midnight UTC of the date there.

## Task(monitor Monitor, at ClockTime, timeout Duration, loader \*Loader[Config]) Task

The monitor as a task for the scheduler, daily at the time: monitors.Task. The same time for every monitor.

## NewConfigLoader(path string, list []Monitor) \*Loader[Config]

The loader of the monitors file: monitors.NewConfigLoader. An empty path means no monitor runs.
