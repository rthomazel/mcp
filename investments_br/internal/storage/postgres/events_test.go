package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/db"
	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/outbox"
	"github.com/rthomazel/mcp/pkg/pgdb"
	"github.com/rthomazel/mcp/pkg/pgtest"
)

func TestEventsOutbox(t *testing.T) {
	handle := pgtest.NewDB(t)
	require.NoError(t, pgdb.Migrate(handle.DB, db.Migrations, "migrations"))

	policy := outbox.Policy{MaxFailures: 2, BackoffBase: time.Second, MaxAge: time.Hour, Retention: time.Hour}
	store := &Store{db: handle}
	store.events = outbox.NewPGStore(handle, policy, domain.Events.NotificationFailed, time.Now)

	ctx := context.Background()
	subject := "2026-12-01"
	draft := domain.DraftEvent{Type: domain.Events.SnapshotIncomplete, Subject: &subject, Data: []byte(`{"date":"2026-12-01T00:00:00Z"}`)}

	created, err := store.Events().Record(ctx, draft)
	require.NoError(t, err)
	require.True(t, created)

	created, err = store.Events().Record(ctx, draft)
	require.NoError(t, err)
	require.False(t, created, "one event for a type and subject")

	latest, err := store.Events().Latest(ctx, domain.Events.SnapshotIncomplete, "")
	require.NoError(t, err)
	require.Equal(t, subject, *latest.Subject)

	require.ErrorIs(t, store.Events().Remove(ctx, latest.ID), domain.ErrEventNotRemovable, "pending events stay")
}
