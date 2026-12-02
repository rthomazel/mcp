# Types

## DataRunFailed

1. updates updatelog.Store
2. events EventStore
3. location Location, the market timezone, which names the date of a run

Watches the latest run of the rates, prices and snapshots jobs. Specified in spc/monitors/data-run-failed.spec.md.

# Functions

## NewDataRunFailed(updates Store, events EventStore, location Location) \*DataRunFailed

Build the monitor.

## DataRunFailed.Name() string

The event type without its prefix: data.run-failed.

## DataRunFailed.ValidateParams(params Params) error

Reject any setting; the monitor takes none.

## bad(update Update) bool

A run is bad when it failed, for any data type, or is incomplete for the rates or the prices. An incomplete snapshots run counts holdings with reasons they cannot be trusted, which other monitors announce.

## DataRunFailed.Run(ctx Context, params Params) error

1. For the rates, the prices and the snapshots, read the newest row of the updates log.
2. If there is none or the run is not bad, log that it is fine.
3. Otherwise record a data run failed event with the run as data, and the data type, an at sign and the date the run started in the market timezone as subject.

#### Errors

- **1.** return the wrapped error.
- **3.** return the wrapped error for encoding or recording.

A run is announced once; a source that keeps failing announces again each day, since each day's run has its own date. A job that did not run leaves the old latest run, which records nothing new.
