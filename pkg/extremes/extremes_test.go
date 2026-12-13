package extremes

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
	"github.com/rthomazel/mcp/pkg/monitors"
	"github.com/rthomazel/mcp/pkg/outbox"
)

func day(month time.Month, d int) decimal.Date {
	return time.Date(2026, month, d, 0, 0, 0, 0, time.UTC)
}

// fakeEvents records drafts, once for each type and subject, and answers Latest with a set event.
type fakeEvents struct {
	outbox.Store
	drafts    []outbox.Draft
	latest    *outbox.Event
	recordErr error
}

func (f *fakeEvents) Record(_ context.Context, draft outbox.Draft) (bool, error) {
	if f.recordErr != nil {
		return false, f.recordErr
	}

	f.drafts = append(f.drafts, draft)

	return true, nil
}

func (f *fakeEvents) Latest(context.Context, string, string) (*outbox.Event, error) {
	return f.latest, nil
}

func TestLevelSubjectIsTheLevelAndItsCrossing(t *testing.T) {
	assert.Equal(t, "-4.5@2026-01-05", Level{Level: "-4.5", CrossedOn: day(1, 5)}.Subject())
}

func TestDeepestIsTheLastLevel(t *testing.T) {
	_, ok := DrawdownState{}.Deepest()
	assert.False(t, ok)

	level, ok := DrawdownState{Levels: []Level{{Level: "-3"}, {Level: "-6"}}}.Deepest()
	require.True(t, ok)
	assert.EqualValues(t, "-6", level.Level)
}

func TestRecordDeepestRecordsOneEventForTheDeepestLevel(t *testing.T) {
	events := &fakeEvents{}
	state := DrawdownState{Date: day(12, 1), Levels: []Level{{Level: "-3", CrossedOn: day(11, 1)}, {Level: "-6", CrossedOn: day(11, 20)}}}

	recorded, err := RecordDeepest(context.Background(), events, "notification.x.drawdown", "QQQ@", state, func(level Level) any {
		return map[string]string{"level": string(level.Level)}
	})

	require.NoError(t, err)
	assert.True(t, recorded)
	require.Len(t, events.drafts, 1)
	assert.Equal(t, "notification.x.drawdown", events.drafts[0].Type)
	assert.Equal(t, "QQQ@-6@2026-11-20", *events.drafts[0].Subject)
	assert.JSONEq(t, `{"level":"-6"}`, string(events.drafts[0].Data))
}

func TestRecordDeepestRecordsNothingWithoutALevel(t *testing.T) {
	events := &fakeEvents{}

	recorded, err := RecordDeepest(context.Background(), events, "t", "", DrawdownState{}, func(Level) any { return nil })

	require.NoError(t, err)
	assert.False(t, recorded)
	assert.Empty(t, events.drafts)
}

func TestRecordDeepestReturnsTheRecordError(t *testing.T) {
	events := &fakeEvents{recordErr: errors.New("db down")}

	_, err := RecordDeepest(context.Background(), events, "t", "", DrawdownState{Levels: []Level{{Level: "-3"}}}, func(Level) any { return 1 })

	assert.ErrorContains(t, err, "recording event")
}

func newHigh(on decimal.Date) *HighState {
	return &HighState{Date: on, Value: "110", NewHigh: true, Previous: &Point{Date: day(11, 1), Value: "100"}}
}

func eventOn(on decimal.Date) *outbox.Event {
	data, _ := json.Marshal(map[string]any{"date": on})

	return &outbox.Event{Data: data}
}

func TestRecordHighOutcomes(t *testing.T) {
	interval, err := duration.Parse("interval", "15d")
	require.NoError(t, err)

	payload := func(last *decimal.Date) any { return map[string]any{"has_last": last != nil} }

	t.Run("no state or no new high", func(t *testing.T) {
		events := &fakeEvents{}

		outcome, err := RecordHigh(context.Background(), events, "t", "", nil, interval, payload)
		require.NoError(t, err)
		assert.Equal(t, NoNewHigh, outcome)

		outcome, err = RecordHigh(context.Background(), events, "t", "", &HighState{Date: day(12, 1)}, interval, payload)
		require.NoError(t, err)
		assert.Equal(t, NoNewHigh, outcome)
		assert.Empty(t, events.drafts)
	})

	t.Run("announces the first high with the prefix and the date", func(t *testing.T) {
		events := &fakeEvents{}

		outcome, err := RecordHigh(context.Background(), events, "t", "QQQ@", newHigh(day(12, 1)), interval, payload)
		require.NoError(t, err)
		assert.Equal(t, Announced, outcome)
		require.Len(t, events.drafts, 1)
		assert.Equal(t, "QQQ@2026-12-01", *events.drafts[0].Subject)
		assert.JSONEq(t, `{"has_last":false}`, string(events.drafts[0].Data))
	})

	t.Run("holds back a high within the interval of the last", func(t *testing.T) {
		events := &fakeEvents{latest: eventOn(day(11, 25))}

		outcome, err := RecordHigh(context.Background(), events, "t", "", newHigh(day(12, 1)), interval, payload)
		require.NoError(t, err)
		assert.Equal(t, WithinInterval, outcome)
		assert.Empty(t, events.drafts)
	})

	t.Run("announces a high after the interval, with the last date", func(t *testing.T) {
		events := &fakeEvents{latest: eventOn(day(10, 1))}

		outcome, err := RecordHigh(context.Background(), events, "t", "", newHigh(day(12, 1)), interval, payload)
		require.NoError(t, err)
		assert.Equal(t, Announced, outcome)
		assert.JSONEq(t, `{"has_last":true}`, string(events.drafts[0].Data))
	})
}

func TestDrawdownSettings(t *testing.T) {
	increment, err := DrawdownSettings(monitors.Params{"increment_pct": "3", "instruments": "held"}, "instruments")
	require.NoError(t, err)
	assert.EqualValues(t, "3", increment)

	for name, params := range map[string]monitors.Params{
		"missing":  {},
		"zero":     {"increment_pct": "0"},
		"negative": {"increment_pct": "-1"},
		"text":     {"increment_pct": "three"},
		"unknown":  {"increment_pct": "3", "interval": "1d"},
	} {
		_, err := DrawdownSettings(params)
		assert.Error(t, err, name)
	}
}

func TestHighSettings(t *testing.T) {
	interval, err := HighSettings(monitors.Params{})
	require.NoError(t, err)
	assert.Equal(t, "15d", interval.String())

	_, err = HighSettings(monitors.Params{"interval": "bad"})
	assert.Error(t, err)

	_, err = HighSettings(monitors.Params{"increment_pct": "3"})
	assert.Error(t, err)

	_, err = HighSettings(monitors.Params{"instruments": "held"}, "instruments")
	assert.NoError(t, err)
}

func TestRecoverySubjectIsTheLevelAndItsRecoveryDate(t *testing.T) {
	assert.Equal(t, "-6@2026-12-05", RecoveryState{Level: "-6", RecoveredOn: day(12, 5)}.Subject())
	assert.Empty(t, RecoveryState{}.Subject())
}

func TestRecordRecovery(t *testing.T) {
	payload := func(s RecoveryState) any { return map[string]string{"level": string(s.Level)} }

	t.Run("records the recovered level under the prefix", func(t *testing.T) {
		events := &fakeEvents{}

		recorded, err := RecordRecovery(context.Background(), events, "notification.x.recovery", "QQQ@",
			RecoveryState{Level: "-6", RecoveredOn: day(12, 5)}, payload)

		require.NoError(t, err)
		assert.True(t, recorded)
		require.Len(t, events.drafts, 1)
		assert.Equal(t, "QQQ@-6@2026-12-05", *events.drafts[0].Subject)
		assert.JSONEq(t, `{"level":"-6"}`, string(events.drafts[0].Data))
	})

	t.Run("records nothing without a recovered level", func(t *testing.T) {
		events := &fakeEvents{}

		recorded, err := RecordRecovery(context.Background(), events, "t", "", RecoveryState{}, payload)

		require.NoError(t, err)
		assert.False(t, recorded)
		assert.Empty(t, events.drafts)
	})

	t.Run("returns the record error", func(t *testing.T) {
		events := &fakeEvents{recordErr: errors.New("db down")}

		_, err := RecordRecovery(context.Background(), events, "t", "", RecoveryState{Level: "-3"}, payload)

		assert.ErrorContains(t, err, "recording event")
	})
}
