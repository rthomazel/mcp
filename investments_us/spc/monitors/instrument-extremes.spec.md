---
id: 2026-11-23-monitor-instrument-extremes
type: spec
summary: Two monitors on instrument prices, drawdown from the all-time high in configured steps and new all-time highs spaced by a configured number of days.
author: Thom
created: 2026-11-23
updated: 2026-12-11
agents: claude
---

# Monitors: instrument drawdown and instrument all-time high

## Description

The instrument counterparts of the portfolio drawdown and portfolio all-time high monitors, built on
the same monitor mechanism and configured in the monitors configuration. They watch the
price series of chosen instruments instead of the securities value, with the same rules,
so one description covers both. They are two monitors with separate entries because an
operator may want one without the other.

## Concepts

**Series.** An instrument's daily adjusted closes over every stored price, from the earliest,
which is the start of its backfilled history. Adjusted close is used so a split or a dividend
is never a fall. An all-time high is the highest value of the series, the earliest date
winning a tie.

**Drawdown, increment, level, crossing, new high and interval.** As defined for the portfolio
drawdown and portfolio all-time high monitors, applied to an instrument's series instead of the
securities value. A level is announced per instrument, and a crossing and an interval are
tracked per instrument.

**Selection.** The instruments a monitor watches: the listed tickers and, when held_instruments is
true, every instrument with an active position on the latest completed snapshot date. An instrument
that is both listed and held is watched once.

## Behavior

Both monitors run daily at 7:00 AM Eastern and judge each selected instrument on the latest
price date of the store. An instrument with no price on that date is skipped.

### Instrument drawdown

- For the deepest level the instrument's drawdown is at or below, it records one instrument
  drawdown event unless one exists for that instrument, level and crossing. The subject of
  the event is the instrument, the level and the crossing date. Shallower levels are not
  announced.
- It records nothing for an instrument shallower than the first level or with no prices.

Each level is announced once per stay below it, as for the portfolio drawdown: a recovery above
a level clears it, a new high clears all levels, a fall past several levels in a day announces
the deepest, and weekends judge the same date again and record nothing new. Changing the
increment keeps levels that are still multiples of it. Enabling the monitor while an instrument
is already below levels announces the deepest, one message.

The message is short and has the wording of the Brazil server's, through pkg/notify: the instrument, its last adjusted close
with its date, the drawdown, the high with its date, and the level with the date the stay at it began, as in
`SOXX closed at $135.55 26-12-07, -37.9% drawdown from $218.19 26-06-22. Below -36% since 26-11-02.` Dates are
written `yy-mm-dd`. The all-time high message follows the same style, as in
`SOXX closed at all-time high $230.10 26-12-07, +5.4% over $218.19 26-06-22.`

### Instrument all-time high

- When the latest date is a new high of the instrument and no instrument ATH event exists
  for it dated less than the interval before that date, it records one instrument ATH event.
  The subject of the event is the instrument and the date.
- It records nothing otherwise, and an instrument's first price is not a new high.

The message names the instrument, the date, the new adjusted close, the previous high with
its date and the percent above it, and the date of the last announced high for the
instrument.

### Configuration

The monitors are named instrument.drawdown and instrument.ath and record
notification.instrument.drawdown and notification.instrument.ath.

```yaml
monitors:
  instrument.drawdown:
    increment_pct: "5"
    held_instruments: true       # optional, false by default
    instruments: [QQQ, SPY]      # optional with held_instruments, a list of tickers
  instrument.ath:
    interval: 15d                # optional, 15 days by default
    held_instruments: true
    instruments: [QQQ, SPY]
```

- `increment_pct` is required for instrument.drawdown, a positive decimal written as quoted
  text.
- `interval` is a duration as the duration spec defines it, written with a unit, so a bare number
  is invalid.
- `held_instruments` is a true or false value, false by default.
- `instruments` is a non-empty list of tickers without repeats. It is required unless
  held_instruments is true, so a monitor always watches something. The word held is not a ticker
  list and makes the file invalid.
- Any other setting is invalid, whether or not the entry is disabled. A ticker that is not
  registered is logged as a warning on each run.

## Acceptance criteria

- With an increment of 5, an instrument that falls from its high to -11 records its -10
  event once, without a -5 event; later days at or below those levels record nothing; after a recovery above
  -5 and a new fall to -5, the -5 level is announced again.
- A split or a dividend does not change the drawdown.
- With the default interval, an instrument's new highs on consecutive days record one event;
  a new high fifteen or more days after the announced one records another; instruments are
  spaced independently.
- With held_instruments true, an instrument bought later is watched from its next run, and one
  sold is not. An instrument both listed and held records one event, not two.
- With held_instruments true and no list, only the holdings are watched; with it false and no list,
  the monitors file is invalid.
- A missing or non-positive increment, an empty list, a repeated ticker, an interval that is not a valid duration
  or an unknown key makes the monitors file invalid, as does a held_instruments that is not true or false
  and the former `instruments: held`.
- With no enabled entry, nothing is recorded.

## Decisions

- One spec for two monitors that differ only in what they announce.
- Holdings are a separate true or false setting rather than a magic word in the list, so the list stays
  plain tickers and the market ETFs can be listed beside the holdings.
- The same level and interval semantics as the portfolio monitors, so the operator learns the
  behavior once.

## Risks

- The provider may restate adjusted history, for example after a dividend. A restated series
  can move a crossing date and announce a level again. The series is read as stored; the
  effect is expected to be rare.

## Refs

- Related: 2026-11-21-notifications, the outbox and monitor mechanism this uses.
- Related: 2026-11-22-monitors-configuration, the file that turns them on.
- Related: 2026-11-23-monitor-portfolio-extremes, whose levels, crossings and interval they follow.
