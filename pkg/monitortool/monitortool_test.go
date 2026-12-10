package monitortool

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/monitors"
)

// fakeRunner serves a canned run and records the arguments of the call.
type fakeRunner struct {
	run monitors.RunResult
	err error

	name   string
	given  monitors.Params
	dryRun bool
	called int
}

func (f *fakeRunner) Names() []string { return []string{"holding.maturity", "report.stale"} }

func (f *fakeRunner) Run(_ context.Context, name string, given monitors.Params, dryRun bool) (monitors.RunResult, error) {
	f.called++
	f.name, f.given, f.dryRun = name, given, dryRun

	return f.run, f.err
}

func call(t *testing.T, runner Runner, args map[string]any) (*mcp.CallToolResult, map[string]any) {
	t.Helper()

	req := mcp.CallToolRequest{}
	req.Params.Arguments = args

	result, err := Handler(runner, time.Minute)(context.Background(), req)
	require.NoError(t, err)

	var view map[string]any

	if !result.IsError {
		require.NoError(t, json.Unmarshal([]byte(result.Content[0].(mcp.TextContent).Text), &view))
	}

	return result, view
}

func errorText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	require.True(t, result.IsError)

	return result.Content[0].(mcp.TextContent).Text
}

func TestHandlerIsADryRunUnlessSwitchedOff(t *testing.T) {
	subject := "1@30"
	runner := &fakeRunner{run: monitors.RunResult{
		Monitor: "holding.maturity", DryRun: true, Settings: monitors.SettingsConfigured,
		Events: []monitors.RunEvent{
			{Type: "notification.holding.maturity", Subject: &subject, Data: json.RawMessage(`{"step":30}`), New: true},
			{Type: "notification.holding.maturity", Data: json.RawMessage(`{}`)},
		},
	}}

	_, view := call(t, runner, map[string]any{"monitor": "holding.maturity"})
	require.Equal(t, "holding.maturity", runner.name)
	require.True(t, runner.dryRun)
	require.Nil(t, runner.given)
	require.Equal(t, "configured", view["settings"])
	require.EqualValues(t, 1, view["new_events"])
	require.Nil(t, view["error"])

	events := view["events"].([]any)
	require.Len(t, events, 2)
	require.Equal(t, map[string]any{"type": "notification.holding.maturity", "subject": "1@30", "data": map[string]any{"step": float64(30)}, "new": true}, events[0])
	require.Nil(t, events[1].(map[string]any)["subject"])

	call(t, runner, map[string]any{"monitor": "holding.maturity", "dry_run": false})
	require.False(t, runner.dryRun)
}

func TestHandlerPassesTheGivenSettingsAndAnEmptyListIsNotNull(t *testing.T) {
	runner := &fakeRunner{run: monitors.RunResult{Monitor: "report.stale", DryRun: true, Settings: monitors.SettingsGiven}}

	_, view := call(t, runner, map[string]any{"monitor": "report.stale", "params": map[string]any{"days": 3}})
	require.Equal(t, monitors.Params{"days": 3}, runner.given)
	require.Equal(t, []any{}, view["events"])

	call(t, runner, map[string]any{"monitor": "report.stale", "params": map[string]any{}})
	require.NotNil(t, runner.given)
	require.Empty(t, runner.given)
}

func TestHandlerShowsTheFailureOfTheMonitorBesideItsEvents(t *testing.T) {
	runner := &fakeRunner{run: monitors.RunResult{
		Monitor: "holding.maturity", DryRun: true, Failure: "instrument 3: cannot be valued",
		Events: []monitors.RunEvent{{Type: "notification.holding.maturity", New: true}},
	}}

	result, view := call(t, runner, map[string]any{"monitor": "holding.maturity"})
	require.False(t, result.IsError)
	require.Equal(t, "instrument 3: cannot be valued", view["error"])
	require.Len(t, view["events"], 1)
}

func TestHandlerRefusesTheCallersMistakes(t *testing.T) {
	runner := &fakeRunner{}

	result, _ := call(t, runner, map[string]any{})
	require.Contains(t, errorText(t, result), "monitor")

	result, _ = call(t, runner, map[string]any{"monitor": "report.stale", "params": "days"})
	require.Contains(t, errorText(t, result), "params")
	require.Zero(t, runner.called)

	runner.err = apperr.ErrInvalidInput
	result, _ = call(t, runner, map[string]any{"monitor": "nope"})
	require.Contains(t, errorText(t, result), "invalid input")
}

func TestToolIsADryRunByDefaultWithAnEnumOfTheMonitors(t *testing.T) {
	tool := Tool([]string{"holding.maturity", "report.stale"})

	require.Equal(t, "run_monitor", tool.Name)
	require.Equal(t, []string{"holding.maturity", "report.stale"}, tool.InputSchema.Properties["monitor"].(map[string]any)["enum"])
	require.Equal(t, true, tool.InputSchema.Properties["dry_run"].(map[string]any)["default"])
	require.Equal(t, []string{"monitor"}, tool.InputSchema.Required)
	require.False(t, *tool.Annotations.ReadOnlyHint)
	require.False(t, *tool.Annotations.DestructiveHint)
	require.True(t, *tool.Annotations.IdempotentHint)
}

func TestHandlerShowsTheMessageOfAnEventOrWhyThereIsNone(t *testing.T) {
	runner := &fakeRunner{run: monitors.RunResult{
		Monitor: "holding.maturity", DryRun: true,
		Events: []monitors.RunEvent{
			{Type: "notification.a", Message: "Maturity in 30 days"},
			{Type: "notification.b", MessageFailure: "decoding data: bad"},
			{Type: "notification.c"},
		},
	}}

	_, view := call(t, runner, map[string]any{"monitor": "holding.maturity"})
	events := view["events"].([]any)

	require.Equal(t, "Maturity in 30 days", events[0].(map[string]any)["message"])
	require.Nil(t, events[0].(map[string]any)["message_error"])
	require.Nil(t, events[1].(map[string]any)["message"])
	require.Equal(t, "decoding data: bad", events[1].(map[string]any)["message_error"])
	require.Nil(t, events[2].(map[string]any)["message"])
	require.Nil(t, events[2].(map[string]any)["message_error"])
}
