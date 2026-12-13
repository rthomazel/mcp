---
id: 2026-12-02-brazil-notifications
type: spec
summary: The event outbox, the notification worker, Telegram delivery, the monitors mechanism and its configuration for the Brazil server, with amounts in BRL and a foreign currency fetched from Tiingo for the tools and kept in each event.
author: Thom
created: 2026-12-02
updated: 2026-12-11
agents: claude
---

# Notifications

## Description

The Brazil server tells the operator when something meaningful happens, without being asked. It does so with the
same mechanism as the US server, whose pieces already live in the shared module: a generic event outbox, a retrying
worker, a notification handler over channels (Telegram first), and scheduled monitors that record events from the state
the other jobs left. This spec says what the Brazil server adds to that: its own settings, selection of instruments by
id, a foreign currency for the amounts in messages, and the status and removal of failed events. Stage 10 of the plan
2026-11-29-brazil-portfolio-plan, under the spec 2026-11-29-brazil-portfolio. The mechanism is specified in
2026-11-21-notifications and 2026-11-22-monitors-configuration of the US server, and is not repeated here.

## Concepts

**As the US server.** Event, event type (a `notification.` prefix for events that produce a message), outbox, handler,
backoff, give-up, expiry, retention, monitor, interval and the monitors and notifications files are as the US specs
define them. The `events` table is already in the initial schema of this server, so there is no migration.

**Monitor time.** One run time of day for every monitor, in the market timezone: 09:00 by default, the same moment as the
US server's 09:00 Eastern runs, once the rates (08:00), prices (19:00 the evening before) and snapshots (20:00 the
evening before) are settled. A monitor judges the state it finds and does not know when the other jobs ran.

**Instrument selection.** A monitor that watches instruments takes `instruments`, a non-empty list of instrument ids
without repeats, and `held_instruments`, true or false and false by default, which adds the instruments with a holding on
the latest snapshot date that the monitor can judge (a monitor of prices means marked instruments, since only they have
prices). Both may be given, and an instrument that is listed and held is watched once. A monitor whose entry says held by
default watches the holdings when it has neither setting; one that has no such default needs at least one of them. The word
`held` is not a list and makes the file invalid. An id that is not registered, or that the monitor cannot judge, is logged
as a warning on each run. Ids are the ones the tools take. The US server takes the same two settings with tickers.

**Foreign currency.** The currency the tools also show amounts in, beside BRL: `USD` (the default), `EUR`, or none. It is
for display only, never for a calculation, a threshold or a stored figure, which stay in BRL. Messages do not show it: the
conversion was noise in a notification, so every amount in a message is BRL alone, written the Brazilian way
(`R$ 12.345,67`). Each event still keeps the rate of its day.

**Rate.** BRL per one unit of the foreign currency, the close of the latest day on or before the day the event is
recorded for. Tiingo serves USD/BRL daily; it does not serve EUR/BRL, so the EUR rate is the USD/BRL close times the
EUR/USD close of the same day. The rate is fetched when a monitor records an event, once per run for every event of the
run, and kept in the event's data with its currency and date: an event keeps what it was recorded with, so a retried or
late delivery shows the same figures. The read tools `get_portfolio` and `get_snapshots` show their figures in the same
currency at the same close, fetched when they are called (see the valuation spec).

## Behavior

### Events and delivery

The outbox, the worker and the Telegram channel behave as in the US spec. The worker polls for events whose type starts
with `notification.`, hands each to the handlers of the notifications file, retries with doubling backoff, gives up
after the configured failures, expires after the configured age and prunes fully handled events after the retention.
A delivery that is given up on records a `notification.failed` event, which never carries the failed event's own data.
Types without a notification entry are delivered with a warning to the log, as in the US spec.

### Messages

Every message is plain text built by a renderer from the event alone, so it needs no store. Amounts of the event are
BRL, and a renderer shows them as BRL alone. Messages are short and write every date as `yy-mm-dd`. Percents print to
one decimal and amounts to cents, and events keep the exact figures. A missing rate never stops an event being recorded
or delivered.

### Monitors

A monitor behaves as the US monitor mechanism defines: it is named in the monitors file by the event type without the
prefix, validates its settings when the file loads, records at most one event per subject and runs only when its entry
is enabled. The file is read on every run. Every monitor is scheduled daily at the monitor time, with the monitor
timeout, and a failing monitor stops neither its schedule nor the others.

The file has the same format as the US server's (a version and a map of monitors with their settings), with these
differences: `instruments` and `held_instruments` are the selection above, and a setting that names an instrument takes its id.

### Status and removal

`get_status` also reports the events given up on, each with the id `remove_event` takes, and, apart from the verdict,
the expired events that were never handled. Events given up on make the verdict unhealthy. `remove_event` removes one
such event, the given-up or expired ones only, and never resends it; a problem that is still unresolved can be announced
again by its monitor. It is destructive and not idempotent. The other change the agent can make to the outbox is the events a monitor records
when run for real with `run_monitor`; see spc/monitors/run-monitor.spec.md.

### Settings

From the environment of the service, plain names as the other settings of this server:

| Setting | Default | Meaning |
|---|---|---|
| `NOTIFICATIONS_CONFIG_FILE` | none | the notifications file; none means notifications are unconfigured |
| `MONITORS_CONFIG_FILE` | none | the monitors file; none means no monitor runs |
| `TELEGRAM_BOT_TOKEN` | none | the bot token, the only credential of the channel |
| `MONITORS_RUN_TIME` | 09:00 | time of day every monitor runs, in the market timezone |
| `MONITOR_TIMEOUT` | 2m | deadline of one monitor run |
| `FOREIGN_CURRENCY` | USD | USD, EUR or NONE |
| `TIINGO_API_KEY` | none | key for the rate; without it the tools show no foreign currency and events keep no rate |
| `EVENT_MAX_FAILURES` | 10 | failed attempts after which an event is given up on |
| `EVENT_BACKOFF_BASE` | 30s | delay after the first failure, doubled for each further one |
| `EVENT_MAX_AGE` | 168h | age after which an unhandled event is expired |
| `EVENT_RETENTION` | 8760h | how long a handled event is kept |
| `WORKER_POLL_INTERVAL` | 30s | how often the worker looks for due events |
| `WORKER_PRUNE_INTERVAL` | 24h | how often handled events past retention are deleted |
| `WORKER_BATCH_LIMIT` | 100 | events handled per poll |
| `WORKER_HANDLER_TIMEOUT` | 30s | deadline of one delivery |

## Errors

- A malformed monitors or notifications file is invalid as a whole, as in the US spec: with no earlier valid content,
  every monitor is disabled and the error is logged.
- A foreign currency other than USD, EUR or NONE, or a duration that does not parse, stops the server at start.
- Removing an event that is not given up or expired, or that does not exist, is refused with the outbox errors, shown
  to the caller as they are.

## Non-goals

- Converting any stored figure or threshold: the currency is display only, and a monitor never uses a rate.
- A foreign exchange history or a table of rates: the rate is fetched and kept in the event.
- A tool that handles a stock split, so unadjusted closes can be corrected. The instrument monitors read unadjusted
  closes, since the operator holds few Brazilian securities and splits are rare; a tool to register a split is a
  later piece, noted in the plan.

## Open questions

- Whether the Tiingo client moves to the shared module, since the US server has its own.

## Refs

- investments_us/spc/notifications/spec.md and investments_us/spc/monitors/configuration.spec.md: the mechanism
- spc/tools/spec.md: `get_status` and the tools around it
- spc/monitors: the monitors
