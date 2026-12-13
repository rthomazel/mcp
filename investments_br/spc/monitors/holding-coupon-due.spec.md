---
id: 2026-12-02-brazil-monitor-holding-coupon-due
type: spec
summary: Monitor that notifies the operator when a coupon was due on a holding and no coupon entry was recorded for it.
author: Thom
created: 2026-12-02
updated: 2026-12-11
agents: claude
---

# Monitor: holding coupon due

## Description

Holdings with a coupon pay on a schedule that the terms define, and the valuation expects the operator to record each
payment as a coupon entry. A payment that arrived and was not recorded leaves the value wrong from then on. This monitor,
on the notification mechanism of 2026-12-02-brazil-notifications, tells the operator when a scheduled coupon date passed
with nothing recorded.

## Concepts

**Scheduled date.** A date a coupon is due, from the terms: the coupon day of each month, quarter, half year or year
according to the frequency, from the issue date to the maturity date, moved to the next business day when it is not one.
A holding with frequency none has no scheduled dates. The schedule is a function of the terms alone.

**Covered.** A scheduled date is covered when a coupon entry exists for the instrument with an effective date within a
tolerance of it, five days by default, so a payment recorded a little early or late counts.

**Judged date.** A scheduled date at least `grace` days (three by default) before today and at most `lookback` days (thirty
by default) before it, on which the holding was held, meaning a lot was open.

## Behavior

The monitor runs at the monitor time and judges today in the market timezone.

- For every judged scheduled date that is not covered, it records one coupon due event, unless one exists for the
  instrument and date. The subject is the instrument id and the scheduled date.
- It records nothing otherwise.

A date is announced once however long it stays uncovered; recording the coupon afterwards stops nothing already sent, and
removing the event announces the date again if it is still uncovered and inside the lookback.

The message names the instrument, the scheduled date, how many days ago it was, the expected coupon when the terms give one (a fixed rate
with a face value; other indexes have no known coupon), in BRL, and says to record it with add_transaction.

### Configuration

Named `holding.coupon_due`, it records `notification.holding.coupon_due`:

```yaml
monitors:
  holding.coupon_due:
    grace: 3d                    # optional, 3 days by default
    lookback: 30d                # optional, 30 days by default
    tolerance: 5d                # optional, 5 days by default
    held_instruments: true       # optional, held by default when neither setting is given
    instruments: [4, 7]          # optional, a list of ids
```

- `grace`, `lookback` and `tolerance` are durations written with a unit; the look-back may not be shorter than the grace.
- `held_instruments` and `instruments` are the selection of the notifications spec; with neither, the held ones.
- Any other key is invalid, whether or not the entry is disabled.

## Acceptance criteria

- A monthly coupon on the 15th with no coupon entry by the 18th records one event for the 15th; recording the coupon on the
  16th beforehand records none.
- A holding opened after the scheduled date, or fully redeemed before it, is not judged for it.
- A date past the look-back is not judged. A scheduled date on a weekend or holiday is the next business day.
- A holding without a coupon records nothing.
- A look-back shorter than the grace, a bad duration or an unknown key makes the file invalid.
- With no enabled entry, nothing is recorded.

## Refs

- spc/notifications/spec.md, spc/core/spec.md, spc/valuation/spec.md
