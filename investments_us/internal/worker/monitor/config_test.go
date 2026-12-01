package monitor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeMonitorsFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "monitors.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}

func TestConfigRejects(t *testing.T) {
	monitors := []Monitor{newMonitor(&fakeStore{}), NewPortfolioDrawdown(&fakeStore{}, &fakeStore{})}

	for name, content := range map[string]string{
		"wrong version":         "version: 2\nmonitors: {}",
		"missing version":       "monitors: {}",
		"unknown top-level":     "version: 1\nmonitor: {}",
		"unknown monitor":       "version: 1\nmonitors:\n  nope: {}",
		"unknown, disabled":     "version: 1\nmonitors:\n  nope:\n    disabled: true",
		"disabled not boolean":  "version: 1\nmonitors:\n  snapshot.incomplete:\n    disabled: yes please",
		"disabled misspelled":   "version: 1\nmonitors:\n  snapshot.incomplete:\n    disabled: 1",
		"repeated key":          "version: 1\nmonitors:\n  snapshot.incomplete: {}\n  snapshot.incomplete: {}",
		"disabled quoted":       "version: 1\nmonitors:\n  snapshot.incomplete:\n    disabled: \"true\"",
		"nested setting":        "version: 1\nmonitors:\n  portfolio.drawdown:\n    increment_pct: [3]",
		"settings it rejects":   "version: 1\nmonitors:\n  snapshot.incomplete:\n    extra: \"1\"",
		"missing increment":     "version: 1\nmonitors:\n  portfolio.drawdown: {}",
		"zero increment":        "version: 1\nmonitors:\n  portfolio.drawdown:\n    increment_pct: \"0\"",
		"negative increment":    "version: 1\nmonitors:\n  portfolio.drawdown:\n    increment_pct: \"-3\"",
		"increment not number":  "version: 1\nmonitors:\n  portfolio.drawdown:\n    increment_pct: three",
		"invalid when disabled": "version: 1\nmonitors:\n  portfolio.drawdown:\n    disabled: true\n    increment_pct: \"0\"",
		"unknown setting":       "version: 1\nmonitors:\n  portfolio.drawdown:\n    increment_pct: \"3\"\n    other: \"1\"",
	} {
		_, err := NewConfigLoader(writeMonitorsFile(t, content), monitors).Current()
		assert.Error(t, err, name)
	}
}

func TestConfigAcceptsAValidFile(t *testing.T) {
	monitors := []Monitor{newMonitor(&fakeStore{}), NewPortfolioDrawdown(&fakeStore{}, &fakeStore{})}
	path := writeMonitorsFile(t, `
version: 1
monitors:
  snapshot.incomplete:
  portfolio.drawdown:
    disabled: true
    increment_pct: "3"
`)

	cfg, err := NewConfigLoader(path, monitors).Current()

	require.NoError(t, err)
	assert.Equal(t, map[string]Entry{
		"snapshot.incomplete": {},
		"portfolio.drawdown":  {Disabled: true, Params: Params{"increment_pct": "3"}},
	}, cfg.Monitors)
}
