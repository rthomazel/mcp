---
id: 2026-12-02-brazil-snapshots
type: spec
summary: Daily snapshots of every holding's value, written idempotently by a scheduled job after the prices, rebuildable for any range, and logged in the updates log.
author: Thom
created: 2026-12-02
agents: claude
---

# Snapshots and ingestion

## Description

A snapshot is the value of a holding on a business day as the server calculated it then: units, gross, estimated
tax, net, market value, the date of the value it rests on, and why it cannot be trusted when it cannot. A daily job
writes them after the rates and the prices are in, so the history of the portfolio can be read without being worked
out again. Stage 9 of the plan 2026-11-29-brazil-portfolio-plan, under the spec 2026-11-29-brazil-portfolio, on the
valuation spec 2026-12-01-brazil-valuation and the tax spec 2026-12-02-brazil-tax.

## Concepts

**Snapshot.** One row per holding per business day: the valuation of that day. The business day is the one of the
national fixed income calendar. A holding is in the snapshots from the day its first lot opened.

**Carried forward.** A snapshot whose value rests on a price or report older than the day, or repeated by the
source, is flagged, as in the valuation.

**Incomplete.** The reasons a value cannot be trusted as it stands, from the valuation, kept with the row so a
snapshot is never silently wrong. A holding with no source value at all has a row with no gross value.

## Behavior

### Storing

Saving the snapshots of a business day is idempotent: a row for a holding and business day already stored is replaced
only when a column differs, and the count returned is what changed. A date that is not a business day is refused. Snapshots are listed newest
first by holding and range, with a limit that defaults to 100 and is capped at 500.

### Ingestion

A daily job, at run times in the market timezone (default 20:00, after the prices job), brings the snapshots up to
today. It values every business day from the newest stored snapshot date less a lookback (default 7 calendar days),
or from the date of the first lot when there are none, up to today, and saves each day. The lookback rewrites recent
days, because a day's value changes when a late quota or a rate arrives. It logs one row in the updates log with data
type `snapshots`, the range and the rows changed. A completed row means every snapshot was complete, an incomplete
row counts the holdings with reasons and a failed row has the error. Nothing is written when there is no lot.

### Rebuilding

A rebuild takes a range of dates and values and saves every business day in it the same way, to correct history after
a rule or a price changed. It logs its own update with the reason `rebuild`. A range with no business day is an error.

### Schema

The `snapshots` table gains `incomplete` (the reasons, one per line, null when none), and its gross value may be null
for a holding with no source value.

## Errors

- Invalid input, wrapping the reason, for a snapshot date that is not a business day, a reversed range or a negative limit.

## Non-goals

- Value history charts and the MCP tools that read snapshots: the MCP surface stage.
- Snapshots on days that are not business days.
- Monitors and notifications over snapshots: stage 10.

## Open questions

- Whether 20:00 is late enough for the day's CVM quota, which arrives a business day after; the lookback fixes it
  the next day.
- Whether the history should be kept a calendar day at a time for the combined view with the US server.

## Refs

- spec: 2026-11-29-brazil-portfolio
- spec: 2026-12-01-brazil-valuation
- spec: 2026-12-02-brazil-tax
- plan: 2026-11-29-brazil-portfolio-plan
