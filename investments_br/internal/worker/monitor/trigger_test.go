package monitor

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

// source is the fake outbox with the existence check of the real one.
type source struct{ *events }

func (s source) Recorded(_ context.Context, eventType, subject string) (bool, error) {
	for _, draft := range s.recorded {
		if draft.Type == eventType && *draft.Subject == subject {
			return true, nil
		}
	}

	return false, nil
}

// maturityTrigger builds a trigger over the holding maturity monitor, a holding 17 days from maturity on 2026-12-03,
// a holding left with a cent past its maturity, and the monitors file of the text.
func maturityTrigger(t *testing.T, file string) (*Trigger, *events) {
	t.Helper()

	list := holdingInstruments{list: []domain.Instrument{
		{ID: 1, Name: "CDB A", Terms: &domain.AccrualTerms{MaturityDate: day("2026-12-20")}},
		{ID: 5, Name: "dust", Terms: &domain.AccrualTerms{MaturityDate: day("2025-12-05")}},
	}}
	valuations := holdingValuations{valuations: []domain.Valuation{
		held(1, domain.MethodAccrual),
		{InstrumentID: 5, Class: domain.ClassBankFixed, GrossValue: "0.01"},
	}}
	stored := &events{}
	wrapped := NewCapturingEvents(source{stored})

	return newTrigger(t, file, NewHoldingMaturity(valuations, list, wrapped, noFX{}, at("2026-12-03"))), stored
}

func newTrigger(t *testing.T, file string, monitors ...Monitor) *Trigger {
	t.Helper()

	path := filepath.Join(t.TempDir(), "monitors.yml")
	require.NoError(t, os.WriteFile(path, []byte(file), 0o600))

	return NewTrigger(monitors, NewConfigLoader(path, monitors))
}

const enabledMaturity = "version: 1\nmonitors:\n  holding.maturity:\n"

func TestTriggerDryRunListsTheEventsAndStoresNothing(t *testing.T) {
	trigger, stored := maturityTrigger(t, enabledMaturity)
	ctx := context.Background()

	for range 2 {
		run, err := trigger.Run(ctx, "holding.maturity", nil, true)
		require.NoError(t, err)

		// the dust holding, a cent past its maturity, is not held and is not announced
		require.Equal(t, "holding.maturity", run.Monitor)
		require.True(t, run.DryRun)
		require.Equal(t, domain.SettingsConfigured, run.Settings)
		require.Empty(t, run.Failure)
		require.Len(t, run.Events, 1)
		require.Equal(t, domain.Events.HoldingMaturity, run.Events[0].Type)
		require.Equal(t, "1@30", *run.Events[0].Subject)
		require.True(t, run.Events[0].New)
		require.Equal(t, 1, run.NewEvents())
		require.Empty(t, stored.recorded)
	}
}

func TestTriggerRealRunRecordsOnceAndADryRunThenSeesIt(t *testing.T) {
	trigger, stored := maturityTrigger(t, enabledMaturity)
	ctx := context.Background()

	run, err := trigger.Run(ctx, "holding.maturity", nil, false)
	require.NoError(t, err)
	require.False(t, run.DryRun)
	require.Equal(t, 1, run.NewEvents())
	require.Len(t, stored.recorded, 1)

	run, err = trigger.Run(ctx, "holding.maturity", nil, false)
	require.NoError(t, err)
	require.Len(t, run.Events, 1)
	require.False(t, run.Events[0].New)
	require.Zero(t, run.NewEvents())
	require.Len(t, stored.recorded, 1)

	run, err = trigger.Run(ctx, "holding.maturity", nil, true)
	require.NoError(t, err)
	require.Len(t, run.Events, 1)
	require.False(t, run.Events[0].New)
}

func TestTriggerGivenSettingsReplaceTheEntry(t *testing.T) {
	trigger, stored := maturityTrigger(t, enabledMaturity)

	run, err := trigger.Run(context.Background(), "holding.maturity", Params{"days": []any{float64(20)}}, true)
	require.NoError(t, err)
	require.Equal(t, domain.SettingsGiven, run.Settings)
	require.Len(t, run.Events, 1)
	require.Equal(t, "1@20", *run.Events[0].Subject)
	require.Empty(t, stored.recorded)

	// empty settings are given settings: the monitor's defaults, not the entry
	run, err = trigger.Run(context.Background(), "holding.maturity", Params{}, true)
	require.NoError(t, err)
	require.Equal(t, domain.SettingsGiven, run.Settings)
}

func TestTriggerDryRunsAMonitorWithoutAnEnabledEntryButRefusesARealRun(t *testing.T) {
	for name, file := range map[string]string{
		"no entry": "version: 1\n",
		"disabled": "version: 1\nmonitors:\n  holding.maturity:\n    disabled: true\n",
	} {
		trigger, stored := maturityTrigger(t, file)

		run, err := trigger.Run(context.Background(), "holding.maturity", nil, true)
		require.NoError(t, err, name)
		require.Len(t, run.Events, 1, name)

		_, err = trigger.Run(context.Background(), "holding.maturity", nil, false)
		require.ErrorIs(t, err, domain.ErrInvalidInput, name)
		require.Empty(t, stored.recorded, name)
	}

	trigger, _ := maturityTrigger(t, "version: 1\n")
	run, err := trigger.Run(context.Background(), "holding.maturity", nil, true)
	require.NoError(t, err)
	require.Equal(t, domain.SettingsDefault, run.Settings)
}

func TestTriggerRefusesWhatTheCallerGotWrong(t *testing.T) {
	trigger, _ := maturityTrigger(t, enabledMaturity)

	_, err := trigger.Run(context.Background(), "no.such", nil, true)
	require.ErrorIs(t, err, domain.ErrInvalidInput)
	require.ErrorContains(t, err, "holding.maturity")

	_, err = trigger.Run(context.Background(), "holding.maturity", Params{"nope": 1}, true)
	require.ErrorIs(t, err, domain.ErrInvalidInput)
	require.Equal(t, []string{"holding.maturity"}, trigger.Names())
}

// failing records one event and then fails, as a monitor that cannot read one of its instruments does.
type failing struct{ events domain.EventStore }

func (failing) Name() string                { return "failing" }
func (failing) ValidateParams(Params) error { return nil }
func (f failing) Run(ctx context.Context, _ Params) error {
	subject := "a"
	if _, err := f.events.Record(ctx, domain.DraftEvent{Type: "notification.failing", Subject: &subject}); err != nil {
		return err
	}

	return errors.New("instrument 3: cannot be valued")
}

func TestTriggerReportsAMonitorFailureWithTheEventsListedUntilThen(t *testing.T) {
	stored := &events{}
	trigger := newTrigger(t, "version: 1\nmonitors:\n  failing:\n", failing{NewCapturingEvents(source{stored})})

	run, err := trigger.Run(context.Background(), "failing", nil, true)
	require.NoError(t, err)
	require.Equal(t, "instrument 3: cannot be valued", run.Failure)
	require.Len(t, run.Events, 1)
	require.Empty(t, stored.recorded)
}

func TestCapturingEventsRecordsAsTheOutboxWhenNothingIsCaptured(t *testing.T) {
	stored := &events{}
	wrapped := NewCapturingEvents(source{stored})
	subject := "a"

	created, err := wrapped.Record(context.Background(), domain.DraftEvent{Type: "notification.failing", Subject: &subject})
	require.NoError(t, err)
	require.True(t, created)
	require.Len(t, stored.recorded, 1)
}

func TestCapturingEventsDryRunListsASubjectOnceAndValidatesTheDraft(t *testing.T) {
	wrapped := NewCapturingEvents(source{&events{}})
	ctx, captured := withCapture(context.Background(), true)
	subject := "a"
	draft := domain.DraftEvent{Type: "notification.failing", Subject: &subject}

	created, err := wrapped.Record(ctx, draft)
	require.NoError(t, err)
	require.True(t, created)

	created, err = wrapped.Record(ctx, draft)
	require.NoError(t, err)
	require.False(t, created)
	require.Len(t, captured.events, 2)

	_, err = wrapped.Record(ctx, domain.DraftEvent{Type: "Bad"})
	require.ErrorIs(t, err, domain.ErrInvalidInput)
}
