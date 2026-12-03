package monitor

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/outbox"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

func day(value string) decimal.Date {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}

	return parsed
}

func at(value string) Today { return func() decimal.Date { return day(value) } }

// events is an outbox that keeps one event for a type and subject, as the real one does.
type events struct {
	outbox.Store

	recorded []outbox.Draft
	last     map[string]string // the date of the latest event by subject prefix
}

func (e *events) Latest(_ context.Context, _, prefix string) (*outbox.Event, error) {
	date, ok := e.last[prefix]
	if !ok {
		return nil, nil
	}

	return &outbox.Event{Data: []byte(`{"date":"` + date + `T00:00:00Z"}`)}, nil
}

func (e *events) Record(_ context.Context, draft outbox.Draft) (bool, error) {
	for _, existing := range e.recorded {
		if existing.Type == draft.Type && *existing.Subject == *draft.Subject {
			return false, nil
		}
	}

	e.recorded = append(e.recorded, draft)

	return true, nil
}

type snapshots struct {
	domain.SnapshotStore

	first *decimal.Date
	rows  []domain.Snapshot
	asked domain.SnapshotFilter
}

func (s *snapshots) FirstLotDate(context.Context) (*decimal.Date, error) { return s.first, nil }

func (s *snapshots) ListSnapshots(_ context.Context, filter domain.SnapshotFilter) ([]domain.Snapshot, error) {
	s.asked = filter

	return s.rows, nil
}

func TestSnapshotIncomplete(t *testing.T) {
	first := day("2026-11-02")

	t.Run("a day with no snapshots is announced once", func(t *testing.T) {
		store, sink := &snapshots{first: &first}, &events{}
		m := NewSnapshotIncomplete(store, sink, at("2026-12-02"))

		require.NoError(t, m.Run(context.Background(), nil))
		require.NoError(t, m.Run(context.Background(), nil))

		require.Len(t, sink.recorded, 1)
		require.Equal(t, domain.Events.SnapshotIncomplete, sink.recorded[0].Type)
		require.Equal(t, "2026-12-01", *sink.recorded[0].Subject)
		require.Equal(t, day("2026-12-01"), *store.asked.From)
		require.Equal(t, day("2026-12-01"), *store.asked.To)

		var data domain.SnapshotIncompleteData
		require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
		require.Equal(t, day("2026-12-01"), data.Date)
	})

	t.Run("the business day before today, over a weekend", func(t *testing.T) {
		sink := &events{}
		m := NewSnapshotIncomplete(&snapshots{first: &first}, sink, at("2026-11-30"))

		require.NoError(t, m.Run(context.Background(), nil))
		require.Equal(t, "2026-11-27", *sink.recorded[0].Subject, "Monday looks back to Friday")
	})

	t.Run("nothing to say", func(t *testing.T) {
		for name, store := range map[string]*snapshots{
			"stored, with reasons": {first: &first, rows: []domain.Snapshot{{Incomplete: []string{"stale report"}}}},
			"no lot":               {},
			"lot after the day":    {first: ptr(day("2026-12-02"))},
		} {
			t.Run(name, func(t *testing.T) {
				sink := &events{}

				require.NoError(t, NewSnapshotIncomplete(store, sink, at("2026-12-02")).Run(context.Background(), nil))
				require.Empty(t, sink.recorded)
			})
		}
	})

	t.Run("takes no settings", func(t *testing.T) {
		m := NewSnapshotIncomplete(nil, nil, nil)
		require.Equal(t, "snapshot.incomplete", m.Name())
		require.NoError(t, m.ValidateParams(Params{}))
		require.Error(t, m.ValidateParams(Params{"x": 1}))
	})
}

func ptr[T any](value T) *T { return &value }

type updates struct {
	updatelog.Store

	latest map[string]updatelog.Update
}

func (u *updates) List(_ context.Context, filter updatelog.Filter) ([]updatelog.Update, error) {
	if update, ok := u.latest[filter.DataType]; ok {
		return []updatelog.Update{update}, nil
	}

	return nil, nil
}

func TestDataRunFailed(t *testing.T) {
	saoPaulo, err := time.LoadLocation("America/Sao_Paulo")
	require.NoError(t, err)

	started := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC) // 22:00 on the 2nd in São Paulo
	provider := "brapi"

	runs := &updates{latest: map[string]updatelog.Update{
		domain.DataTypeRates:     {DataType: domain.DataTypeRates, Status: updatelog.StatusCompleted, StartedAt: started},
		domain.DataTypePrices:    {DataType: domain.DataTypePrices, Status: updatelog.StatusIncomplete, StartedAt: started, Provider: &provider, ErrorMessage: "IMAB11 failed", RecordsUpdated: 2},
		domain.DataTypeSnapshots: {DataType: domain.DataTypeSnapshots, Status: updatelog.StatusIncomplete, StartedAt: started},
	}}
	sink := &events{}
	m := NewDataRunFailed(runs, sink, saoPaulo)

	require.NoError(t, m.Run(context.Background(), nil))
	require.Len(t, sink.recorded, 1, "only the incomplete prices run; completed rates and incomplete snapshots are not bad")
	require.Equal(t, "prices@2026-12-02", *sink.recorded[0].Subject, "the date of the run in São Paulo")

	var data domain.DataRunFailedData
	require.NoError(t, json.Unmarshal(sink.recorded[0].Data, &data))
	require.Equal(t, "brapi", data.Provider)
	require.Equal(t, "IMAB11 failed", data.ErrorMessage)
	require.Equal(t, 2, data.RecordsUpdated)

	require.NoError(t, m.Run(context.Background(), nil))
	require.Len(t, sink.recorded, 1, "a run is announced once")

	t.Run("a failed run of any type", func(t *testing.T) {
		runs.latest[domain.DataTypeSnapshots] = updatelog.Update{DataType: domain.DataTypeSnapshots, Status: updatelog.StatusFailed, StartedAt: started}
		require.NoError(t, m.Run(context.Background(), nil))
		require.Len(t, sink.recorded, 2)
		require.Equal(t, "snapshots@2026-12-02", *sink.recorded[1].Subject)
	})

	t.Run("the next day's failure is announced again", func(t *testing.T) {
		runs.latest[domain.DataTypePrices] = updatelog.Update{DataType: domain.DataTypePrices, Status: updatelog.StatusFailed, StartedAt: started.AddDate(0, 0, 1)}
		require.NoError(t, m.Run(context.Background(), nil))
		require.Equal(t, "prices@2026-12-03", *sink.recorded[2].Subject)
	})

	t.Run("no runs, nothing", func(t *testing.T) {
		empty := &events{}
		require.NoError(t, NewDataRunFailed(&updates{}, empty, saoPaulo).Run(context.Background(), nil))
		require.Empty(t, empty.recorded)
	})

	t.Run("takes no settings", func(t *testing.T) {
		require.Equal(t, "data.run_failed", m.Name())
		require.NoError(t, m.ValidateParams(Params{}))
		require.Error(t, m.ValidateParams(Params{"x": 1}))
	})
}

func TestTodayReadsTheMarketZone(t *testing.T) {
	saoPaulo, err := time.LoadLocation("America/Sao_Paulo")
	require.NoError(t, err)

	// 01:00 UTC on the 3rd is still the 2nd in São Paulo
	today := todayFrom(func() time.Time { return time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC) }, saoPaulo)
	require.Equal(t, day("2026-12-02"), today())
}
