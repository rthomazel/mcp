package outbox

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeStore struct {
	Store

	due      []Event
	prefix   string
	listErr  error
	outcomes map[int64]Outcome
	pruned   int
}

func (s *fakeStore) ListDue(_ context.Context, prefix string, _ int) ([]Event, error) {
	s.prefix = prefix

	return s.due, s.listErr
}

func (s *fakeStore) SaveOutcome(_ context.Context, id int64, outcome Outcome) error {
	if s.outcomes == nil {
		s.outcomes = map[int64]Outcome{}
	}

	s.outcomes[id] = outcome

	return nil
}

func (s *fakeStore) Prune(context.Context) (int, error) {
	s.pruned++

	return 0, nil
}

func newWorker(store Store, source HandlerSource) *Worker {
	return NewWorker(store, source, WorkerSettings{TypePrefix: "notification.",
		PollInterval: time.Second, PruneInterval: time.Hour, BatchLimit: 100, HandlerTimeout: time.Second,
	})
}

type fakeHandler struct {
	name  string
	err   error
	calls int
}

func (h *fakeHandler) Name() string { return h.name }

func (h *fakeHandler) Handle(context.Context, Event) error {
	h.calls++

	return h.err
}

type fakeSource struct {
	handlers map[string][]Handler
	err      error
}

func (s fakeSource) Handlers(context.Context) (Handlers, error) {
	return func(eventType string) []Handler { return s.handlers[eventType] }, s.err
}

func TestRunOnceHandlesEveryHandler(t *testing.T) {
	a, b := &fakeHandler{name: "a"}, &fakeHandler{name: "b"}
	store := &fakeStore{due: []Event{{ID: 1, Type: "x"}}}

	newWorker(store, fakeSource{handlers: map[string][]Handler{"x": {a, b}}}).RunOnce(context.Background())

	assert.Equal(t, Outcome{Succeeded: []string{"a", "b"}, Handled: true}, store.outcomes[1])
	assert.Equal(t, "notification.", store.prefix, "only notification events are taken")
}

func TestRunOnceRetriesOnlyTheFailedHandler(t *testing.T) {
	done, failing := &fakeHandler{name: "a"}, &fakeHandler{name: "b", err: errors.New("down")}
	store := &fakeStore{due: []Event{{ID: 1, Type: "x", HandledBy: []string{"a"}}}}

	newWorker(store, fakeSource{handlers: map[string][]Handler{"x": {done, failing}}}).RunOnce(context.Background())

	assert.Zero(t, done.calls)
	assert.Equal(t, 1, failing.calls)
	assert.Equal(t, Outcome{Failed: true}, store.outcomes[1])
}

func TestRunOnceFailsOtherHandlersIndependently(t *testing.T) {
	failing, ok := &fakeHandler{name: "a", err: errors.New("down")}, &fakeHandler{name: "b"}
	store := &fakeStore{due: []Event{{ID: 1, Type: "x"}}}

	newWorker(store, fakeSource{handlers: map[string][]Handler{"x": {failing, ok}}}).RunOnce(context.Background())

	assert.Equal(t, Outcome{Succeeded: []string{"b"}, Failed: true}, store.outcomes[1])
}

func TestRunOnceLeavesAnEventWithoutHandlersUntouched(t *testing.T) {
	store := &fakeStore{due: []Event{{ID: 1, Type: "unknown"}}}

	newWorker(store, fakeSource{handlers: map[string][]Handler{}}).RunOnce(context.Background())

	assert.Empty(t, store.outcomes, "no failure is counted")
}

func TestRunOnceFailsEventsWhenHandlersAreUnavailable(t *testing.T) {
	store := &fakeStore{due: []Event{{ID: 1, Type: "x"}}}

	newWorker(store, fakeSource{err: errors.New("bad config")}).RunOnce(context.Background())

	assert.Equal(t, Outcome{Failed: true}, store.outcomes[1])
}

func TestRunOnceStopsWhenListingFails(t *testing.T) {
	store := &fakeStore{listErr: errors.New("db down")}

	newWorker(store, fakeSource{}).RunOnce(context.Background())

	assert.Empty(t, store.outcomes)
}

func TestRunStopsOnCancelAfterOnePassAndPrune(t *testing.T) {
	store := &fakeStore{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	newWorker(store, fakeSource{}).Run(ctx)

	require.Equal(t, 1, store.pruned)
}
