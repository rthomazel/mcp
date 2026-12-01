package updatelog

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/listing"
	"github.com/rthomazel/mcp/pkg/pgtest"
)

func TestUpdateValidate(t *testing.T) {
	now := time.Now()
	valid := Update{DataType: "x", Status: StatusCompleted, StartedAt: now, CompletedAt: now}

	assert.NoError(t, valid.Validate())

	unknown := valid
	unknown.Status = "running"
	assert.ErrorIs(t, unknown.Validate(), apperr.ErrInvalidInput)

	before := valid
	before.CompletedAt = now.Add(-time.Second)
	assert.ErrorIs(t, before.Validate(), apperr.ErrInvalidInput)
}

func TestFilterValidate(t *testing.T) {
	assert.NoError(t, Filter{}.Validate())
	assert.NoError(t, Filter{Status: StatusFailed}.Validate())
	assert.ErrorIs(t, Filter{Status: "running"}.Validate(), apperr.ErrInvalidInput)
	assert.ErrorIs(t, Filter{Limit: -1}.Validate(), apperr.ErrInvalidInput)
	assert.Equal(t, listing.MaxLimit, Filter{Limit: 10_000}.ResolvedLimit())
}

func TestStoreRecordsAndListsNewestFirst(t *testing.T) {
	store := NewPGStore(pgtest.NewDB(t, "testdata/updates.sql"), []string{"prices", "rates"})
	ctx := context.Background()
	start := time.Now().UTC().Truncate(time.Second)
	provider := "p"

	require.NoError(t, store.Record(ctx, Update{Provider: &provider, DataType: "prices", StartedAt: start, CompletedAt: start, Status: StatusCompleted, RecordsUpdated: 3}))
	require.NoError(t, store.Record(ctx, Update{DataType: "rates", StartedAt: start.Add(time.Hour), CompletedAt: start.Add(time.Hour), Status: StatusFailed, ErrorMessage: "down"}))

	all, err := store.List(ctx, Filter{})
	require.NoError(t, err)
	require.Len(t, all, 2)
	assert.Equal(t, "rates", all[0].DataType)
	assert.Equal(t, "down", all[0].ErrorMessage)
	assert.Equal(t, 3, all[1].RecordsUpdated)
	require.NotNil(t, all[1].Provider)

	failed, err := store.List(ctx, Filter{Status: StatusFailed})
	require.NoError(t, err)
	assert.Len(t, failed, 1)

	assert.ErrorIs(t, store.Record(ctx, Update{DataType: "other", StartedAt: start, CompletedAt: start, Status: StatusCompleted}), apperr.ErrInvalidInput)

	_, err = store.List(ctx, Filter{DataType: "other"})
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
}
