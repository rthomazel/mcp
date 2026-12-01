package monitors

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
	"github.com/rthomazel/mcp/pkg/outbox"
)

// LastEventDate is the date field of the payload of the latest event of the
// type whose subject starts with the prefix, nil when there is none.
func LastEventDate(ctx context.Context, events outbox.Store, eventType, subjectPrefix string) (*decimal.Date, error) {
	event, err := events.Latest(ctx, eventType, subjectPrefix)
	if err != nil {
		return nil, fmt.Errorf("reading latest %s event: %w", eventType, err)
	}

	if event == nil {
		return nil, nil //nolint:nilnil // no earlier event
	}

	var data struct {
		Date decimal.Date `json:"date"`
	}

	if err := json.Unmarshal(event.Data, &data); err != nil {
		return nil, fmt.Errorf("decoding latest %s event: %w", eventType, err)
	}

	return &data.Date, nil
}

// WithinInterval reports whether the last event is less than the interval
// before the latest date.
func WithinInterval(last *decimal.Date, interval duration.Duration, latest decimal.Date) bool {
	return last != nil && last.After(interval.Before(latest))
}
