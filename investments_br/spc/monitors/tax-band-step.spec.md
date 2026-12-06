---
id: 2026-12-02-brazil-monitor-tax-band-step
type: spec
summary: Monitor that notifies the operator when a lot is within a configured number of days of a lower tax rate, and what waiting would save. Specified, not built.
author: Thom
created: 2026-12-02
agents: claude
---

# Monitor: tax band step

## Status

Specified, not built. It is the one monitor here that needs the tax rules to be asked a question they do not answer yet: the
tax of a lot on a future date. It is worth building when the operator starts redeeming lots, and is first in line after
the monitors of the first cut.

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
in BRL and the foreign currency.

```yaml
monitors:
  tax.band-step:
    days: 7                      # optional, 7 days by default
    min_saving: "20"             # optional, BRL, 0 by default
    instruments: held
```

## Refs

- spc/notifications/spec.md, spc/tax/spec.md, spc/valuation/spec.md
