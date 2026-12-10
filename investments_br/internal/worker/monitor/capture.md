# Types

## EventSource, CapturingEvents

Aliases of the types in pkg/monitors, shared with the other servers; see its capture model. The monitors are built with the CapturingEvents, the outbox worker with the plain store.

# Functions

## NewCapturingEvents(source EventSource) \*CapturingEvents

Delegates to NewCapturingEvents in pkg/monitors.
