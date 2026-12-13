---
id: 2026-12-02-brazil-monitor-report-stale
type: spec
summary: Monitor that notifies the operator when the reported value of a manual or credit holding has not been updated for a configured number of days.
author: Thom
created: 2026-12-02
updated: 2026-12-11
agents: claude
---

# Monitor: report stale

## Description

A manual holding, and a credit security with a curve and market pair, have no source: their value is whatever the operator
last reported. The valuation flags a report that is too old, but only when asked. This monitor, on the notification
mechanism of 2026-12-02-brazil-notifications, reminds the operator to update it.

## Concepts

**Holding with reports.** An instrument held on the day judged whose valuation method is manual. Holdings valued by a price or an accrual have no reports and are not judged.

**Age.** The days from the date of the latest report to today, in the market timezone. A holding with no report yet has the
age of its first lot.

**Interval.** The least time between two reminders for a holding, seven days by default, measured from the date of its last
event, so a holding that stays stale is reminded weekly and not daily.

## Behavior

The monitor runs at the monitor time.

- For every holding with reports whose age is at least `days` and with no event less than the interval before today, it
  records one report stale event. The subject is the instrument id and today's date.
- It records nothing otherwise.

The message names the instrument, the date and value of its latest report, in BRL, and how many
days ago it was, and says to update it with record_value.

### Configuration

Named `report.stale`, it records `notification.report.stale`:

```yaml
monitors:
  report.stale:
    days: 10                     # optional, 10 days by default
    interval: 7d                 # optional, 7 days by default
    held_instruments: true       # optional, held by default when neither setting is given
    instruments: [4, 7]          # optional, a list of ids
```

- `days` is a positive integer, `interval` a duration written with a unit.
- `held_instruments` and `instruments` are the selection of the notifications spec; with neither, the held ones.
- Any other key is invalid, whether or not the entry is disabled.

## Acceptance criteria

- A manual holding last reported 12 days ago records one event today; the next day records nothing; after seven days it
  records another while still stale.
- Reporting a new value ends the reminders. A holding priced by a source or accrued records nothing.
- A holding with no report yet is judged by the age of its first lot.
- A non-positive `days`, a bad interval or an unknown key makes the file invalid.
- With no enabled entry, nothing is recorded.

## Refs

- spc/notifications/spec.md, spc/valuation/spec.md, spc/tools/spec.md (`record_value`)
