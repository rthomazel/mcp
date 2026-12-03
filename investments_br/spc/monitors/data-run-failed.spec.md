---
id: 2026-12-02-brazil-monitor-data-run-failed
type: spec
summary: Monitor that notifies the operator when the latest rates, prices or snapshots run failed, or could not refresh everything.
author: Thom
created: 2026-12-02
agents: claude
---

# Monitor: data run failed

## Description

This server has three jobs that feed everything else: the rates, the prices and the snapshots. Each logs its runs in
the updates log. This monitor, on the mechanism of 2026-12-02-brazil-notifications, tells the operator when the latest
run of one of them did not end well, so a source that went away is noticed the next morning and not when a figure is
wrong.

## Concepts

**Latest run.** The newest row of the updates log of a data type.

**Bad run.** A run whose status is failed, for any of the three data types, or incomplete for the rates and the prices:
an index or an instrument that could not be refreshed. An incomplete snapshots run is not bad here, since it counts
holdings with reasons they cannot be trusted, which have their own monitors and are shown by `get_portfolio`.

## Behavior

The monitor runs at the monitor time and judges the latest run of each of the three data types.

- For a data type whose latest run is bad, it records one data run failed event, unless one exists for that data type
  and the date of the run. The subject of the event is the data type and the date the run started, in the market timezone.
- It records nothing for a data type whose latest run completed, or that has no run yet.

A run is announced once however often it is judged, and a source that keeps failing announces again each day, since each
day's run has its own date. When the job has not run at all, the old latest run is judged again and records nothing new:
that case is the snapshot incomplete monitor's for snapshots, and the status check's for the others.

The message names the data type, the status, when the run started, the records it stored, the range of dates it covered,
the provider, and the error text of the updates log, which carries no credential.

The monitor is named `data.run_failed` and takes no settings.

## Acceptance criteria

- A failed prices run of today records one event for prices and today's date; judging again records nothing; the next
  day's failed run records another.
- An incomplete rates or prices run records an event; an incomplete snapshots run records nothing; a failed snapshots
  run records one.
- A completed latest run records nothing, whatever ran before.
- With no runs at all, nothing is recorded.
- With no enabled entry, nothing is recorded.

## Refs

- spc/notifications/spec.md, spc/rates/spec.md, spc/prices/spec.md, spc/snapshots/spec.md
