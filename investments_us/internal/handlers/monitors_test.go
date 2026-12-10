package handlers

import (
	"context"
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/monitors"
)

// fakeMonitors serves a canned run and records the arguments of the call.
type fakeMonitors struct {
	run    monitors.RunResult
	dryRun bool
	called int
}

func (f *fakeMonitors) Names() []string { return []string{"portfolio.ath", "portfolio.drawdown"} }

func (f *fakeMonitors) Run(_ context.Context, _ string, _ monitors.Params, dryRun bool) (monitors.RunResult, error) {
	f.called++
	f.dryRun = dryRun

	return f.run, nil
}

func TestRunMonitorIsRegisteredOnlyWithARunner(t *testing.T) {
	handler := newHandler(&fakeStore{}, &fakeProvider{})

	without := server.NewMCPServer("test", "0")
	handler.Register(without)
	assert.NotContains(t, without.ListTools(), "run_monitor")

	runner := &fakeMonitors{run: monitors.RunResult{Monitor: "portfolio.ath", DryRun: true, Settings: monitors.SettingsDefault}}
	handler.SetMonitorRunner(runner)

	with := server.NewMCPServer("test", "0")
	handler.Register(with)

	tool := with.ListTools()["run_monitor"]
	require.NotNil(t, tool)
	assert.Equal(t, []string{"portfolio.ath", "portfolio.drawdown"}, tool.Tool.InputSchema.Properties["monitor"].(map[string]any)["enum"])
	assert.Equal(t, true, tool.Tool.InputSchema.Properties["dry_run"].(map[string]any)["default"])

	result, err := tool.Handler(context.Background(), request(map[string]any{"monitor": "portfolio.ath"}))
	body := decode(t, result, err)
	assert.Equal(t, "default", body.(map[string]any)["settings"])
	assert.Equal(t, 1, runner.called)
	assert.True(t, runner.dryRun)
}
