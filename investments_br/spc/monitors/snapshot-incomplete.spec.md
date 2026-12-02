---
id: 2026-12-02-brazil-monitor-snapshot-incomplete
type: spec
summary: Monitor that notifies the operator when the business day before today has no snapshot although something was held.
author: Thom
created: 2026-12-02
agents: claude
---

# Monitor: snapshot incomplete

## Description

The snapshot counterpart of the US monitor of the same name, on the notification mechanism of
2026-12-02-brazil-notifications. It tells the operator when the daily snapshot job has not produced the snapshots of the
latest business day it should have.

## Behavior

The monitor runs at the monitor time and judges the latest business day before today, the day `get_status` expects
snapshots through, since today's are written in the evening.

- When something was held by that day, meaning the first lot is on or before it, and no snapshot is stored for it, it
  records a snapshot incomplete event, unless one exists for that date.
- It records nothing when the day has snapshots, when nothing was held yet, or when there are no lots.

A day that has snapshots with reasons they cannot be trusted is not unresolved: those reasons belong to the holdings
(a stale report, a missing rate) and are shown by `get_portfolio` and announced by their own monitors. This one is about
the job not having run or not having saved.

A date that stays unresolved is announced once however often it is judged; removing the event announces it again. The
message names the date and, when the updates log has a snapshots run for it, how that run ended: its status, its error
and the records it saved. When it has none, the message says no run was recorded, which covers a job that did not run.

The monitor is named `snapshot.incomplete` and takes no settings.

## Acceptance criteria

- With a lot opened and no snapshot for the previous business day, one event is recorded for that date, and the message
  names the date; running again records nothing.
- With the snapshots of that day stored, with nothing held yet, or with no lot, nothing is recorded.
- A snapshot row with reasons counts as stored.
- After the event is removed, a still unresolved day is announced again.
- With no enabled entry, nothing is recorded.

## Refs

- spc/notifications/spec.md, spc/snapshots/spec.md
- investments_us/spc/monitors/snapshot-incomplete.spec.md
