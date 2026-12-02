---
id: 2026-12-02-brazil-monitor-portfolio-movement
type: spec
summary: Monitor that notifies the operator when the marked holdings moved by at least a configured percentage over a configured window of days because of market prices alone, ignoring trades.
author: Thom
created: 2026-12-02
agents: claude
---

# Monitor: portfolio movement

## Description

The Brazil counterpart of the US monitor, on the notification mechanism of 2026-12-02-brazil-notifications. It tells the
operator when the market moved what they hold unusually far over a window. Buying, selling and accrual change the gross
value without a market move, so only prices count, and only marked holdings (listed instruments and funds) have prices.

## Concepts

**Market movement.** For one business day and the one before it, the sum over every marked holding with units on the
earlier day of the units held then times the change of its price. Units bought or sold on the later day, and holdings
opened or closed on it, contribute nothing. Accrual and manual holdings are not part of it: their growth is the rate's,
not the market's.

**Window, interval.** As 2026-11-23-monitor-portfolio-movement: a duration counted back from the latest snapshot date
(one day by default), the movement over it the sum of the daily movements of the days after its start, and as a percent it
is divided by the gross value of the marked holdings on the last snapshot day on or before the start. The interval (one day
by default) is the least time between two announcements, from the date of the last event.

It is a movement of prices on what was held, not a return: payouts and cash are not in it, and windows are not chained.

## Behavior

The monitor runs at the monitor time and judges the window ending at the latest snapshot business day.

- Inside the interval since its last event date, it records nothing.
- When the movement percent is at least the threshold in a watched direction, it records one portfolio movement event,
  unless one exists. The subject is the latest date and the direction.
- It records nothing otherwise, with fewer snapshots than the window needs, or when the marked value before the window was
  zero.

The message names the window and its dates, the movement as a percent and in reais, the marked value before and after, how
much of the change between the two was the market and how much was trades, and the largest contributors in each direction by
instrument name and reais; every amount in reais and the display currency.

### Configuration

Named `portfolio.movement`, it records `notification.portfolio.movement`:

```yaml
monitors:
  portfolio.movement:
    variation_pct: "3"
    direction: both
    window: 1d
    interval: 1d
```

Settings and validation as the US spec.

## Acceptance criteria

As the US spec over the marked holdings: a day on which held units gain 3.4 percent from prices records one event for the
date and direction; a rise only because units were bought, or a fall only because some were sold, records nothing; windows
and intervals behave as there. A portfolio of accrual holdings only has no movement and records nothing.

## Refs

- spc/notifications/spec.md, spc/snapshots/spec.md, spc/prices/spec.md
- investments_us/spc/monitors/portfolio-movement.spec.md
