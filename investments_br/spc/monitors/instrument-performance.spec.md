---
id: 2026-12-02-brazil-monitor-instrument-performance
type: spec
summary: Monitor that notifies the operator when an instrument over or underperforms a benchmark by a configured number of percentage points over a window.
author: Thom
created: 2026-12-02
updated: 2026-12-11
agents: claude
---

# Monitor: instrument performance

## Description

The operator wants to know which instruments are beating or lagging what they should be compared to. Absolute moves do not
say that: a fund up two percent in a month is good news against a flat benchmark and bad news against one up five. This
monitor, on the notification mechanism of 2026-12-02-brazil-notifications, judges an instrument's return over a window
against a benchmark and announces a gap in either direction.

## Concepts

**Window.** A duration, thirty days by default, ending on the latest price date of the instrument.

**Return.** The percent change of the instrument's stored price (the unadjusted close of a listed instrument, the quota of
a fund) from the last price date on or before the window's start to the latest price date. The price does not include what
a listed instrument paid out, and is not adjusted for splits; the operator accepts this. It is a price return, not an
investment return.

**Benchmark.** One of:

- An index of the rates the server stores, `CDI`, `SELIC` or `IPCA`. Its return is the growth over the same dates, as the
  valuation works it out: a daily index compounded over the business days of the window, IPCA over its monthly figures.
  The result is a percent. A window missing a rate is not judged and is logged.
- Another instrument by id, whose return is worked out as above over the same dates.

**Spread.** The instrument's return minus the benchmark's, in percentage points.

**Interval.** The least time between two announcements for an instrument, seven days by default, from the date of its last
event. Windows overlap, so the interval is what stops one gap from being announced every day.

## Behavior

The monitor runs at the monitor time and judges the latest price date of each entry's instrument.

- Inside the interval since the instrument's last event date, it records nothing for it.
- It records one instrument performance event when the spread is at least the entry's threshold in a direction the entry
  watches: up for outperformance, down for underperformance. The subject is the instrument id, the date and the direction.
- It records nothing otherwise, for an instrument or a benchmark with no price on or before the window's start, or a window
  with a missing rate, which are logged at info level.

The message names the instrument, the window, both returns, the spread in points and the latest price in BRL, and says the
returns exclude payouts. It shows neither the window dates nor the threshold. The wording is the renderer's.

### Configuration

Named `instrument.performance`, it records `notification.instrument.performance`:

```yaml
monitors:
  instrument.performance:
    window: 30d
    interval: 7d
    instruments:
      - instrument: 4
        benchmark: CDI           # CDI, SELIC, IPCA, or an instrument id
        spread_pct: "2"
        direction: both          # optional: up, down or both
      - instrument: 7
        benchmark: 4
        spread_pct: "5"
```

- `window` and `interval` are durations written with a unit, applying to every entry.
- `instruments` is a non-empty list; an instrument appears at most once. `instrument` is an id of a marked instrument.
- `benchmark` is required: an index name, or the id of another marked instrument, not the instrument itself.
- `spread_pct` is a positive decimal written as quoted text.
- Any other key, or an unknown direction, is invalid, whether or not the entry is disabled.

## Acceptance criteria

- With a window of 30d, a benchmark of CDI and a threshold of 2, an instrument up 4.1 percent while the CDI grew 1.0 over the
  same dates records one event, for the instrument, date and up; judging again records nothing.
- An instrument down 1.5 percent against a CDI of 1.0 (a spread of -2.5) records a down event when both directions are
  watched and nothing when only up is.
- Within the interval of an event, a gap that persists records nothing.
- A benchmark that is another instrument is judged over the same dates; a benchmark equal to the instrument, a threshold that
  is zero or negative, a repeated instrument or an unknown key makes the file invalid.
- A window that lacks a rate records nothing and is logged.
- With no enabled entry, nothing is recorded.

## Decisions

- A benchmark of an index uses the stored rates, so no new data is needed, and CDI is what a Brazilian fixed income
  position is measured against.
- Price return, not total return, since the dividends of a listed instrument are not stored.

## Refs

- spc/notifications/spec.md, spc/rates/spec.md, spc/valuation/spec.md, spc/prices/spec.md
