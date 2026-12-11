# Constants

## Prefix = "notification."

Starts the type of every event that produces a notification. The convention replaces a list of notifying types: the outbox worker selects events by it, and the notifications file may configure only types that have it.

# Interfaces

## Renderer

1. RenderPlainText(ctx Context, event outbox.Event) (string, error)

Turns an event into plain, channel-neutral text. Each server provides the renderers of its own event types.

# Functions

## IsNotification(eventType string) bool

Return whether eventType starts with Prefix.

## ShortDateLayout = "06-01-02"

The layout of ShortDate.

## ShortDate(date Time) string

Return the date as `yy-mm-dd`, for example 26-12-07, the compact form notification texts use.

## LastAnnounced(date *Time) string

Return " Last announced " and the short date and a period, led by a space, for a date; return an empty string for nil. Renderers append it to the message of an all-time high.
