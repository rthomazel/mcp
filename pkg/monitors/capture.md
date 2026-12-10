# Types

## EventSource

1. the outbox Store, as the monitors use it
2. Recorded(ctx Context, eventType string, subject string) (bool, error)

The events outbox with the existence check of outbox.PGStore.Recorded. The Postgres outbox is one.

## CapturingEvents

1. outbox.Store
2. source EventSource

The events store the monitors are built with. It is the outbox itself until a run on demand puts a capture on the context, so the scheduled runs are unchanged and a monitor needs no knowledge of either. The outbox worker is given the plain outbox, never this wrapper.

## capture

1. dryRun bool
2. mu Mutex
3. events []RunEvent
4. seen map[string]bool

What one run on demand collects from the Record calls of the monitor. seen holds the type and subject of the events a dry run has already listed, a separator apart.

# Functions

## NewCapturingEvents(source EventSource) \*CapturingEvents

Wrap the outbox.

## withCapture(ctx Context, dryRun bool) (Context, \*capture)

Put a new capture on the context and return both.

## CapturingEvents.Record(ctx Context, draft Draft) (created bool, err error)

1. Read the capture from ctx. If there is none, return Record of the outbox.
2. If the capture is for a dry run, return capture.dry(ctx, source, draft).
3. Record the draft in the outbox, add it to the capture with New set to created, and return created.

#### Errors

- **3.** if recording fails, return the error and add nothing.

Only Record is intercepted. The other outbox methods, Latest among them, pass through, so a monitor that reads the events it recorded earlier reads the stored ones only, and the events of a dry run never count for it, not even for later judgments of the same run. This holds while Record is the only write a monitor makes.

## capture.dry(ctx Context, source EventSource, draft Draft) (bool, error)

1. Validate the draft as the outbox does and return its error.
2. If the draft has no subject, it is new.
3. Otherwise it is not new when its type and subject are in seen, or when source.Recorded says the event exists. Add them to seen when new.
4. Add the draft to the capture with that New and return it.

A dry run stores nothing, so the later Record calls of the same run see the earlier ones only through seen, which makes a subject listed twice in a run new once, as a real run would.

#### Errors

- **3.** if Recorded fails, return the wrapped error.

## capture.add(draft Draft, isNew bool)

Under the lock, append a RunEvent with the draft's type, subject and a copy of its data.
