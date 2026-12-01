# Constants

DateFormat = "2006-01-02", the layout of the dates tools take and return.
InternalErrorText = "internal error, see the server logs", what a caller sees for a failure that is not theirs.

# Functions

## IsCallerError(err error) bool

Return whether err is apperr.ErrInvalidInput, outbox.ErrEventNotFound or outbox.ErrEventNotRemovable.

## Failure(ctx Context, tool string, err error, callerFault ...func(error) bool) *CallToolResult

1. if IsCallerError accepts err, or any callerFault predicate does, return a tool error with its message; caller mistakes are not logged.
2. if err is a deadline exceeded, log it at warn level and return a tool error saying the call timed out.
3. Otherwise log it at error level with the tool name and return a tool error with InternalErrorText.

Messages that reach the caller never carry what the log holds, such as connection strings or credentials.

## JSONResult(value any) (*CallToolResult, error)

Return value as indented JSON text; when it cannot be marshalled, log it and return a tool error with InternalErrorText. The error is always nil.

## RequireString(req CallToolRequest, name string) (string, error)

Return the trimmed parameter, or apperr.ErrInvalidInput naming it when it is missing or blank.

## ParseDate(name string, value string) (*Date, error)

Trim the value; return nil when it is empty, the parsed YYYY-MM-DD date otherwise, or apperr.ErrInvalidInput naming the parameter.

## RequireDate(req CallToolRequest, name string) (Date, error)

Read the parameter with RequireString and parse it with ParseDate.

## OptionalDate(req CallToolRequest, name string) (*Date, error)

Parse the parameter with ParseDate; nil when absent.

## ParseTimestamp(name string, value string) (Time, error)

Parse an RFC 3339 value, or return apperr.ErrInvalidInput naming the parameter.
