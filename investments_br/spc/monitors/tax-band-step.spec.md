---
id: 2026-12-02-brazil-monitor-tax-band-step
type: spec
summary: Monitor that notifies the operator when a lot is within a configured number of days of a lower tax rate, and what waiting would save.
author: Thom
created: 2026-12-02
updated: 2026-12-11
agents: claude
---

# Monitor: tax band step

## Status

Built. It needed the tax rules to answer the tax of a lot on a future date: `TaxRule.Tax` already takes the date, and
`TaxRule.NextStep` finds the step, so the monitor holds the gain constant and asks the same rule twice.

## Description

The regressive tables lower the rate with the days a lot is held, and the transaction tax on a short holding falls to zero
on the thirtieth day. A redemption a few days later can cost noticeably less. This monitor, on the notification mechanism of
2026-12-02-brazil-notifications, tells the operator when a lot is close to such a step, and what waiting is worth.

## Concepts

**Step.** The day a lot reaches the next band of its category's rule, or the first day without transaction tax.

**Saving.** The estimated tax of redeeming the lot today minus that of redeeming it on the step date at today's gross value.
The value is held constant, so the saving is the rule's alone, not a forecast.

## Behavior

The monitor runs at the monitor time and judges every lot with units or principal still held, of holdings whose net is worked
out.

- For a lot whose next step is `days` or fewer ahead and whose saving is at least `min_saving`, it records one tax band step
  event, unless one exists for the lot and step. The subject is the lot id and the step date.
- It records nothing for a lot in the last band, in a rule with no bands, or with a withheld net.

The message names the instrument and lot, the step date and how many days away it is, the rate now and after, and the saving
in BRL, on two lines.

```yaml
monitors:
  tax.band_step:
    days: 7                      # optional, 7 days by default
    min_saving: "20"             # optional, BRL, 0 by default
    held_instruments: true       # optional, held by default when neither setting is given
```

## Decisions

- The monitor is named `tax.band_step`, not `tax.band-step`: an event type allows underscores and not hyphens, and a
  monitor is named by its event type.
- A lot with no gain owes no tax, so it has no saving and is skipped even when `min_saving` is zero; a saving of zero is
  never announced.
- The transaction tax falls every day of the first thirty, so only its end, the thirtieth day, is a step; the message
  gives the rates now and at the step.
- The lot's gain and the come-cotas credit come from the valuation of the day, so the saving is the rule's alone and not a
  forecast of the price.

## Refs

- spc/notifications/spec.md, spc/tax/spec.md, spc/valuation/spec.md
