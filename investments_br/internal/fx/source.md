# Constants

hitTTL = 1 hour and missTTL = 5 minutes, how long a rate and a failure are kept.

# Types

## Source

1. provider FXProvider
2. currency string
3. clock func() Time
4. cache map[Time]entry, by date; an entry has the rate, nil for a failure, and when it expires

Gives the monitors the rate to keep in their events, kept for a while so the monitors of one run share a request. It never fails: no rate is nil and the event is recorded without one.

# Functions

## NewSource(provider FXProvider, currency string) \*Source

Build a Source of USD or EUR. A nil provider, an empty currency or NONE gives a Source that never has a rate.

## Source.Enabled() bool

Whether the source can have a rate: it exists, has a provider and a currency other than NONE.

## Source.Rate(ctx Context, date Date) \*FXRate

1. If the source is not enabled, return nil.
2. If an unexpired entry for the date exists, return its rate.
3. Fetch the rate of the currency on the date from the provider.
4. If it fails, log a warning without the key, keep the failure for missTTL and return nil.
5. Keep the rate for hitTTL and return it.

Safe for concurrent use, since the monitors run at the same time.
