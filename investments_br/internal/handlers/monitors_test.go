package handlers

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/monitors"
)

// fakeMonitors serves a canned run and records the arguments of the call.
type fakeMonitors struct {
	run domain.MonitorRun
	err error

	name   string
	given  monitors.Params
	dryRun bool
	called int
}

func (f *fakeMonitors) Names() []string { return []string{"holding.maturity", "report.stale"} }

func (f *fakeMonitors) Run(_ context.Context, name string, given monitors.Params, dryRun bool) (domain.MonitorRun, error) {
	f.called++
	f.name, f.given, f.dryRun = name, given, dryRun

	return f.run, f.err
}

func TestRunMonitorIsADryRunUnlessSwitchedOff(t *testing.T) {
	r := newRig(t)
	subject := "1@30"
	runner := &fakeMonitors{run: domain.MonitorRun{
		Monitor: "holding.maturity", DryRun: true, Settings: domain.SettingsConfigured,
		Events: []domain.RunEvent{
			{Type: domain.Events.HoldingMaturity, Subject: &subject, Data: json.RawMessage(`{"step":30}`), New: true},
			{Type: domain.Events.HoldingMaturity, Data: json.RawMessage(`{}`)},
		},
	}}
	r.jobs.Monitors = runner

	_, view := call(t, r.HandleRunMonitor, map[string]any{"monitor": "holding.maturity"})
	require.Equal(t, "holding.maturity", runner.name)
	require.True(t, runner.dryRun)
	require.Nil(t, runner.given)
	require.Equal(t, "holding.maturity", view["monitor"])
	require.Equal(t, true, view["dry_run"])
	require.Equal(t, "configured", view["settings"])
	require.EqualValues(t, 1, view["new_events"])
	require.Nil(t, view["error"])

	events := view["events"].([]any)
	require.Len(t, events, 2)
	require.Equal(t, map[string]any{"type": "notification.holding.maturity", "subject": "1@30", "data": map[string]any{"step": float64(30)}, "new": true}, events[0])
	require.Nil(t, events[1].(map[string]any)["subject"])

	call(t, r.HandleRunMonitor, map[string]any{"monitor": "holding.maturity", "dry_run": false})
	require.False(t, runner.dryRun)
}

func TestRunMonitorPassesTheGivenSettingsAndAnEmptyListIsNotNull(t *testing.T) {
	r := newRig(t)
	runner := &fakeMonitors{run: domain.MonitorRun{Monitor: "report.stale", DryRun: true, Settings: domain.SettingsGiven}}
	r.jobs.Monitors = runner

	_, view := call(t, r.HandleRunMonitor, map[string]any{"monitor": "report.stale", "params": map[string]any{"days": 3}})
	require.Equal(t, monitors.Params{"days": 3}, runner.given)
	require.Equal(t, []any{}, view["events"])

	call(t, r.HandleRunMonitor, map[string]any{"monitor": "report.stale", "params": map[string]any{}})
	require.NotNil(t, runner.given)
	require.Empty(t, runner.given)
}

func TestRunMonitorShowsTheFailureOfTheMonitorBesideItsEvents(t *testing.T) {
	r := newRig(t)
	r.jobs.Monitors = &fakeMonitors{run: domain.MonitorRun{
		Monitor: "holding.maturity", DryRun: true, Failure: "instrument 3: cannot be valued",
		Events: []domain.RunEvent{{Type: domain.Events.HoldingMaturity, New: true}},
	}}

	result, view := call(t, r.HandleRunMonitor, map[string]any{"monitor": "holding.maturity"})
	require.False(t, result.IsError)
	require.Equal(t, "instrument 3: cannot be valued", view["error"])
	require.Len(t, view["events"], 1)
}

func TestRunMonitorRefusesTheCallersMistakes(t *testing.T) {
	r := newRig(t)
	runner := &fakeMonitors{}
	r.jobs.Monitors = runner

	result, _ := call(t, r.HandleRunMonitor, map[string]any{})
	require.Contains(t, errorText(t, result), "monitor")

	result, _ = call(t, r.HandleRunMonitor, map[string]any{"monitor": "report.stale", "params": "days"})
	require.Contains(t, errorText(t, result), "params")
	require.Zero(t, runner.called)

	runner.err = domain.ErrInvalidInput
	result, _ = call(t, r.HandleRunMonitor, map[string]any{"monitor": "nope"})
	require.True(t, result.IsError)
	require.Contains(t, errorText(t, result), "invalid input")
}

func TestRunMonitorIsRegisteredOnlyWithAMonitorRunner(t *testing.T) {
	r := newRig(t)

	without := server.NewMCPServer("test", "1")
	r.Register(without)
	require.NotContains(t, without.ListTools(), "run_monitor")

	r.jobs.Monitors = &fakeMonitors{}
	with := server.NewMCPServer("test", "1")
	r.Register(with)

	tool := with.ListTools()["run_monitor"]
	require.NotNil(t, tool)
	require.Equal(t, []string{"holding.maturity", "report.stale"}, tool.Tool.InputSchema.Properties["monitor"].(map[string]any)["enum"])
	require.Equal(t, true, tool.Tool.InputSchema.Properties["dry_run"].(map[string]any)["default"])
	require.Equal(t, []string{"monitor"}, tool.Tool.InputSchema.Required)
}
