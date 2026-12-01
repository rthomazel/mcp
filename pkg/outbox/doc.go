// Package outbox is the events outbox: events recorded in the database, handled
// at least once by registered handlers with retries and backoff, and pruned.
package outbox
