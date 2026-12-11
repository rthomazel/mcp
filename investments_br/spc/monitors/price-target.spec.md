---
id: 2026-12-02-brazil-monitor-price-target
type: spec
summary: Monitor that notifies the operator once, and again after a year, when an instrument's daily price range reaches a configured target price.
author: Thom
created: 2026-12-02
updated: 2026-12-11
agents: claude
---

# Monitor: price target

## Description

The Brazil counterpart of the US monitor, on the notification mechanism of 2026-12-02-brazil-notifications. It tells the
operator when a marked instrument trades at a price they are waiting for, using the daily data the prices job stores.

## Concepts

**Target.** An instrument id and a price in BRL.

**Reached.** A target is reached on a price date when the price lies within the day's range from low to high, so a touch
within the day is caught without a tolerance. The unadjusted prices are used, since a target is a price on a quote. A fund
quota has no range, so its range is the quota alone, reached only when equal. A day with no high and low stored (a price
entered by hand) is judged on its price alone.

## Behavior

The monitor runs at the monitor time and judges each target on the latest price date stored for its instrument. A target
whose instrument has no price is skipped.

- When the target is reached, it records one price target event, unless one exists for the instrument and price. The
  subject of the event is the instrument id and the price.
- It records nothing otherwise.

Each target is announced once however long the price stays within the range, and again after a year when the outbox has
deleted the handled event, with no state of the monitor's own. A target added while the price is already within range is
announced at the next run; removing its event announces it again.

The message names the instrument, the target and the day's close, in BRL, as in `BOVA11 hit target R$ 125,50, close: R$ 125,00.`,
and the target's note when it has one.

### Configuration

Named `price.target`, it records `notification.price.target`. One setting, `targets`, a non-empty list:

```yaml
monitors:
  price.target:
    targets:
      - instrument: 4
        price: "125.50"
        note: sell a third
```

- `instrument` is an instrument id, `price` a positive decimal written as quoted text, `note` optional text.
- The same instrument may have several targets; the same instrument and price twice is invalid.
- Any other key is invalid, whether or not the entry is disabled. An id that is not registered, or not marked, is logged
  as a warning on each run.

## Acceptance criteria

- A target of 125.50 on a day with a low of 124 and a high of 126 records one event; later days whose range includes it
  record nothing.
- A day that gaps over the target records nothing; one that touches it and closes away from it records an event.
- After the event is deleted, a price within the range records a new one.
- Two targets of one instrument are announced independently.
- A price that is not positive, a repeated instrument and price, a non-integer id or an unknown key makes the file invalid.
- With no enabled entry, nothing is recorded.

## Refs

- spc/notifications/spec.md, spc/prices/spec.md
- investments_us/spc/monitors/price-target.spec.md
