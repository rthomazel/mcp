package monitor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
	"github.com/rthomazel/mcp/pkg/monitors"
)

// source is the fake outbox with the existence check of the real one: an event exists once it was recorded for real.
type source struct{ *fakeStore }

func (s source) Recorded(_ context.Context, eventType, subject string) (bool, error) {
	for _, draft := range s.recorded {
		if draft.Type == eventType && *draft.Subject == subject {
			return true, nil
		}
	}

	return false, nil
}

// athTrigger builds a trigger over the portfolio ATH monitor with a new high on 2026-11-20 and the monitors file of the text.
func athTrigger(t *testing.T, file string) (*Trigger, *fakeStore) {
	t.Helper()

	store := &fakeStore{created: true, high: newHigh(day(11, 20))}
	list := []Monitor{NewPortfolioATH(store, NewCapturingEvents(source{store}))}

	path := filepath.Join(t.TempDir(), "monitors.yml")
	require.NoError(t, os.WriteFile(path, []byte(file), 0o600))

	return NewTrigger(list, NewConfigLoader(path, list)), store
}

const enabledATH = "version: 1\nmonitors:\n  portfolio.ath:\n"

func TestTriggerDryRunListsTheHighAndStoresNothing(t *testing.T) {
	trigger, store := athTrigger(t, enabledATH)

	for range 2 {
		run, err := trigger.Run(context.Background(), "portfolio.ath", nil, true)
		require.NoError(t, err)

		assert.True(t, run.DryRun)
		assert.Equal(t, monitors.SettingsConfigured, run.Settings)
		assert.Empty(t, run.Failure)
		require.Len(t, run.Events, 1)
		assert.Equal(t, domain.Events.PortfolioATH, run.Events[0].Type)
		assert.Equal(t, "2026-11-20", *run.Events[0].Subject)
		assert.True(t, run.Events[0].New)
		assert.Empty(t, store.recorded)
	}
}

func TestTriggerRealRunRecordsTheHigh(t *testing.T) {
	trigger, store := athTrigger(t, enabledATH)

	run, err := trigger.Run(context.Background(), "portfolio.ath", nil, false)
	require.NoError(t, err)
	assert.False(t, run.DryRun)
	assert.Equal(t, 1, run.NewEvents())
	require.Len(t, store.recorded, 1)

	// a dry run now sees the stored event
	run, err = trigger.Run(context.Background(), "portfolio.ath", nil, true)
	require.NoError(t, err)
	require.Len(t, run.Events, 1)
	assert.False(t, run.Events[0].New)
	assert.Len(t, store.recorded, 1)
}

func TestTriggerRefusesARealRunWithoutAnEnabledEntryButDryRunsIt(t *testing.T) {
	trigger, store := athTrigger(t, "version: 1\n")

	run, err := trigger.Run(context.Background(), "portfolio.ath", nil, true)
	require.NoError(t, err)
	assert.Equal(t, monitors.SettingsDefault, run.Settings)
	assert.Len(t, run.Events, 1)

	_, err = trigger.Run(context.Background(), "portfolio.ath", nil, false)
	require.ErrorIs(t, err, domain.ErrInvalidInput)
	assert.Empty(t, store.recorded)
}

func TestTriggerRefusesAnUnknownMonitorAndSettings(t *testing.T) {
	trigger, _ := athTrigger(t, enabledATH)

	_, err := trigger.Run(context.Background(), "no.such", nil, true)
	require.ErrorIs(t, err, domain.ErrInvalidInput)
	require.ErrorContains(t, err, "portfolio.ath")

	_, err = trigger.Run(context.Background(), "portfolio.ath", Params{"nope": 1}, true)
	require.ErrorIs(t, err, domain.ErrInvalidInput)
}
