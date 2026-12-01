package snapshots

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/scheduler"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

func day(value string) time.Time {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}

	return parsed
}

type fakeValuations struct {
	asked      []string
	incomplete map[string]bool
	failOn     string
}

func (f *fakeValuations) GetValuations(_ context.Context, date decimal.Date, _ domain.ValuationFilter) ([]domain.Valuation, error) {
	key := date.Format(time.DateOnly)
	f.asked = append(f.asked, key)

	if key == f.failOn {
		return nil, errors.New("valuation down")
	}

	valuation := domain.Valuation{InstrumentID: 1, Date: date}
	if f.incomplete[key] {
		valuation.Incomplete = []string{"the price is 9 days old"}
	}

	return []domain.Valuation{valuation}, nil
}

func (f *fakeValuations) RecordReportedValue(context.Context, domain.ReportedValue) error { return nil }

type fakeSnapshots struct {
	first, latest *time.Time
	saved         []string
	failOn        string
}

func (f *fakeSnapshots) SaveSnapshots(_ context.Context, date decimal.Date, _ []domain.Valuation) (int, error) {
	if date.Format(time.DateOnly) == f.failOn {
		return 0, errors.New("storage down")
	}

	f.saved = append(f.saved, date.Format(time.DateOnly))

	return 1, nil
}

func (f *fakeSnapshots) ListSnapshots(context.Context, domain.SnapshotFilter) ([]domain.Snapshot, error) {
	return nil, nil
}

func (f *fakeSnapshots) LatestSnapshotDate(context.Context) (*decimal.Date, error) {
	return f.latest, nil
}

func (f *fakeSnapshots) FirstLotDate(context.Context) (*decimal.Date, error) { return f.first, nil }

type fakeUpdates struct{ recorded []updatelog.Update }

func (f *fakeUpdates) Record(_ context.Context, update updatelog.Update) error {
	f.recorded = append(f.recorded, update)

	return nil
}

func (f *fakeUpdates) List(context.Context, updatelog.Filter) ([]updatelog.Update, error) {
	return nil, nil
}

func newJob(valuations *fakeValuations, snapshots *fakeSnapshots, updates *fakeUpdates) *Job {
	job := NewJob(valuations, snapshots, updates, 7, time.UTC)
	job.clock = func() time.Time { return time.Date(2026, 3, 11, 20, 0, 0, 0, time.UTC) } // a Wednesday

	return job
}

func ptr(t time.Time) *time.Time { return &t }

func TestRunStartsAtTheFirstLotThenRewritesTheLookback(t *testing.T) {
	valuations, snapshots, updates := &fakeValuations{}, &fakeSnapshots{first: ptr(day("2026-03-04"))}, &fakeUpdates{}
	job := newJob(valuations, snapshots, updates)

	require.NoError(t, job.Run(context.Background()))
	require.Equal(t, []string{"2026-03-04", "2026-03-05", "2026-03-06", "2026-03-09", "2026-03-10", "2026-03-11"}, snapshots.saved,
		"business days only, from the first lot to today")

	require.Len(t, updates.recorded, 1)
	require.Equal(t, "snapshots", updates.recorded[0].DataType)
	require.Nil(t, updates.recorded[0].Provider)
	require.Equal(t, "daily", updates.recorded[0].Reason)
	require.Equal(t, 6, updates.recorded[0].RecordsUpdated)
	require.Equal(t, updatelog.StatusCompleted, updates.recorded[0].Status)

	valuations.asked, snapshots.saved = nil, nil
	snapshots.latest = ptr(day("2026-03-11"))
	snapshots.first = ptr(day("2026-01-02"))

	require.NoError(t, job.Run(context.Background()))
	require.Equal(t, []string{"2026-03-04", "2026-03-05", "2026-03-06", "2026-03-09", "2026-03-10", "2026-03-11"}, valuations.asked,
		"the week before the newest snapshot is valued again")
}

func TestRunWithNoLotDoesNothing(t *testing.T) {
	valuations, snapshots, updates := &fakeValuations{}, &fakeSnapshots{}, &fakeUpdates{}

	require.NoError(t, newJob(valuations, snapshots, updates).Run(context.Background()))
	require.Empty(t, valuations.asked)
	require.Empty(t, updates.recorded)
}

func TestRunReportsIncompleteSnapshots(t *testing.T) {
	valuations := &fakeValuations{incomplete: map[string]bool{"2026-03-10": true, "2026-03-11": true}}
	snapshots, updates := &fakeSnapshots{first: ptr(day("2026-03-09"))}, &fakeUpdates{}

	require.NoError(t, newJob(valuations, snapshots, updates).Run(context.Background()))
	require.Equal(t, updatelog.StatusIncomplete, updates.recorded[0].Status)
	require.Equal(t, "2 snapshots could not be trusted, first on 2026-03-10", updates.recorded[0].ErrorMessage)
	require.Equal(t, 3, updates.recorded[0].RecordsUpdated)
}

func TestRunFailures(t *testing.T) {
	updates := &fakeUpdates{}
	err := newJob(&fakeValuations{failOn: "2026-03-10"}, &fakeSnapshots{first: ptr(day("2026-03-09"))}, updates).Run(context.Background())
	require.ErrorContains(t, err, "valuing 2026-03-10: valuation down")
	require.Equal(t, updatelog.StatusFailed, updates.recorded[0].Status)
	require.Equal(t, 1, updates.recorded[0].RecordsUpdated, "the day before was saved")

	updates = &fakeUpdates{}
	err = newJob(&fakeValuations{}, &fakeSnapshots{first: ptr(day("2026-03-09")), failOn: "2026-03-09"}, updates).Run(context.Background())
	require.ErrorContains(t, err, "saving 2026-03-09: storage down")
	require.Equal(t, updatelog.StatusFailed, updates.recorded[0].Status)
}

func TestRebuild(t *testing.T) {
	valuations, snapshots, updates := &fakeValuations{}, &fakeSnapshots{}, &fakeUpdates{}
	job := newJob(valuations, snapshots, updates)

	require.NoError(t, job.Rebuild(context.Background(), day("2026-01-01"), day("2026-01-06")))
	require.Equal(t, []string{"2026-01-02", "2026-01-05", "2026-01-06"}, snapshots.saved, "1 January is a holiday and 3 and 4 a weekend")
	require.Equal(t, "rebuild", updates.recorded[0].Reason)
	require.True(t, updates.recorded[0].DateFrom.Equal(day("2026-01-01")))

	require.ErrorIs(t, job.Rebuild(context.Background(), day("2026-01-06"), day("2026-01-01")), domain.ErrInvalidInput)
	require.ErrorIs(t, job.Rebuild(context.Background(), day("2026-01-03"), day("2026-01-04")), domain.ErrInvalidInput,
		"a weekend has no business day")
}

func TestTask(t *testing.T) {
	task := Task(newJob(&fakeValuations{}, &fakeSnapshots{}, &fakeUpdates{}), []scheduler.ClockTime{{Hour: 20}})

	require.Equal(t, "snapshots", task.Name)
	require.Equal(t, []scheduler.ClockTime{{Hour: 20}}, task.At)
	require.Equal(t, 30*time.Minute, task.Timeout)
	require.NotNil(t, task.Run)
}
