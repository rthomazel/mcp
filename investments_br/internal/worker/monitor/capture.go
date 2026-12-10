package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

// separator keeps an event type and its subject apart in a key; neither contains a NUL.
const separator = "\x00"

// EventSource is the events outbox with the existence check of the Postgres outbox.
type EventSource interface {
	domain.EventStore
	// Recorded reports whether an event of the type and subject exists.
	Recorded(ctx context.Context, eventType, subject string) (bool, error)
}

// CapturingEvents is the events store the monitors are built with. It is the outbox itself until a run on demand puts
// a capture on the context, so the scheduled runs are unchanged and a monitor needs no knowledge of either.
type CapturingEvents struct {
	domain.EventStore

	source EventSource
}

// NewCapturingEvents wraps the outbox.
func NewCapturingEvents(source EventSource) *CapturingEvents {
	return &CapturingEvents{EventStore: source, source: source}
}

// capture collects the events one run on demand records, or in a dry run would record.
type capture struct {
	dryRun bool

	mu     sync.Mutex
	events []domain.RunEvent
	seen   map[string]bool
}

type captureKey struct{}

// withCapture puts a new capture on the context.
func withCapture(ctx context.Context, dryRun bool) (context.Context, *capture) {
	c := &capture{dryRun: dryRun, seen: map[string]bool{}}

	return context.WithValue(ctx, captureKey{}, c), c
}

// Record is the outbox's Record, or, in a run on demand, the same recording or its dry run collected for the result.
func (e *CapturingEvents) Record(ctx context.Context, draft domain.DraftEvent) (bool, error) {
	c, ok := ctx.Value(captureKey{}).(*capture)
	if !ok {
		return e.EventStore.Record(ctx, draft)
	}

	if c.dryRun {
		return c.dry(ctx, e.source, draft)
	}

	created, err := e.EventStore.Record(ctx, draft)
	if err != nil {
		return false, err
	}

	c.add(draft, created)

	return created, nil
}

// dry judges the draft as the outbox would, without storing it. A subject the run has already listed is not new
// again, as with a real run.
func (c *capture) dry(ctx context.Context, source EventSource, draft domain.DraftEvent) (bool, error) {
	if err := draft.Validate(); err != nil {
		return false, err
	}

	isNew := true

	if draft.Subject != nil {
		key := draft.Type + separator + *draft.Subject

		c.mu.Lock()
		listed := c.seen[key]
		c.mu.Unlock()

		if listed {
			isNew = false
		} else {
			recorded, err := source.Recorded(ctx, draft.Type, *draft.Subject)
			if err != nil {
				return false, fmt.Errorf("looking up the event: %w", err)
			}

			isNew = !recorded

			c.mu.Lock()
			c.seen[key] = true
			c.mu.Unlock()
		}
	}

	c.add(draft, isNew)

	return isNew, nil
}

// add lists an event of the run.
func (c *capture) add(draft domain.DraftEvent, isNew bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.events = append(c.events, domain.RunEvent{
		Type: draft.Type, Subject: draft.Subject, Data: json.RawMessage(append([]byte(nil), draft.Data...)), New: isNew,
	})
}
