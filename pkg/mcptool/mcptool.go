package mcptool

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/outbox"
)

// DateFormat is the layout of the dates tools take and return.
const DateFormat = "2006-01-02"

// InternalErrorText is what a caller sees for a failure that is not theirs.
const InternalErrorText = "internal error, see the server logs"

// IsCallerError reports the errors every server shows to the caller as they
// are: invalid input and the outbox errors.
func IsCallerError(err error) bool {
	return errors.Is(err, apperr.ErrInvalidInput) || errors.Is(err, outbox.ErrEventNotFound) || errors.Is(err, outbox.ErrEventNotRemovable)
}

// JSONResult renders value as indented JSON text.
func JSONResult(value any) (*mcp.CallToolResult, error) {
	text, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		slog.Error("marshalling tool result failed", "err", err)

		return mcp.NewToolResultError(InternalErrorText), nil
	}

	return mcp.NewToolResultText(string(text)), nil
}

// RequireString reads a required, non-blank string parameter.
func RequireString(req mcp.CallToolRequest, name string) (string, error) {
	value := strings.TrimSpace(req.GetString(name, ""))
	if value == "" {
		return "", fmt.Errorf("%w: missing required parameter: %s", apperr.ErrInvalidInput, name)
	}

	return value, nil
}

// ParseDate parses an optional YYYY-MM-DD value; empty is nil.
func ParseDate(name, value string) (*decimal.Date, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil //nolint:nilnil // nil means absent
	}

	parsed, err := time.Parse(DateFormat, value)
	if err != nil {
		return nil, fmt.Errorf("%w: %s must be YYYY-MM-DD, got %q", apperr.ErrInvalidInput, name, value)
	}

	return &parsed, nil
}

// RequireDate reads a required YYYY-MM-DD parameter.
func RequireDate(req mcp.CallToolRequest, name string) (decimal.Date, error) {
	value, err := RequireString(req, name)
	if err != nil {
		return decimal.Date{}, err
	}

	date, err := ParseDate(name, value)
	if err != nil {
		return decimal.Date{}, err
	}

	return *date, nil
}

// OptionalDate reads an optional YYYY-MM-DD parameter.
func OptionalDate(req mcp.CallToolRequest, name string) (*decimal.Date, error) {
	return ParseDate(name, req.GetString(name, ""))
}

// ParseTimestamp parses a required RFC 3339 value.
func ParseTimestamp(name, value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %s must be RFC 3339, got %q", apperr.ErrInvalidInput, name, value)
	}

	return parsed, nil
}
