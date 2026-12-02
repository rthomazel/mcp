package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

// DataRunFailed watches the latest run of each data job for a failure.
type DataRunFailed struct {
	updates  updatelog.Store
	events   domain.EventStore
	location *time.Location
}

// NewDataRunFailed builds the monitor. The location names the date of a run in the subject of its event.
func NewDataRunFailed(updates updatelog.Store, events domain.EventStore, location *time.Location) *DataRunFailed {
	return &DataRunFailed{updates: updates, events: events, location: location}
}

// Name is the event type the monitor records without its notification prefix.
func (m *DataRunFailed) Name() string {
	return strings.TrimPrefix(domain.Events.DataRunFailed, domain.NotificationPrefix)
}

// ValidateParams rejects any setting; the monitor takes none.
func (m *DataRunFailed) ValidateParams(params Params) error { return params.Unknown() }

// bad reports whether the run ended badly: failed for every data type, incomplete only for those that refresh a
// source, since an incomplete snapshots run counts holdings with reasons they cannot be trusted.
func bad(update updatelog.Update) bool {
	switch update.Status {
	case updatelog.StatusFailed:
		return true
	case updatelog.StatusIncomplete:
		return update.DataType == domain.DataTypeRates || update.DataType == domain.DataTypePrices
	default:
		return false
	}
}

// Run records one event for each data type whose latest run was bad, unless one exists for it and the run's date.
func (m *DataRunFailed) Run(ctx context.Context, _ Params) error {
	for _, dataType := range []string{domain.DataTypeRates, domain.DataTypePrices, domain.DataTypeSnapshots} {
		updates, err := m.updates.List(ctx, updatelog.Filter{DataType: dataType, Limit: 1})
		if err != nil {
			return fmt.Errorf("reading the latest %s run: %w", dataType, err)
		}

		if len(updates) == 0 || !bad(updates[0]) {
			slog.InfoContext(ctx, "run monitor: latest run is fine", "data_type", dataType)

			continue
		}

		if err := m.record(ctx, updates[0]); err != nil {
			return err
		}
	}

	return nil
}

func (m *DataRunFailed) record(ctx context.Context, run updatelog.Update) error {
	subject := run.DataType + "@" + run.StartedAt.In(m.location).Format(time.DateOnly)

	payload := domain.DataRunFailedData{
		DataType: run.DataType, Status: run.Status, StartedAt: run.StartedAt.Format(time.RFC3339),
		RecordsUpdated: run.RecordsUpdated, DateFrom: run.DateFrom, DateTo: run.DateTo, ErrorMessage: run.ErrorMessage,
	}
	if run.Provider != nil {
		payload.Provider = *run.Provider
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	created, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.DataRunFailed, Subject: &subject, Data: data})
	if err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	slog.InfoContext(ctx, "run monitor: bad run", "subject", subject, "announced", created)

	return nil
}
