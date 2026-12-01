package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/rthomazel/mcp/pkg/apperr"
)

var (
	// ErrEventNotFound is returned for an unknown event id.
	ErrEventNotFound = errors.New("event not found")
	// ErrEventNotRemovable is returned when removing an event that is neither given up on nor expired.
	ErrEventNotRemovable = errors.New("event is not given up on or expired")
)

// Store holds the events outbox.
type Store interface {
	// Record validates draft and inserts it into the outbox. With a subject,
	// an existing event of the same type and subject makes it a no-op
	// reporting created false. Returns ErrInvalidInput.
	Record(ctx context.Context, draft Draft) (created bool, err error)
	// ListDue returns up to limit events Event.Eligible accepts now whose type
	// starts with typePrefix (empty for any), oldest first. Returns
	// ErrInvalidInput for a non-positive limit.
	ListDue(ctx context.Context, typePrefix string, limit int) ([]Event, error)
	// SaveOutcome applies one handling pass in one transaction: merges
	// succeeded handler names, marks handled, or counts a failure with backoff
	// and gives up at the configured maximum failures (error log, and an
	// announcement event when the store has one). Returns ErrInvalidInput or ErrEventNotFound.
	SaveOutcome(ctx context.Context, id int64, outcome Outcome) error
	// Latest returns the most recently recorded event of the type whose
	// subject starts with subjectPrefix, empty for any, nil when there is none.
	Latest(ctx context.Context, eventType, subjectPrefix string) (*Event, error)
	// Remove deletes an event given up on or expired. Returns
	// ErrEventNotFound or ErrEventNotRemovable.
	Remove(ctx context.Context, id int64) error
	// Prune deletes fully handled events older than the configured retention
	// and returns how many.
	Prune(ctx context.Context) (int, error)
}

// Policy is how the outbox retries, expires and retains events. The
// values come from the server configuration.
type Policy struct {
	MaxFailures int           // failed attempts after which an event is given up on
	BackoffBase time.Duration // delay after the first failure; each further failure doubles it
	MaxAge      time.Duration // how long after it was recorded an event is still considered for handling
	Retention   time.Duration // how long after it was fully handled an event is kept
}

var typePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$`)

// Event is one row of the outbox. It is pending until ProcessedAt or GivenUpAt is set.
type Event struct {
	ID           int64
	Type         string
	Subject      *string
	Data         json.RawMessage
	Failures     int
	BackoffUntil *time.Time
	CreatedAt    time.Time
	ExpiredAt    time.Time
	ProcessedAt  *time.Time
	GivenUpAt    *time.Time
	HandledBy    []string
}

// Draft is an event to record.
type Draft struct {
	Type    string
	Subject *string // when set, at most one event of the type exists for the subject
	Data    json.RawMessage
}

// Outcome is what one pass did with one event.
type Outcome struct {
	Succeeded []string // handlers that succeeded in this pass
	Handled   bool     // every registered handler has now succeeded
	Failed    bool     // a handler failed, or none was registered for the type
}

// FailedData is the payload of the event announcing that an event was given up on. It
// never carries the failed event's own payload.
type FailedData struct {
	EventID    int64     `json:"event_id"`
	EventType  string    `json:"event_type"`
	RecordedAt time.Time `json:"recorded_at"`
	Failures   int       `json:"failures"`
}

// Handler is one side effect attached to one event type. Name is
// persisted in Event.HandledBy, so it is stable. Delivery is at least once.
type Handler interface {
	Name() string
	Handle(ctx context.Context, event Event) error
}

// Handlers returns the handlers registered for an event type; none means
// no handler is registered. A function and not a map, since the set of types a
// source covers can be open.
type Handlers func(eventType string) []Handler

// HandlerSource provides the handlers for each event type, read fresh on
// every pass so configuration changes apply without a restart.
type HandlerSource interface {
	Handlers(ctx context.Context) (Handlers, error)
}

// ValidType reports whether eventType is dot-separated lowercase words.
func ValidType(eventType string) bool {
	return typePattern.MatchString(eventType)
}

// Validate mirrors the events table checks.
func (d Draft) Validate() error {
	if !ValidType(d.Type) {
		return fmt.Errorf("%w: invalid event type %q", apperr.ErrInvalidInput, d.Type)
	}

	if d.Subject != nil && strings.TrimSpace(*d.Subject) == "" {
		return fmt.Errorf("%w: event subject is blank", apperr.ErrInvalidInput)
	}

	if len(d.Data) > 0 {
		var object map[string]json.RawMessage
		if err := json.Unmarshal(d.Data, &object); err != nil || object == nil {
			return fmt.Errorf("%w: event data is not a JSON object", apperr.ErrInvalidInput)
		}
	}

	return nil
}

// Validate rejects an outcome that is both handled and failed.
func (o Outcome) Validate() error {
	if o.Handled && o.Failed {
		return fmt.Errorf("%w: event outcome is both handled and failed", apperr.ErrInvalidInput)
	}

	return nil
}

// Backoff is the delay after the given number of failures, doubling from BackoffBase.
func (p Policy) Backoff(failures int) time.Duration {
	if failures < 1 {
		return 0
	}

	return p.BackoffBase << (failures - 1)
}

// Eligible reports whether the event is due for a handling pass at now.
func (e Event) Eligible(now time.Time) bool {
	if e.ProcessedAt != nil || e.GivenUpAt != nil || e.Expired(now) {
		return false
	}

	return e.BackoffUntil == nil || !e.BackoffUntil.After(now)
}

// Expired reports whether the event was not fully handled before ExpiredAt.
func (e Event) Expired(now time.Time) bool {
	return e.ProcessedAt == nil && !e.ExpiredAt.After(now)
}
