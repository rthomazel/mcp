---
id: 2026-12-02-brazil-monitor-allocation-drift
type: spec
summary: Monitor that notifies the operator once each time a configured group of holdings leaves its allocation band, and again after it returns inside the band and leaves it.
author: Thom
created: 2026-12-02
updated: 2026-12-11
agents: claude
---

# Monitor: allocation drift

## Description

The Brazil counterpart of the US monitor, on the notification mechanism of 2026-12-02-brazil-notifications. It tells the
operator when the share of the assets held in a group is above its maximum or below its minimum, without repeating itself
while the group stays outside the band.

## Concepts

**Allocation.** The gross value of a holding over the gross value of all assets on a business day. Liabilities are not
assets: they are left out of the base and of every group. Allocations sum to one hundred percent. A day whose snapshots lack
a gross value for an asset is absent from the series, as the totals of the snapshots are withheld, and does not break a stay.

**Group.** A named set of holdings judged as one, written as classes (`BANK_FIXED`, `FUND`, ...), tax categories or
instrument ids, in any mix. A holding belongs to at most one group; holdings in no group are not watched. A holding is a
member when its class, tax category or id is named.

**Band, stay.** As 2026-11-23-monitor-allocation-drift: a minimum, a maximum or both, in percent; a stay is the run of
consecutive snapshot days, ending at the latest, on which the group has been outside the band on the same side, starting the
day after the last day inside it. A day on which the assets are worth zero is inside the band.

## Behavior

The monitor runs at the monitor time and judges the latest complete snapshot day.

- For every group outside its band, it records one allocation drift event, unless one exists for the group, side and stay
  start. The subject is the group name, the side and the start date.
- It records nothing for a group inside its band, with no snapshots, or when the assets are worth zero.

A group that matches no holding has allocation zero, so a group with a minimum and no holdings is below its band and is
announced, which makes a missing holding visible. A group member that matches nothing registered is logged as a warning. A
holding that is in two groups fails the run and is logged.

Allocation moves with trades and accrual as well as with prices, and the message says so, briefly. It names the group, the allocation, the side and the
bound, the start of the stay and each member holding with its allocation and gross value in BRL, as in `equity allocation
17.5%, above its max of 15% since 26-11-17. Members: BOVA11 10% R$ 1.000,00. Trades and accrual also move it.`

### Configuration

Named `allocation.drift`, it records `notification.allocation.drift`:

```yaml
monitors:
  allocation.drift:
    groups:
      - name: fixed-income
        classes: [BANK_FIXED, CREDIT_SECURITY]
        min_pct: "50"
      - name: equity
        instruments: [4]
        max_pct: "20"
```

- `name` is required and unique. Each group has at least one of `classes`, `tax_categories` and `instruments`; classes must
  be known, instruments are ids, and none appears twice within or across groups.
- `min_pct` and `max_pct` as the US spec.
- Any other key is invalid, whether or not the entry is disabled.

## Acceptance criteria

As the US spec with classes, tax categories and ids for tickers, and a liability never counting as an asset or a member.

## Refs

- spc/notifications/spec.md, spc/snapshots/spec.md
- investments_us/spc/monitors/allocation-drift.spec.md
