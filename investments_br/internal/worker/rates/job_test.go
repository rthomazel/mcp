package rates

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

type fakeStore struct {
	latest   map[string]time.Time
	upserted []domain.Rate
	gaps     map[string]domain.RateGaps
	calendar [2]time.Time
}

func (f *fakeStore) UpsertRates(_ context.Context, rates []domain.Rate) (int, error) {
	f.upserted = append(f.upserted, rates...)

	for _, rate := range rates {
		if rate.Date.After(f.latest[rate.IndexName]) {
			f.latest[rate.IndexName] = rate.Date
		}
	}

	return len(rates), nil
}

func (f *fakeStore) ListRates(context.Context, domain.RateFilter) ([]domain.Rate, error) {
	return nil, nil
}

func (f *fakeStore) LatestRateDate(_ context.Context, index string) (*decimal.Date, error) {
	latest, ok := f.latest[index]
	if !ok {
		return nil, nil
	}

	return &latest, nil
}

func (f *fakeStore) RateGaps(_ context.Context, index string, _, _ decimal.Date) (domain.RateGaps, error) {
	return f.gaps[index], nil
}

func (f *fakeStore) EnsureCalendar(_ context.Context, from, to decimal.Date) error {
	f.calendar = [2]time.Time{from, to}

	return nil
}

type fakeUpdates struct{ recorded []updatelog.Update }

func (f *fakeUpdates) Record(_ context.Context, update updatelog.Update) error {
	f.recorded = append(f.recorded, update)

	return nil
}

func (f *fakeUpdates) List(context.Context, updatelog.Filter) ([]updatelog.Update, error) {
	return nil, nil
}

type fakeProvider struct {
	asked  []string
	failOn string
	rates  map[string][]domain.Rate
}

func (f *fakeProvider) Name() string { return "bcb" }

func (f *fakeProvider) FetchRates(_ context.Context, index string, from, to decimal.Date) ([]domain.Rate, error) {
	f.asked = append(f.asked, index+" "+from.Format(time.DateOnly)+" "+to.Format(time.DateOnly))

	if index == f.failOn {
		return nil, errors.New("provider down")
	}

	return f.rates[index], nil
}

func newJob(store *fakeStore, updates *fakeUpdates, provider *fakeProvider) *Job {
	job := NewJob(store, updates, provider, day("2018-01-01"), time.UTC)
	job.clock = func() time.Time { return time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC) }

	return job
}

func TestRunLoadsHistoryThenTheNewDays(t *testing.T) {
	store := &fakeStore{latest: map[string]time.Time{}, gaps: map[string]domain.RateGaps{}}
	updates := &fakeUpdates{}
	provider := &fakeProvider{rates: map[string][]domain.Rate{
		"CDI":   {{IndexName: "CDI", Date: day("2026-12-01"), Value: "0.05"}},
		"SELIC": {{IndexName: "SELIC", Date: day("2026-12-01"), Value: "0.05"}},
		"IPCA":  {{IndexName: "IPCA", Date: day("2026-10-01"), Value: "0.14"}},
	}}
	job := newJob(store, updates, provider)

	require.NoError(t, job.Run(context.Background()))
	require.Equal(t, []string{"CDI 2018-01-01 2026-12-02", "SELIC 2018-01-01 2026-12-02", "IPCA 2018-01-01 2026-12-02"}, provider.asked)
	require.Len(t, store.upserted, 3)
	require.True(t, store.calendar[0].Equal(day("2018-01-01")))
	require.True(t, store.calendar[1].Equal(day("2028-12-02")), "the calendar runs two years ahead")

	require.Len(t, updates.recorded, 3)
	require.Equal(t, "rates", updates.recorded[0].DataType)
	require.Equal(t, "bcb", *updates.recorded[0].Provider)
	require.Equal(t, "CDI", updates.recorded[0].Reason)
	require.Equal(t, updatelog.StatusCompleted, updates.recorded[0].Status)
	require.Equal(t, 1, updates.recorded[0].RecordsUpdated)

	provider.asked = nil
	provider.rates = map[string][]domain.Rate{}

	require.NoError(t, job.Run(context.Background()))
	require.Equal(t, []string{"CDI 2026-12-02 2026-12-02", "SELIC 2026-12-02 2026-12-02", "IPCA 2026-11-01 2026-12-02"}, provider.asked,
		"daily indexes resume the day after the newest rate and IPCA the month after")
}

func TestRunNothingToFetch(t *testing.T) {
	store := &fakeStore{
		latest: map[string]time.Time{"CDI": day("2026-12-02"), "SELIC": day("2026-12-02"), "IPCA": day("2026-12-01")},
		gaps:   map[string]domain.RateGaps{},
	}
	updates := &fakeUpdates{}
	provider := &fakeProvider{}

	require.NoError(t, newJob(store, updates, provider).Run(context.Background()))
	require.Empty(t, provider.asked, "everything published is stored already")
	require.Len(t, updates.recorded, 3)

	for _, update := range updates.recorded {
		require.Equal(t, updatelog.StatusCompleted, update.Status)
		require.Zero(t, update.RecordsUpdated)
	}
}

func TestRunFailureOfOneIndexDoesNotStopTheOthers(t *testing.T) {
	store := &fakeStore{latest: map[string]time.Time{}, gaps: map[string]domain.RateGaps{}}
	updates := &fakeUpdates{}
	provider := &fakeProvider{failOn: "SELIC", rates: map[string][]domain.Rate{"CDI": {{IndexName: "CDI", Date: day("2026-12-01"), Value: "0.05"}}}}

	err := newJob(store, updates, provider).Run(context.Background())
	require.ErrorContains(t, err, "SELIC: provider down")
	require.Len(t, provider.asked, 3, "IPCA still ran")
	require.Len(t, updates.recorded, 3)
	require.Equal(t, updatelog.StatusFailed, updates.recorded[1].Status)
	require.Equal(t, "provider down", updates.recorded[1].ErrorMessage)
	require.Equal(t, updatelog.StatusCompleted, updates.recorded[2].Status)
}

func TestRunReportsGaps(t *testing.T) {
	store := &fakeStore{
		latest: map[string]time.Time{},
		gaps: map[string]domain.RateGaps{"CDI": {
			Missing: []decimal.Date{day("2026-11-10"), day("2026-11-11")}, Unexpected: []decimal.Date{day("2026-11-20")},
		}},
	}
	updates := &fakeUpdates{}
	provider := &fakeProvider{rates: map[string][]domain.Rate{"CDI": {{IndexName: "CDI", Date: day("2026-12-01"), Value: "0.05"}}}}

	require.NoError(t, newJob(store, updates, provider).Run(context.Background()))
	require.Equal(t, updatelog.StatusIncomplete, updates.recorded[0].Status)
	require.Equal(t, "2 missing from 2026-11-10; 1 on days the calendar calls holidays, first 2026-11-20", updates.recorded[0].ErrorMessage)
	require.Equal(t, updatelog.StatusCompleted, updates.recorded[1].Status)
}

func TestTask(t *testing.T) {
	job := newJob(&fakeStore{}, &fakeUpdates{}, &fakeProvider{})
	task := Task(job, []scheduler.ClockTime{{Hour: 8}})

	require.Equal(t, "rates", task.Name)
	require.Equal(t, []scheduler.ClockTime{{Hour: 8}}, task.At)
	require.Equal(t, 10*time.Minute, task.Timeout)
	require.NotNil(t, task.Run)
}
