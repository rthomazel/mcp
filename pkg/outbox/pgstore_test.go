package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/pgdb"
)

const testDSNEnv = "PKG_TEST_DSN"

func testPolicy() Policy {
	return Policy{MaxFailures: 3, BackoffBase: 30 * time.Second, MaxAge: 24 * time.Hour, Retention: 7 * 24 * time.Hour}
}

// newTestStore creates a throwaway database on the server named by PKG_TEST_DSN
// (a role allowed to create databases), creates the events table and returns a
// store on it. Skips when the variable is unset.
func newTestStore(t *testing.T) *PGStore {
	t.Helper()

	adminDSN := os.Getenv(testDSNEnv)
	if adminDSN == "" {
		t.Skipf("%s not set", testDSNEnv)
	}

	ctx := context.Background()
	name := fmt.Sprintf("outbox_test_%d_%d", os.Getpid(), rand.Uint32())

	admin, err := pgx.Connect(ctx, adminDSN)
	require.NoError(t, err)

	_, err = admin.Exec(ctx, "CREATE DATABASE "+name)
	require.NoError(t, err)

	u, err := url.Parse(adminDSN)
	require.NoError(t, err)

	u.Path = "/" + name

	handle, err := pgdb.Open(u.String())
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = handle.Close()
		_, _ = admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)")
		_ = admin.Close(ctx)
	})

	ddl, err := os.ReadFile("testdata/events.sql")
	require.NoError(t, err)

	_, err = handle.ExecContext(ctx, string(ddl))
	require.NoError(t, err)

	return NewPGStore(handle, testPolicy(), failedType, time.Now)
}

const failedType = "notification.failed"

func setClock(store *PGStore, now *time.Time) {
	store.clock = func() time.Time { return *now }
}

func recordDraft(t *testing.T, store *PGStore, eventType string, subject *string) {
	t.Helper()

	_, err := store.Record(context.Background(), Draft{Type: eventType, Subject: subject})
	require.NoError(t, err)
}

func TestRecordEventIsOncePerSubject(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	subject := "2026-01-02"
	draft := Draft{Type: "a.b", Subject: &subject}

	created, err := store.Record(ctx, draft)
	require.NoError(t, err)
	assert.True(t, created)

	created, err = store.Record(ctx, draft)
	require.NoError(t, err)
	assert.False(t, created)

	// Events without a subject never collide.
	for range 2 {
		created, err = store.Record(ctx, Draft{Type: "a.b"})
		require.NoError(t, err)
		assert.True(t, created)
	}

	_, err = store.Record(ctx, Draft{Type: "Bad"})
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
}

func TestListDueEventsRespectsEligibility(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	setClock(store, &now)

	recordDraft(t, store, "a.one", nil)
	recordDraft(t, store, "a.two", nil)

	due, err := store.ListDue(ctx, "", 10)
	require.NoError(t, err)
	require.Len(t, due, 2)
	assert.Equal(t, "a.one", due[0].Type)
	assert.Equal(t, now.Add(store.policy.MaxAge), due[0].ExpiredAt.UTC())
	assert.Empty(t, due[0].HandledBy)

	_, err = store.ListDue(ctx, "", 0)
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)

	limited, err := store.ListDue(ctx, "", 1)
	require.NoError(t, err)
	assert.Len(t, limited, 1)

	// A failure postpones the event until its backoff passes.
	require.NoError(t, store.SaveOutcome(ctx, due[0].ID, Outcome{Failed: true}))

	due, err = store.ListDue(ctx, "", 10)
	require.NoError(t, err)
	require.Len(t, due, 1)
	assert.Equal(t, "a.two", due[0].Type)

	now = now.Add(store.policy.Backoff(1))
	due, err = store.ListDue(ctx, "", 10)
	require.NoError(t, err)
	assert.Len(t, due, 2)

	// Past ExpiredAt nothing is due.
	now = now.Add(store.policy.MaxAge)
	due, err = store.ListDue(ctx, "", 10)
	require.NoError(t, err)
	assert.Empty(t, due)
}

func TestSaveEventOutcomeMergesHandlersAndMarksHandled(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	recordDraft(t, store, "a.b", nil)

	due, err := store.ListDue(ctx, "", 1)
	require.NoError(t, err)

	id := due[0].ID

	require.NoError(t, store.SaveOutcome(ctx, id, Outcome{Succeeded: []string{"x"}, Failed: true}))
	require.NoError(t, store.SaveOutcome(ctx, id, Outcome{Succeeded: []string{"x", "y"}, Handled: true}))

	events, err := store.queryEvents(ctx, store.db, lockEventSQL, id)
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, []string{"x", "y"}, events[0].HandledBy)
	assert.Equal(t, 1, events[0].Failures)
	assert.NotNil(t, events[0].ProcessedAt)

	assert.ErrorIs(t, store.SaveOutcome(ctx, id+100, Outcome{}), ErrEventNotFound)
	assert.ErrorIs(t, store.SaveOutcome(ctx, id, Outcome{Handled: true, Failed: true}), apperr.ErrInvalidInput)
}

func TestGivingUpAnnouncesOnceAndNeverCascades(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	setClock(store, &now)
	recordDraft(t, store, "notification.snapshot.incomplete", nil)

	for range store.policy.MaxFailures {
		due, err := store.ListDue(ctx, "", 10)
		require.NoError(t, err)
		require.NotEmpty(t, due)

		for _, event := range due {
			if event.Type == "notification.snapshot.incomplete" {
				require.NoError(t, store.SaveOutcome(ctx, event.ID, Outcome{Failed: true}))
			}
		}

		now = now.Add(3 * time.Hour)
	}

	givenUp, err := store.GivenUp(ctx, 10)
	require.NoError(t, err)
	require.Len(t, givenUp, 1)
	assert.Equal(t, store.policy.MaxFailures, givenUp[0].Failures)

	due, err := store.ListDue(ctx, "", 10)
	require.NoError(t, err)
	require.Len(t, due, 1)
	assert.Equal(t, failedType, due[0].Type)

	var data FailedData
	require.NoError(t, json.Unmarshal(due[0].Data, &data))
	assert.Equal(t, "notification.snapshot.incomplete", data.EventType)
	assert.Equal(t, store.policy.MaxFailures, data.Failures)

	// The announcement itself failing gives up without another announcement.
	for range store.policy.MaxFailures {
		require.NoError(t, store.SaveOutcome(ctx, due[0].ID, Outcome{Failed: true}))
	}

	givenUp, err = store.GivenUp(ctx, 10)
	require.NoError(t, err)
	assert.Len(t, givenUp, 2)
}

func TestRemoveEvent(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	setClock(store, &now)

	recordDraft(t, store, "a.pending", nil)
	recordDraft(t, store, "a.handled", nil)
	recordDraft(t, store, "a.failing", nil)

	due, err := store.ListDue(ctx, "", 10)
	require.NoError(t, err)
	require.Len(t, due, 3)

	require.NoError(t, store.SaveOutcome(ctx, due[1].ID, Outcome{Handled: true}))

	for range store.policy.MaxFailures {
		require.NoError(t, store.SaveOutcome(ctx, due[2].ID, Outcome{Failed: true}))
	}

	assert.ErrorIs(t, store.Remove(ctx, due[0].ID), ErrEventNotRemovable)
	assert.ErrorIs(t, store.Remove(ctx, due[1].ID), ErrEventNotRemovable)
	assert.ErrorIs(t, store.Remove(ctx, 99999), ErrEventNotFound)
	require.NoError(t, store.Remove(ctx, due[2].ID))
	assert.ErrorIs(t, store.Remove(ctx, due[2].ID), ErrEventNotFound)

	// A pending event becomes removable once expired, and shows as expired.
	now = now.Add(store.policy.MaxAge)

	expired, err := store.Expired(ctx, 10)
	require.NoError(t, err)
	// The pending event and the announcement of the removed failing one.
	assert.Len(t, expired, 2)

	givenUp, err := store.GivenUp(ctx, 10)
	require.NoError(t, err)
	assert.Empty(t, givenUp)
	require.NoError(t, store.Remove(ctx, due[0].ID))
}

func TestPruneEventsKeepsUnhandledAndRecentEvents(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	setClock(store, &now)

	recordDraft(t, store, "a.old", nil)
	recordDraft(t, store, "a.pending", nil)

	due, err := store.ListDue(ctx, "", 10)
	require.NoError(t, err)
	require.NoError(t, store.SaveOutcome(ctx, due[0].ID, Outcome{Handled: true}))

	count, err := store.Prune(ctx)
	require.NoError(t, err)
	assert.Zero(t, count)

	now = now.Add(store.policy.Retention + time.Hour)

	count, err = store.Prune(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	expired, err := store.Expired(ctx, 10)
	require.NoError(t, err)
	assert.Len(t, expired, 1)
}

func TestListDueEventsFiltersByTypePrefix(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	recordDraft(t, store, "notification.a", nil)
	recordDraft(t, store, "notificationx.b", nil)
	recordDraft(t, store, "other.c", nil)

	due, err := store.ListDue(ctx, "notification.", 10)
	require.NoError(t, err)
	require.Len(t, due, 1)
	assert.Equal(t, "notification.a", due[0].Type)

	due, err = store.ListDue(ctx, "", 10)
	require.NoError(t, err)
	assert.Len(t, due, 3)
}
