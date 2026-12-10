package monitors

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/outbox"
)

// fakeOutbox keeps the events recorded and answers the existence check of the real outbox.
type fakeOutbox struct {
	outbox.Store

	recorded []outbox.Draft
}

func (f *fakeOutbox) Record(_ context.Context, draft outbox.Draft) (bool, error) {
	if err := draft.Validate(); err != nil {
		return false, err
	}

	if f.has(draft.Type, draft.Subject) {
		return false, nil
	}

	f.recorded = append(f.recorded, draft)

	return true, nil
}

func (f *fakeOutbox) Recorded(_ context.Context, eventType, subject string) (bool, error) {
	return f.has(eventType, &subject), nil
}

func (f *fakeOutbox) has(eventType string, subject *string) bool {
	for _, draft := range f.recorded {
		if draft.Type == eventType && subject != nil && draft.Subject != nil && *draft.Subject == *subject {
			return true
		}
	}

	return false
}

func TestCapturingEventsRecordsAsTheOutboxWhenNothingIsCaptured(t *testing.T) {
	stored := &fakeOutbox{}
	wrapped := NewCapturingEvents(stored)
	subject := "a"

	created, err := wrapped.Record(context.Background(), outbox.Draft{Type: "notification.failing", Subject: &subject})
	require.NoError(t, err)
	require.True(t, created)
	require.Len(t, stored.recorded, 1)
}

func TestCapturingEventsDryRunListsASubjectOnceAndValidatesTheDraft(t *testing.T) {
	stored := &fakeOutbox{}
	wrapped := NewCapturingEvents(stored)
	ctx, captured := withCapture(context.Background(), true)
	subject := "a"
	draft := outbox.Draft{Type: "notification.failing", Subject: &subject}

	created, err := wrapped.Record(ctx, draft)
	require.NoError(t, err)
	require.True(t, created)

	created, err = wrapped.Record(ctx, draft)
	require.NoError(t, err)
	require.False(t, created)
	require.Len(t, captured.events, 2)
	require.Empty(t, stored.recorded)

	_, err = wrapped.Record(ctx, outbox.Draft{Type: "Bad"})
	require.ErrorIs(t, err, apperr.ErrInvalidInput)
}

func TestCapturingEventsDryRunSeesTheStoredEventsOnly(t *testing.T) {
	stored := &fakeOutbox{}
	subject := "a"
	_, err := stored.Record(context.Background(), outbox.Draft{Type: "notification.failing", Subject: &subject})
	require.NoError(t, err)

	ctx, captured := withCapture(context.Background(), true)
	created, err := NewCapturingEvents(stored).Record(ctx, outbox.Draft{Type: "notification.failing", Subject: &subject})
	require.NoError(t, err)
	require.False(t, created)
	require.False(t, captured.events[0].New)
}
