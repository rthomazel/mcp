# Types

## EventSource, CapturingEvents, Trigger

Aliases of the types in pkg/monitors, shared with the other servers; see its capture and trigger models. The monitors are built with the CapturingEvents, which is the outbox itself until a run on demand puts a capture on the context, and the outbox worker with the plain store.

# Functions

## NewCapturingEvents(source EventSource) \*CapturingEvents

Delegates to NewCapturingEvents in pkg/monitors. The Postgres events store is an EventSource.

## NewTrigger(list []Monitor, loader \*Loader[Config], options ...TriggerOption) \*Trigger

Delegates to NewTrigger in pkg/monitors. TriggerOption is the alias of monitors.TriggerOption, and WithRenderers of monitors.WithRenderers.
