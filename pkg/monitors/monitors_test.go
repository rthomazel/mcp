package monitors

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/scheduler"
)

// stubMonitor counts its runs and keeps the params it was given.
type stubMonitor struct {
	runs   int
	params Params
}

func (m *stubMonitor) Name() string                  { return "stub.monitor" }
func (m *stubMonitor) ValidateParams(_ Params) error { return nil }
func (m *stubMonitor) Run(_ context.Context, params Params) error {
	m.runs++
	m.params = params

	return nil
}

func writeMonitorsFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "monitors.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}

func TestTaskIsScheduledAtTheMonitorTime(t *testing.T) {
	monitor := &stubMonitor{}
	task := Task(monitor, scheduler.ClockTime{Hour: 8}, time.Minute, NewConfigLoader("", []Monitor{monitor}))

	assert.Equal(t, []scheduler.ClockTime{{Hour: 8}}, task.At)
	assert.Equal(t, time.Minute, task.Timeout)
	assert.Contains(t, task.Name, "stub.monitor")
}

func TestTaskRunsTheMonitorOnlyWhenEnabled(t *testing.T) {
	for name, tc := range map[string]struct {
		file string
		runs int
	}{
		"no file":        {file: "", runs: 0},
		"no entry":       {file: "version: 1\nmonitors: {}", runs: 0},
		"disabled":       {file: "version: 1\nmonitors:\n  stub.monitor:\n    disabled: true", runs: 0},
		"empty entry":    {file: "version: 1\nmonitors:\n  stub.monitor:", runs: 1},
		"enabled":        {file: "version: 1\nmonitors:\n  stub.monitor:\n    disabled: false", runs: 1},
		"enabled, plain": {file: "version: 1\nmonitors:\n  stub.monitor: {}", runs: 1},
	} {
		monitor := &stubMonitor{}
		path := ""

		if tc.file != "" {
			path = writeMonitorsFile(t, tc.file)
		}

		task := Task(monitor, scheduler.ClockTime{Hour: 8}, time.Minute, NewConfigLoader(path, []Monitor{monitor}))

		require.NoError(t, task.Run(context.Background()), name)
		assert.Equal(t, tc.runs, monitor.runs, name)
	}
}

func TestTaskPassesTheEntrySettings(t *testing.T) {
	monitor := &stubMonitor{}
	path := writeMonitorsFile(t, "version: 1\nmonitors:\n  stub.monitor:\n    disabled: false\n    increment_pct: \"3\"\n    count: 5")
	task := Task(monitor, scheduler.ClockTime{Hour: 8}, time.Minute, NewConfigLoader(path, []Monitor{monitor}))

	require.NoError(t, task.Run(context.Background()))
	assert.Equal(t, Params{"increment_pct": "3", "count": 5}, monitor.params)
}

func TestTaskReenablingKeepsTheSettings(t *testing.T) {
	monitor := &stubMonitor{}
	path := writeMonitorsFile(t, "version: 1\nmonitors:\n  stub.monitor:\n    disabled: true\n    increment_pct: \"3\"")
	task := Task(monitor, scheduler.ClockTime{Hour: 8}, time.Minute, NewConfigLoader(path, []Monitor{monitor}))

	require.NoError(t, task.Run(context.Background()))
	assert.Zero(t, monitor.runs)

	require.NoError(t, os.WriteFile(path, []byte("version: 1\nmonitors:\n  stub.monitor:\n    increment_pct: \"3\""), 0o600))
	require.NoError(t, task.Run(context.Background()))
	assert.Equal(t, 1, monitor.runs)
	assert.Equal(t, Params{"increment_pct": "3"}, monitor.params)
}

func TestTaskFailsOnAnInvalidFileWithoutAnEarlierValidOne(t *testing.T) {
	monitor := &stubMonitor{}
	path := writeMonitorsFile(t, "version: 9")
	task := Task(monitor, scheduler.ClockTime{Hour: 8}, time.Minute, NewConfigLoader(path, []Monitor{monitor}))

	assert.Error(t, task.Run(context.Background()))
	assert.Zero(t, monitor.runs)
}

func TestTaskKeepsTheLastValidFileWhenAnEditBreaksIt(t *testing.T) {
	monitor := &stubMonitor{}
	path := writeMonitorsFile(t, "version: 1\nmonitors:\n  stub.monitor: {}")
	task := Task(monitor, scheduler.ClockTime{Hour: 8}, time.Minute, NewConfigLoader(path, []Monitor{monitor}))

	require.NoError(t, task.Run(context.Background()))
	require.NoError(t, os.WriteFile(path, []byte("version: 1\nmonitors:\n  stub.monitor: {}\n  nope: {}"), 0o600))
	require.NoError(t, task.Run(context.Background()))
	assert.Equal(t, 2, monitor.runs)
}

func TestConfigKeepsStructuredSettings(t *testing.T) {
	stub := &stubMonitor{}
	path := writeMonitorsFile(t, "version: 1\nmonitors:\n  stub.monitor:\n    window: 5d\n    instruments: [qqq]\n    groups:\n      - name: a")

	cfg, err := NewConfigLoader(path, []Monitor{stub}).Current()

	require.NoError(t, err)
	assert.Equal(t, Params{
		"window": "5d", "instruments": []any{"qqq"},
		"groups": []any{map[string]any{"name": "a"}},
	}, cfg.Monitors["stub.monitor"].Params)
}

// strictMonitor accepts only a positive-looking amount setting, like a real monitor validating its settings.
type strictMonitor struct{ stubMonitor }

func (m *strictMonitor) Name() string { return "strict.monitor" }

func (m *strictMonitor) ValidateParams(params Params) error {
	if err := params.Unknown("amount"); err != nil {
		return err
	}

	if _, ok, err := params.Decimal("amount"); err != nil || !ok {
		return errors.Join(err, errors.New("amount is required"))
	}

	return nil
}

func TestConfigRejects(t *testing.T) {
	monitors := []Monitor{&stubMonitor{}, &strictMonitor{}}

	for name, content := range map[string]string{
		"wrong version":         "version: 2\nmonitors: {}",
		"missing version":       "monitors: {}",
		"unknown top-level":     "version: 1\nmonitor: {}",
		"unknown monitor":       "version: 1\nmonitors:\n  nope: {}",
		"unknown, disabled":     "version: 1\nmonitors:\n  nope:\n    disabled: true",
		"disabled not boolean":  "version: 1\nmonitors:\n  stub.monitor:\n    disabled: yes please",
		"disabled misspelled":   "version: 1\nmonitors:\n  stub.monitor:\n    disabled: 1",
		"repeated key":          "version: 1\nmonitors:\n  stub.monitor: {}\n  stub.monitor: {}",
		"disabled quoted":       "version: 1\nmonitors:\n  stub.monitor:\n    disabled: \"true\"",
		"missing amount":        "version: 1\nmonitors:\n  strict.monitor: {}",
		"amount not number":     "version: 1\nmonitors:\n  strict.monitor:\n    amount: three",
		"invalid when disabled": "version: 1\nmonitors:\n  strict.monitor:\n    disabled: true\n    amount: nope",
		"unknown setting":       "version: 1\nmonitors:\n  strict.monitor:\n    amount: \"3\"\n    other: \"1\"",
	} {
		_, err := NewConfigLoader(writeMonitorsFile(t, content), monitors).Current()
		assert.Error(t, err, name)
	}
}
