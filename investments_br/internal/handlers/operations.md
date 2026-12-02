# Functions

## Handler.HandleListUpdates(ctx Context, req CallToolRequest) (\*CallToolResult, error)

Read the updates log by the optional data_type, status and limit, and return the rows, newest first.

#### Errors

- Return the failure, for a data type or status the log does not know or a limit it refuses.

## Handler.latestUpdate(ctx Context, tool string, dataType string) (\*CallToolResult, error)

Return the newest row of the updates log of the data type as `update`, null when there is none.

## Handler.HandleGetStatus(ctx Context, req CallToolRequest) (\*CallToolResult, error)

1. Count the instruments.
2. For each rate index, read the latest rate date; an empty series is a problem.
3. For each priced instrument, read the latest price; one with no price is a problem. Report the newest price date.
4. Read the first lot date and the latest snapshot date. Snapshots are expected through the business day before today, since today's are written in the evening. When something was held by then, no snapshot, or a latest one before it, is a problem.
5. For each data type of the updates log, read its latest run; one whose status is not completed is a problem.
6. List the events given up on and the expired ones, each with its id, type, subject, recorded time and failures, never its data. Events given up on are a problem; expired ones are not.
7. Return healthy when there is no problem, the problems, today, the counts and dates read, the latest run of each data type, and the two lists of events.

#### Errors

- Return the failure for any read.

## Handler.HandleRemoveEvent(ctx Context, req CallToolRequest) (\*CallToolResult, error)

Read the required id and remove the event with Remove, which refuses one that is not given up on or expired. Return the removed id.

#### Errors

- Return the failure for a missing id, an unknown event or one that cannot be removed; the last two carry the outbox's message.
