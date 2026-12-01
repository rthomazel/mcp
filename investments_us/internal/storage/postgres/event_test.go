package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

func setClock(store *Stores, now *time.Time) {
	store.clock = func() time.Time { return *now }
}

func recordDraft(t *testing.T, store *Stores, eventType string, subject *string) {
	t.Helper()

	_, err := store.Events.Record(context.Background(), domain.DraftEvent{Type: eventType, Subject: subject})
	require.NoError(t, err)
}

// The outbox itself is tested in pkg/outbox; this checks that the status reports its failures.
func TestStatusReportsGivenUpAndExpiredEvents(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	setClock(store, &now)

	recordDraft(t, store, domain.Events.SnapshotIncomplete, nil)

	for range store.events.MaxFailures {
		due, err := store.Events.ListDue(ctx, "", 10)
		require.NoError(t, err)

		for _, event := range due {
			if event.Type == domain.Events.SnapshotIncomplete {
				require.NoError(t, store.Events.SaveOutcome(ctx, event.ID, domain.EventOutcome{Failed: true}))
			}
		}

		now = now.Add(3 * time.Hour)
	}

	status, err := store.GetStatus(ctx)
	require.NoError(t, err)
	require.Len(t, status.GivenUpEvents, 1)
	assert.Equal(t, domain.Events.SnapshotIncomplete, status.GivenUpEvents[0].Type)
	assert.False(t, status.Healthy)

	// Once expired, the given up event and its announcement both show as expired.
	now = now.Add(store.events.MaxAge)

	status, err = store.GetStatus(ctx)
	require.NoError(t, err)
	assert.Len(t, status.ExpiredEvents, 2)
	assert.Empty(t, status.GivenUpEvents)
}
