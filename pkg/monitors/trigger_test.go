package monitors

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/notify"
	"github.com/rthomazel/mcp/pkg/outbox"
)

// announcer records one event with the subject of its "subject" setting, "a" by default, then fails when it is told to.
type announcer struct {
	events outbox.Store
	fail   bool
}

func (announcer) Name() string { return "announcer" }

func (announcer) ValidateParams(params Params) error { return params.Unknown("subject") }

func (m announcer) Run(ctx context.Context, params Params) error {
	subject := "a"
	if value, ok := params["subject"].(string); ok {
		subject = value
	}

	if _, err := m.events.Record(ctx, outbox.Draft{Type: "notification.announcer", Subject: &subject}); err != nil {
		return err
	}

	if m.fail {
		return errors.New("instrument 3: cannot be valued")
	}

	return nil
}

func announcerTrigger(t *testing.T, file string, fail bool) (*Trigger, *fakeOutbox) {
	t.Helper()

	stored := &fakeOutbox{}
	list := []Monitor{announcer{events: NewCapturingEvents(stored), fail: fail}}

	path := filepath.Join(t.TempDir(), "monitors.yml")
	require.NoError(t, os.WriteFile(path, []byte(file), 0o600))

	return NewTrigger(list, NewConfigLoader(path, list)), stored
}

const enabledAnnouncer = "version: 1\nmonitors:\n  announcer:\n"

func TestTriggerDryRunListsTheEventsAndStoresNothing(t *testing.T) {
	trigger, stored := announcerTrigger(t, enabledAnnouncer, false)

	for range 2 {
		run, err := trigger.Run(context.Background(), "announcer", nil, true)
		require.NoError(t, err)
		require.Equal(t, "announcer", run.Monitor)
		require.True(t, run.DryRun)
		require.Equal(t, SettingsConfigured, run.Settings)
		require.Empty(t, run.Failure)
		require.Len(t, run.Events, 1)
		require.Equal(t, 1, run.NewEvents())
		require.Empty(t, stored.recorded)
	}
}

func TestTriggerRealRunRecordsOnceAndADryRunThenSeesIt(t *testing.T) {
	trigger, stored := announcerTrigger(t, enabledAnnouncer, false)

	run, err := trigger.Run(context.Background(), "announcer", nil, false)
	require.NoError(t, err)
	require.Equal(t, 1, run.NewEvents())
	require.Len(t, stored.recorded, 1)

	for _, dryRun := range []bool{false, true} {
		run, err = trigger.Run(context.Background(), "announcer", nil, dryRun)
		require.NoError(t, err)
		require.Len(t, run.Events, 1)
		require.Zero(t, run.NewEvents())
		require.Len(t, stored.recorded, 1)
	}
}

func TestTriggerGivenSettingsReplaceTheEntry(t *testing.T) {
	trigger, stored := announcerTrigger(t, enabledAnnouncer, false)

	run, err := trigger.Run(context.Background(), "announcer", Params{"subject": "b"}, true)
	require.NoError(t, err)
	require.Equal(t, SettingsGiven, run.Settings)
	require.Equal(t, "b", *run.Events[0].Subject)
	require.Empty(t, stored.recorded)

	run, err = trigger.Run(context.Background(), "announcer", Params{}, true)
	require.NoError(t, err)
	require.Equal(t, SettingsGiven, run.Settings)
	require.Equal(t, "a", *run.Events[0].Subject)
}

func TestTriggerDryRunsAMonitorWithoutAnEnabledEntryButRefusesARealRun(t *testing.T) {
	for name, file := range map[string]string{
		"no entry": "version: 1\n",
		"disabled": "version: 1\nmonitors:\n  announcer:\n    disabled: true\n",
	} {
		trigger, stored := announcerTrigger(t, file, false)

		run, err := trigger.Run(context.Background(), "announcer", nil, true)
		require.NoError(t, err, name)
		require.Len(t, run.Events, 1, name)

		_, err = trigger.Run(context.Background(), "announcer", nil, false)
		require.ErrorIs(t, err, apperr.ErrInvalidInput, name)
		require.Empty(t, stored.recorded, name)
	}

	trigger, _ := announcerTrigger(t, "version: 1\n", false)
	run, err := trigger.Run(context.Background(), "announcer", nil, true)
	require.NoError(t, err)
	require.Equal(t, SettingsDefault, run.Settings)
}

func TestTriggerRefusesWhatTheCallerGotWrong(t *testing.T) {
	trigger, _ := announcerTrigger(t, enabledAnnouncer, false)

	_, err := trigger.Run(context.Background(), "no.such", nil, true)
	require.ErrorIs(t, err, apperr.ErrInvalidInput)
	require.ErrorContains(t, err, "announcer")

	_, err = trigger.Run(context.Background(), "announcer", Params{"nope": 1}, true)
	require.ErrorIs(t, err, apperr.ErrInvalidInput)
	require.Equal(t, []string{"announcer"}, trigger.Names())
}

func TestTriggerReportsAMonitorFailureWithTheEventsListedUntilThen(t *testing.T) {
	trigger, stored := announcerTrigger(t, enabledAnnouncer, true)

	run, err := trigger.Run(context.Background(), "announcer", nil, true)
	require.NoError(t, err)
	require.Equal(t, "instrument 3: cannot be valued", run.Failure)
	require.Len(t, run.Events, 1)
	require.Empty(t, stored.recorded)
}

// shout renders an event as its subject in capitals, or fails when told to.
type shout struct{ err error }

func (r shout) RenderPlainText(_ context.Context, event outbox.Event) (string, error) {
	if r.err != nil {
		return "", r.err
	}

	return strings.ToUpper(*event.Subject), nil
}

func renderedTrigger(t *testing.T, renderers map[string]map[string]notify.Renderer) (*Trigger, *fakeOutbox) {
	t.Helper()

	stored := &fakeOutbox{}
	list := []Monitor{announcer{events: NewCapturingEvents(stored)}}

	path := filepath.Join(t.TempDir(), "monitors.yml")
	require.NoError(t, os.WriteFile(path, []byte(enabledAnnouncer), 0o600))

	return NewTrigger(list, NewConfigLoader(path, list), WithRenderers(renderers)), stored
}

func TestTriggerGivesEachEventItsMessageInADryRunAndARealRun(t *testing.T) {
	trigger, stored := renderedTrigger(t, map[string]map[string]notify.Renderer{
		"notification.announcer": {notify.DefaultFormat: shout{}},
	})

	for _, dryRun := range []bool{true, false} {
		run, err := trigger.Run(context.Background(), "announcer", Params{"subject": "bc"}, dryRun)
		require.NoError(t, err)
		require.Len(t, run.Events, 1)
		require.Equal(t, "BC", run.Events[0].Message)
		require.Empty(t, run.Events[0].MessageFailure)

		if dryRun {
			require.Empty(t, stored.recorded)
		}
	}
}

func TestTriggerLeavesAnEventWithoutARendererAndReportsAFailingOne(t *testing.T) {
	trigger, _ := renderedTrigger(t, nil)

	run, err := trigger.Run(context.Background(), "announcer", nil, true)
	require.NoError(t, err)
	require.Empty(t, run.Events[0].Message)
	require.Empty(t, run.Events[0].MessageFailure)

	trigger, _ = renderedTrigger(t, map[string]map[string]notify.Renderer{
		"notification.announcer": {notify.DefaultFormat: shout{err: errors.New("decoding data: bad")}},
	})

	run, err = trigger.Run(context.Background(), "announcer", nil, true)
	require.NoError(t, err)
	require.Empty(t, run.Failure)
	require.Empty(t, run.Events[0].Message)
	require.Equal(t, "decoding data: bad", run.Events[0].MessageFailure)
}
