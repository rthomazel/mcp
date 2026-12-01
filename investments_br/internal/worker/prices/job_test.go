package prices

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
	instruments []domain.PricedInstrument
	latest      map[int]*domain.Price
	upserted    []domain.Price
	failFor     int
}

func (f *fakeStore) UpsertPrices(_ context.Context, prices []domain.Price) (int, error) {
	if len(prices) > 0 && prices[0].InstrumentID == f.failFor {
		return 0, errors.New("storage down")
	}

	f.upserted = append(f.upserted, prices...)

	return len(prices), nil
}

func (f *fakeStore) ListPrices(context.Context, domain.PriceFilter) ([]domain.Price, error) {
	return nil, nil
}

func (f *fakeStore) LatestPrice(_ context.Context, id int) (*domain.Price, error) {
	return f.latest[id], nil
}

func (f *fakeStore) PricedInstruments(context.Context) ([]domain.PricedInstrument, error) {
	return f.instruments, nil
}

type fakeUpdates struct{ recorded []updatelog.Update }

func (f *fakeUpdates) Record(_ context.Context, update updatelog.Update) error {
	f.recorded = append(f.recorded, update)

	return nil
}

func (f *fakeUpdates) List(context.Context, updatelog.Filter) ([]updatelog.Update, error) {
	return nil, nil
}

type fakeQuotes struct {
	asked  []string
	err    error
	points map[string][]domain.PricePoint
}

func (f *fakeQuotes) Name() string { return "brapi" }

func (f *fakeQuotes) FetchPrices(_ context.Context, ticker string, from, to decimal.Date) ([]domain.PricePoint, error) {
	f.asked = append(f.asked, ticker+" "+from.Format(time.DateOnly)+" "+to.Format(time.DateOnly))

	return f.points[ticker], f.err
}

type fakeQuotas struct {
	asked  [][]domain.FundKey
	from   []time.Time
	err    error
	quotas []domain.FundQuota
}

func (f *fakeQuotas) Name() string { return "cvm" }

func (f *fakeQuotas) FetchQuotas(_ context.Context, funds []domain.FundKey, from, _ decimal.Date) ([]domain.FundQuota, error) {
	f.asked = append(f.asked, funds)
	f.from = append(f.from, from)

	return f.quotas, f.err
}

func newJob(store *fakeStore, updates *fakeUpdates, quotes *fakeQuotes, quotas *fakeQuotas) *Job {
	job := NewJob(store, updates, quotes, quotas, time.UTC)
	job.clock = func() time.Time { return time.Date(2026, 12, 2, 19, 0, 0, 0, time.UTC) }

	return job
}

func TestRunLoadsListedFromTheFirstLotThenTheNewDays(t *testing.T) {
	store := &fakeStore{
		instruments: []domain.PricedInstrument{{ID: 1, Name: "ETF", Ticker: "IMAB11", FirstHeld: day("2026-03-02")}},
		latest:      map[int]*domain.Price{},
	}
	updates := &fakeUpdates{}
	quotes := &fakeQuotes{points: map[string][]domain.PricePoint{
		"IMAB11": {{Date: day("2026-12-01"), Price: "121.94", High: "122", Low: "121.4"}},
	}}
	job := newJob(store, updates, quotes, &fakeQuotas{})

	require.NoError(t, job.Run(context.Background()))
	require.Equal(t, []string{"IMAB11 2026-03-02 2026-12-02"}, quotes.asked)
	require.Equal(t, []domain.Price{{InstrumentID: 1, Date: day("2026-12-01"), Price: "121.94", High: "122", Low: "121.4"}}, store.upserted)

	require.Len(t, updates.recorded, 1)
	require.Equal(t, "prices", updates.recorded[0].DataType)
	require.Equal(t, "brapi", *updates.recorded[0].Provider)
	require.Equal(t, "IMAB11", updates.recorded[0].Reason)
	require.Equal(t, updatelog.StatusCompleted, updates.recorded[0].Status)
	require.Equal(t, 1, updates.recorded[0].RecordsUpdated)

	store.latest[1] = &store.upserted[0]
	quotes.asked, quotes.points = nil, nil

	require.NoError(t, job.Run(context.Background()))
	require.Equal(t, []string{"IMAB11 2026-12-02 2026-12-02"}, quotes.asked, "resumes the day after the newest price")
}

func TestRunNothingToFetch(t *testing.T) {
	store := &fakeStore{
		instruments: []domain.PricedInstrument{
			{ID: 1, Name: "ETF", Ticker: "IMAB11", FirstHeld: day("2026-03-02")},
			{ID: 2, Name: "Fund", CNPJ: "00017024000153", FirstHeld: day("2026-03-02")},
		},
		latest: map[int]*domain.Price{1: {Date: day("2026-12-02")}, 2: {Date: day("2026-12-02")}},
	}
	updates := &fakeUpdates{}
	quotes, quotas := &fakeQuotes{}, &fakeQuotas{}

	require.NoError(t, newJob(store, updates, quotes, quotas).Run(context.Background()))
	require.Empty(t, quotes.asked)
	require.Empty(t, quotas.asked)
	require.Len(t, updates.recorded, 2)
	require.Equal(t, "00017024000153", updates.recorded[1].Reason)

	for _, update := range updates.recorded {
		require.Equal(t, updatelog.StatusCompleted, update.Status)
		require.Zero(t, update.RecordsUpdated)
	}
}

func TestRunFundsAreAskedTogetherAndCarriedForwardIsFlagged(t *testing.T) {
	store := &fakeStore{
		instruments: []domain.PricedInstrument{
			{ID: 2, Name: "Fund", CNPJ: "00017024000153", FirstHeld: day("2026-11-02")},
			{ID: 3, Name: "Class", CNPJ: "00832435000100", Subclass: "CFKON1794851758", FirstHeld: day("2026-11-10")},
		},
		latest: map[int]*domain.Price{3: {InstrumentID: 3, Date: day("2026-11-26"), Price: "6156.9"}},
	}
	updates := &fakeUpdates{}
	first, subclass := domain.FundKey{CNPJ: "00017024000153"}, domain.FundKey{CNPJ: "00832435000100", Subclass: "CFKON1794851758"}
	quotas := &fakeQuotas{quotas: []domain.FundQuota{
		{Fund: first, Date: day("2026-11-03"), Quota: "45.36"},
		{Fund: first, Date: day("2026-11-04"), Quota: "45.36"},
		{Fund: first, Date: day("2026-11-05"), Quota: "45.40"},
		{Fund: subclass, Date: day("2026-11-25"), Quota: "6000"},
		{Fund: subclass, Date: day("2026-11-27"), Quota: "6156.900"},
		{Fund: subclass, Date: day("2026-11-30"), Quota: "6160"},
	}}

	require.NoError(t, newJob(store, updates, &fakeQuotes{}, quotas).Run(context.Background()))
	require.Equal(t, [][]domain.FundKey{{first, subclass}}, quotas.asked, "one request for every fund")
	require.True(t, quotas.from[0].Equal(day("2026-11-02")), "from the earliest date wanted")

	carried := map[string]bool{}
	for _, price := range store.upserted {
		carried[price.Date.Format(time.DateOnly)+" "+string(price.Price)] = price.CarriedForward
	}

	require.Len(t, store.upserted, 5, "the subclass keeps only the rows from its own date")
	require.False(t, carried["2026-11-03 45.36"], "the first quota has nothing before it")
	require.True(t, carried["2026-11-04 45.36"])
	require.False(t, carried["2026-11-05 45.40"])
	require.True(t, carried["2026-11-27 6156.900"], "equal in value to the last stored price")
	require.False(t, carried["2026-11-30 6160"])
	require.Len(t, updates.recorded, 2)
	require.Equal(t, "00832435000100 CFKON1794851758", updates.recorded[1].Reason)
}

func TestRunFailureOfOneInstrumentDoesNotStopTheOthers(t *testing.T) {
	store := &fakeStore{
		instruments: []domain.PricedInstrument{
			{ID: 1, Name: "ETF", Ticker: "IMAB11", FirstHeld: day("2026-11-02")},
			{ID: 2, Name: "Other", Ticker: "BOVA11", FirstHeld: day("2026-11-02")},
		},
		latest: map[int]*domain.Price{},
	}
	updates := &fakeUpdates{}
	quotes := &fakeQuotes{points: map[string][]domain.PricePoint{"BOVA11": {{Date: day("2026-12-01"), Price: "100"}}}}
	failing := &failingQuotes{fakeQuotes: quotes, failOn: "IMAB11"}

	job := NewJob(store, updates, failing, &fakeQuotas{}, time.UTC)
	job.clock = func() time.Time { return time.Date(2026, 12, 2, 19, 0, 0, 0, time.UTC) }

	err := job.Run(context.Background())
	require.ErrorContains(t, err, "IMAB11: provider down")
	require.Len(t, store.upserted, 1, "the second ticker still loaded")
	require.Len(t, updates.recorded, 2)
	require.Equal(t, updatelog.StatusFailed, updates.recorded[0].Status)
	require.Equal(t, "provider down", updates.recorded[0].ErrorMessage)
	require.Equal(t, updatelog.StatusCompleted, updates.recorded[1].Status)
}

type failingQuotes struct {
	*fakeQuotes
	failOn string
}

func (f *failingQuotes) FetchPrices(ctx context.Context, ticker string, from, to decimal.Date) ([]domain.PricePoint, error) {
	if ticker == f.failOn {
		return nil, errors.New("provider down")
	}

	return f.fakeQuotes.FetchPrices(ctx, ticker, from, to)
}

func TestRunFundFailures(t *testing.T) {
	instruments := []domain.PricedInstrument{{ID: 2, Name: "Fund", CNPJ: "00017024000153", FirstHeld: day("2026-11-02")}}

	// the provider fails: every fund's update fails
	updates := &fakeUpdates{}
	err := newJob(&fakeStore{instruments: instruments, latest: map[int]*domain.Price{}}, updates, &fakeQuotes{},
		&fakeQuotas{err: errors.New("file down")}).Run(context.Background())
	require.ErrorContains(t, err, "file down")
	require.Equal(t, updatelog.StatusFailed, updates.recorded[0].Status)

	// the store fails
	updates = &fakeUpdates{}
	quotas := &fakeQuotas{quotas: []domain.FundQuota{{Fund: domain.FundKey{CNPJ: "00017024000153"}, Date: day("2026-11-03"), Quota: "1"}}}
	err = newJob(&fakeStore{instruments: instruments, latest: map[int]*domain.Price{}, failFor: 2}, updates, &fakeQuotes{},
		quotas).Run(context.Background())
	require.ErrorContains(t, err, "storage down")
	require.Equal(t, updatelog.StatusFailed, updates.recorded[0].Status)
}

func TestTask(t *testing.T) {
	task := Task(newJob(&fakeStore{}, &fakeUpdates{}, &fakeQuotes{}, &fakeQuotas{}), []scheduler.ClockTime{{Hour: 19}})

	require.Equal(t, "prices", task.Name)
	require.Equal(t, []scheduler.ClockTime{{Hour: 19}}, task.At)
	require.Equal(t, 30*time.Minute, task.Timeout)
	require.NotNil(t, task.Run)
}
