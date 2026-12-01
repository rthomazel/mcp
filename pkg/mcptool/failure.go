package mcptool

import (
	"context"
	"errors"
	"log/slog"

	"github.com/mark3labs/mcp-go/mcp"
)

// Failure turns an error into a tool error. Caller mistakes, the errors
// IsCallerError or one of the extra predicates accepts, carry their message and
// are not logged; a timeout is reported without detail; anything else is logged
// and hidden behind InternalErrorText.
func Failure(ctx context.Context, tool string, err error, callerFault ...func(error) bool) *mcp.CallToolResult {
	if IsCallerError(err) {
		return mcp.NewToolResultError(err.Error())
	}

	for _, matches := range callerFault {
		if matches(err) {
			return mcp.NewToolResultError(err.Error())
		}
	}

	if errors.Is(err, context.DeadlineExceeded) {
		slog.WarnContext(ctx, "tool call timed out", "tool", tool)

		return mcp.NewToolResultError("the call timed out; nothing further was attempted")
	}

	slog.ErrorContext(ctx, "tool call failed", "tool", tool, "err", err)

	return mcp.NewToolResultError(InternalErrorText)
}
