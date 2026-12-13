---
id: 2026-12-02-brazil-monitor-instrument-extremes
type: spec
summary: Two monitors on instrument prices, drawdown from the all-time high in configured steps and new all-time highs spaced by a configured number of days.
author: Thom
created: 2026-12-02
updated: 2026-12-11
agents: claude
---

# Monitors: instrument drawdown and instrument all-time high

## Description

The Brazil counterparts of the US monitors, on the notification mechanism of 2026-12-02-brazil-notifications. They watch
the price series of marked instruments with the same rules as 2026-11-23-monitor-instrument-extremes, so one description
covers both. They are two monitors with separate entries.

## Concepts

**Series.** The stored unadjusted closes of a listed instrument, or the quotas of a fund, from the earliest stored price.
An all-time high is the highest value, the earliest date winning a tie. Unadjusted closes make a split look like a fall;
the operator accepts this, as in the price volatility monitor.

**Drawdown, increment, level, crossing, new high, interval.** As the US spec defines them over an instrument's series.

**Selection.** `held_instruments` for every marked instrument with a holding on the latest snapshot date and a price
series, and `instruments`, a list of instrument ids, as the notifications spec defines them. One of the two is required.

## Behavior

Both run at the monitor time and judge each selected instrument on its latest price date.

- Instrument drawdown records one `instrument.drawdown` event for the deepest level the drawdown is at or below, unless one
  exists for the instrument, level and crossing. The subject is the instrument id, the level and the crossing date.
- Instrument all-time high records one `instrument.ath` event when the latest date is a new high and no such event exists
  for the instrument dated less than the interval before it. The subject is the instrument id and the date. A first price
  is not a new high.

The messages name the instrument and the figures as the US spec lists them, in the same short style: dates as `yy-mm-dd` and every amount in BRL alone, as in `Fund closed at R$ 1,91 26-12-07, -7.0% drawdown from R$ 2,06 26-10-09. Below -4% since 26-10-26.`

### Configuration

```yaml
monitors:
  instrument.drawdown:
    increment_pct: "5"
    instruments: [4, 7]
  instrument.ath:
    interval: 15d
    held_instruments: true
```

Settings and validation as the US spec, with ids for tickers.

## Acceptance criteria

As the US spec with ids for tickers, and a fund's quota series judged the same way.

## Refs

- spc/notifications/spec.md, spc/prices/spec.md
- investments_us/spc/monitors/instrument-extremes.spec.md
