---
id: 2026-12-02-brazil-monitor-price-volatility
type: spec
summary: Monitor that notifies the operator when an instrument's price move over a configured window of days is at least a configured number of standard deviations of its recent moves over that window.
author: Thom
created: 2026-12-02
updated: 2026-12-11
agents: claude
---

# Monitor: price volatility

## Description

The Brazil counterpart of the US monitor, on the notification mechanism of 2026-12-02-brazil-notifications. It tells the
operator when a marked instrument moved unusually far over a window, judged against how much it usually moves over the
same window, so two percent is news for a bond fund and noise for a stock.

## Concepts

As the US spec 2026-11-23-monitor-price-volatility defines them, with these differences:

**Series.** The stored unadjusted closes of a listed instrument, or the quotas of a fund. A quota already carries what a
fund pays, but the close of a listed instrument is not adjusted for splits and dividends, so a split looks like a move.
The operator holds few Brazilian securities and splits are rare, so this is accepted; a tool to register a split is a
later piece (see the notifications spec).

**Move, window, look-back, volatility, variation, interval.** As the US spec: the window is a duration (one day by
default) ending on the latest price date of the instrument, the move is the percent change from the close on or before
the window's start, the look-back defaults to three months or the window if longer, the volatility is the sample standard
deviation of same-length moves ending on each price date in the look-back (the judged move excluded), the variation is
the move over the volatility, and the interval (one day by default) is the least time between two announcements for an
instrument, from the date of its last event.

## Behavior

The monitor runs at the monitor time and judges the latest price date of each selected instrument.

- Inside the interval since the instrument's last event date, it records nothing for it.
- It records one price volatility event when the variation is at least the entry's threshold in a direction the entry
  watches. The subject is the instrument id, the date and the direction.
- It records nothing when the move is less than 0.2 percent, up or down, however many standard deviations it is.
- It records nothing otherwise, for an instrument with fewer than 20 moves in the look-back, or with zero volatility, which
  are logged at info level.

The message names the instrument, the window, the move, the variation in standard deviations, the usual move with the
look-back, and the close in BRL, as in `BOVA11 +2.4% over 1d, 2.40σ. Usual move +1.0%, 3mo. Close: R$ 125,00.`

### Configuration

Named `price.volatility`, it records `notification.price.volatility`:

```yaml
monitors:
  price.volatility:
    window: 1d
    interval: 1d
    lookback: 3mo
    instruments:
      - instrument: 4
        variation_std_dev: "2"
        direction: up
```

Settings and validation as the US spec, with `instrument` an instrument id.

## Acceptance criteria

As the US spec, with ids for tickers. In addition, a fund quota series is judged the same way, and an id that is not
marked is logged as a warning.

## Refs

- spc/notifications/spec.md, spc/prices/spec.md
- investments_us/spc/monitors/price-volatility.spec.md
