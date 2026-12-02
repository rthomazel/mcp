# Types

## SnapshotIncomplete

1. snapshots SnapshotStore
2. events EventStore
3. today Today

Watches for the business day before today, which snapshots are expected through, having no snapshot although something was held. Specified in spc/monitors/snapshot-incomplete.spec.md.

# Functions

## NewSnapshotIncomplete(snapshots SnapshotStore, events EventStore, today Today) \*SnapshotIncomplete

Build the monitor.

## SnapshotIncomplete.Name() string

The event type without its prefix: snapshot.incomplete.

## SnapshotIncomplete.ValidateParams(params Params) error

Reject any setting; the monitor takes none.

## SnapshotIncomplete.Run(ctx Context, params Params) error

1. Take the business day before today.
2. Read the date of the first lot.
3. If there is none, or it is after that day, log that nothing was held and return.
4. List one snapshot of that day.
5. If there is one, log that nothing is incomplete and return.
6. Record a snapshot incomplete event with the date as data and its text as subject.

#### Errors

- **2, 4.** return the wrapped error.
- **6.** return the wrapped error for encoding or recording.

An event for a date exists once, so a date is announced once however often it is judged. A snapshot with reasons counts as stored.
