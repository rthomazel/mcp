# Interfaces

## Store

1. Record(ctx Context, draft Draft) (created bool, err error)
2. ListDue(ctx Context, typePrefix string, limit int) ([]Event, error)
3. SaveOutcome(ctx Context, id int64, outcome Outcome) error
4. Remove(ctx Context, id int64) error
5. Prune(ctx Context) (int, error)
6. Latest(ctx Context, eventType string, subjectPrefix string) (*Event, error)

The events outbox. Consumed by the worker and by each server's monitors and tools.

### Record(ctx Context, draft Draft) (created bool, err error)

Validates draft and inserts it into the outbox. When the draft has a subject and an event of the same type and subject already exists, does nothing and reports created false, so a monitor announces each subject once; a removed event no longer counts. Returns ErrInvalidInput for an invalid draft.

### ListDue(ctx Context, typePrefix string, limit int) ([]Event, error)

Returns up to limit events whose type starts with typePrefix, empty for any, that Event.Eligible accepts at the store's current time, oldest first by recorded time then id: not fully handled, not given up on, not yet expired, and past their backoff. Expired and given-up events are never returned. Events of other types are not read, so one kind of worker never sees or fails another kind's events. Returns ErrInvalidInput for a non-positive limit.

### SaveOutcome(ctx Context, id int64, outcome Outcome) error

Applies the outcome of one handling pass in one transaction: adds the succeeded handler names to the event, sets it fully handled when the outcome says so, and for a failure counts it and postpones the next attempt by the policy's backoff for the new count. When the count reaches the policy's maximum failures the event is given up on instead, an error is logged naming its id, type and failure count and never its payload, and an event of the store's failed type announcing it is recorded in the same transaction, except for an event that is itself of that type, which only logs, and when the store has no failed type. Returns ErrInvalidInput for an invalid outcome and ErrEventNotFound when the event is gone.

### Remove(ctx Context, id int64) error

Deletes an event that was given up on or has expired. Returns ErrEventNotFound for an unknown id, and ErrEventNotRemovable for an event that is pending, backing off or fully handled; nothing is deleted then.

### Latest(ctx Context, eventType string, subjectPrefix string) (*Event, error)

Returns the most recently recorded event of the type whose subject starts with subjectPrefix, empty for any, handled or not, newest by recorded time then id; nil when there is none, which includes events deleted by pruning. Monitors read the date in its payload to space their announcements.

### Prune(ctx Context) (int, error)

Deletes fully handled events whose handling finished the policy's retention or longer ago, and returns how many. Events not fully handled are never deleted, however old.

# Types

