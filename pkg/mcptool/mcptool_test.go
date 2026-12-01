package mcptool

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/outbox"
)

func request(arguments map[string]any) mcp.CallToolRequest {
	var req mcp.CallToolRequest

	req.Params.Arguments = arguments

	return req
}

func TestRequireString(t *testing.T) {
	value, err := RequireString(request(map[string]any{"a": " x "}), "a")
	require.NoError(t, err)
	assert.Equal(t, "x", value)

	_, err = RequireString(request(map[string]any{"a": " "}), "a")
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)

	_, err = RequireString(request(nil), "a")
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
}

func TestParseDate(t *testing.T) {
	date, err := ParseDate("from", " 2026-11-03 ")
	require.NoError(t, err)
	assert.Equal(t, "2026-11-03", date.Format(DateFormat))

	date, err = ParseDate("from", "")
	require.NoError(t, err)
	assert.Nil(t, date)

	_, err = ParseDate("from", "11/03/2026")
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)

	_, err = RequireDate(request(nil), "from")
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)

	optional, err := OptionalDate(request(map[string]any{"from": "2026-01-02"}), "from")
	require.NoError(t, err)
	assert.Equal(t, "2026-01-02", optional.Format(DateFormat))
}

func TestParseTimestamp(t *testing.T) {
	parsed, err := ParseTimestamp("at", "2026-01-02T03:04:05Z")
	require.NoError(t, err)
	assert.Equal(t, 2026, parsed.Year())

	_, err = ParseTimestamp("at", "yesterday")
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
}

func text(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()

	require.True(t, result.IsError)

	content, ok := result.Content[0].(mcp.TextContent)
	require.True(t, ok)

	return content.Text
}

func TestFailure(t *testing.T) {
	ctx := context.Background()
	custom := errors.New("custom")

	assert.Contains(t, text(t, Failure(ctx, "t", fmt.Errorf("%w: bad", apperr.ErrInvalidInput))), "bad")
	assert.Contains(t, text(t, Failure(ctx, "t", outbox.ErrEventNotFound)), "event not found")
	assert.Contains(t, text(t, Failure(ctx, "t", fmt.Errorf("wrapped: %w", custom), func(err error) bool { return errors.Is(err, custom) })), "custom")
	assert.Contains(t, text(t, Failure(ctx, "t", context.DeadlineExceeded)), "timed out")
	assert.Equal(t, InternalErrorText, text(t, Failure(ctx, "t", errors.New("postgres://user:secret@host"))))
}

func TestJSONResult(t *testing.T) {
	result, err := JSONResult(map[string]int{"a": 1})
	require.NoError(t, err)
	assert.False(t, result.IsError)

	result, err = JSONResult(make(chan int))
	require.NoError(t, err)
	assert.Equal(t, InternalErrorText, text(t, result))
}
