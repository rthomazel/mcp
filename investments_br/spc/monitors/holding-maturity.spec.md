---
id: 2026-12-02-brazil-monitor-holding-maturity
type: spec
summary: Monitor that notifies the operator a configured number of days before an accrual holding matures, and when one has matured and is still held.
author: Thom
created: 2026-12-02
updated: 2026-12-11
agents: claude
---

# Monitor: holding maturity

## Description

A bank or credit holding ends on its maturity date and its money has to be dealt with. This monitor, on the notification
mechanism of 2026-12-02-brazil-notifications, tells the operator ahead of time and again if the holding is still on the
books after it, so a maturity is never discovered late.

## Concepts

**Holding that is held.** An instrument with terms and a maturity date that has lots open on the day being judged, meaning
it has a gross value of at least 0.10 BRL that day. A holding fully redeemed, or left with less than that, is not held.

**Step.** A number of days before the maturity date. A holding reaches a step on the day its maturity date is that many days
or fewer ahead. A step of zero means the maturity day or later.

## Behavior

The monitor runs at the monitor time and judges today in the market timezone.

- For every held holding and every configured step it has reached, it records one holding maturity event, unless one exists
  for the instrument and step. The subject is the instrument id and the step.
- It records nothing for a holding that is not held, has no maturity date (daily liquidity), or has not reached a step.

Every step reached is announced, once, however many days follow; enabling the monitor when a holding is already inside
several steps announces each, one message each. A holding that is still held after its maturity date is announced at step
zero, and no more. Removing an event announces its step again while the condition holds.

The message names the instrument, the maturity date, how many days remain or have passed, its
gross value today in BRL, and its estimated net value when worked out.

### Configuration

Named `holding.maturity`, it records `notification.holding.maturity`:

```yaml
monitors:
  holding.maturity:
    days: [30, 7, 0]             # optional, 30, 7 and 0 by default
    held_instruments: true       # optional, held by default when neither setting is given
    instruments: [4, 7]          # optional, a list of ids
```

- `days` is a non-empty list of distinct non-negative integers.
- `held_instruments` and `instruments` are the selection of the notifications spec; with neither, the held ones.
- Any other key is invalid, whether or not the entry is disabled.

## Acceptance criteria

- A holding maturing in 25 days records its 30 step; at 7 days its 7 step; on the maturity day and later while held its 0
  step; each once.
- Enabling the monitor at 5 days to maturity records the 30 and 7 steps, one event each.
- A holding redeemed before maturity records no later step; one with no maturity date records none.
- A negative or repeated step, an empty list or an unknown key makes the file invalid.
- With no enabled entry, nothing is recorded.

## Refs

- spc/notifications/spec.md, spc/core/spec.md, spc/valuation/spec.md
