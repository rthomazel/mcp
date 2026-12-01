package notify

import (
	"context"
	"strings"

	"github.com/rthomazel/mcp/pkg/outbox"
)

// Prefix starts the type of every event that produces a notification. The
// convention replaces a list: the outbox worker selects by it, and the
// notifications file may configure only types that have it.
const Prefix = "notification."

// IsNotification reports whether the event type produces a notification.
func IsNotification(eventType string) bool {
	return strings.HasPrefix(eventType, Prefix)
}

// Renderer turns an event into plain, channel-neutral text.
type Renderer interface {
	RenderPlainText(ctx context.Context, event outbox.Event) (string, error)
}
