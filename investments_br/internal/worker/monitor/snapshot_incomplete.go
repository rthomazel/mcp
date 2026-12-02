package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

// SnapshotIncomplete watches for a business day, the latest one snapshots are expected through, with no snapshot
// although something was held.
type SnapshotIncomplete struct {
	snapshots domain.SnapshotStore
	events    domain.EventStore
	today     Today
}

// NewSnapshotIncomplete builds the monitor.
func NewSnapshotIncomplete(snapshots domain.SnapshotStore, events domain.EventStore, today Today) *SnapshotIncomplete {
	return &SnapshotIncomplete{snapshots: snapshots, events: events, today: today}
}

// Name is the event type the monitor records without its notification prefix.
func (m *SnapshotIncomplete) Name() string {
	return strings.TrimPrefix(domain.Events.SnapshotIncomplete, domain.NotificationPrefix)
}

// ValidateParams rejects any setting; the monitor takes none.
func (m *SnapshotIncomplete) ValidateParams(params Params) error { return params.Unknown() }

// Run records one event for the business day before today when it has no snapshot and something was held by then.
func (m *SnapshotIncomplete) Run(ctx context.Context, _ Params) error {
	expected := domain.PreviousBusinessDay(m.today())

	first, err := m.snapshots.FirstLotDate(ctx)
	if err != nil {
		return fmt.Errorf("reading the first lot: %w", err)
	}

	if first == nil || first.After(expected) {
		slog.InfoContext(ctx, "snapshot monitor: nothing was held yet", "date", expected.Format(time.DateOnly))

		return nil
	}

	rows, err := m.snapshots.ListSnapshots(ctx, domain.SnapshotFilter{From: &expected, To: &expected, Limit: 1})
	if err != nil {
		return fmt.Errorf("reading the snapshots of %s: %w", expected.Format(time.DateOnly), err)
	}

	if len(rows) > 0 {
		slog.InfoContext(ctx, "snapshot monitor: nothing incomplete", "date", expected.Format(time.DateOnly))

		return nil
	}

	subject := expected.Format(time.DateOnly)

	data, err := json.Marshal(domain.SnapshotIncompleteData{Date: expected})
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	created, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.SnapshotIncomplete, Subject: &subject, Data: data})
	if err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	if created {
		slog.InfoContext(ctx, "snapshot monitor: recorded missing snapshots", "date", subject)
	} else {
		slog.InfoContext(ctx, "snapshot monitor: date already announced", "date", subject)
	}

	return nil
}
