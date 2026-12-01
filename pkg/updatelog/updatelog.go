package updatelog

import (
	"context"
	"fmt"
	"time"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/listing"
)

// Update statuses. The running status exists in the schema but is unused: an
// outcome is recorded once, when the run ends.
const (
	StatusCompleted  = "completed"
	StatusIncomplete = "incomplete"
	StatusFailed     = "failed"
)

// Update is one row of the updates log. The data types are each server's own.
type Update struct {
	ID             int64   // zero for an update not yet stored
	Provider       *string // nil for runs that call no provider
	DataType       string
	StartedAt      time.Time
	CompletedAt    time.Time
	Status         string
	RecordsUpdated int
	ErrorMessage   string
	DateFrom       *decimal.Date
	DateTo         *decimal.Date
	Reason         string
}

// Filter selects updates log rows.
type Filter struct {
	DataType string // empty for any
	Status   string // empty for any
	Limit    int    // zero means listing.DefaultLimit, capped at listing.MaxLimit
}

// Store holds the updates log.
type Store interface {
	// Record appends one row to the updates log. Returns ErrInvalidInput.
	Record(ctx context.Context, update Update) error
	// List returns updates log rows, newest first, limited. Returns ErrInvalidInput.
	List(ctx context.Context, filter Filter) ([]Update, error)
}

// ValidStatus reports whether value is an update status.
func ValidStatus(value string) bool {
	return value == StatusCompleted || value == StatusIncomplete || value == StatusFailed
}

// Validate checks the status and the limit.
func (f Filter) Validate() error {
	if f.Status != "" && !ValidStatus(f.Status) {
		return fmt.Errorf("%w: unknown update status %q", apperr.ErrInvalidInput, f.Status)
	}

	return listing.ValidateLimit(f.Limit)
}

// ResolvedLimit applies the default and the cap to Limit.
func (f Filter) ResolvedLimit() int { return listing.ResolveLimit(f.Limit) }

// Validate mirrors the updates table checks that do not depend on the server.
func (u Update) Validate() error {
	if !ValidStatus(u.Status) {
		return fmt.Errorf("%w: unknown update status %q", apperr.ErrInvalidInput, u.Status)
	}

	if u.CompletedAt.Before(u.StartedAt) {
		return fmt.Errorf("%w: update completed before it started", apperr.ErrInvalidInput)
	}

	return nil
}
