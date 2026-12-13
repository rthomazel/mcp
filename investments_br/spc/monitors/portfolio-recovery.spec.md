---
id: 2026-12-13-brazil-monitor-portfolio-recovery
type: spec
summary: A monitor on the gross value of the assets that announces each drawdown level the value climbs back above during a recovery. Draft.
author: Thom
created: 2026-12-13
agents: claude
---

# Monitor: portfolio recovery

## Status

Draft for review, with the US spec. Off until configured, and with the same limit as the other portfolio monitors: the series
moves with deposits, redemptions and accrual, so a recovery may be a deposit.

## Concepts

As 2026-12-13-monitor-portfolio-recovery, over the series of 2026-12-02-brazil-monitor-portfolio-extremes: the gross value
of the assets on each business day with a complete snapshot.

## Behavior

Runs at the monitor time and judges the latest complete snapshot day. Records `portfolio.recovery` for the shallowest recovered
level, unless one exists for the level and recovery date. Subjects, configuration and rules are as the US spec. The message is short,
with dates as `yy-mm-dd` and amounts in BRL alone, as in
`Assets R$ 960.000,00 26-12-07, -4.0% from R$ 1.000.000,00 26-11-01. Above -6% since 26-12-05, after a low of -11.2% on 26-11-20.`
and says that deposits, redemptions and accrual move the series as well as the market. Configuration:

```yaml
monitors:
  portfolio.recovery:
    increment_pct: "3"
```

## Refs

- investments_us/spc/monitors/portfolio-recovery.spec.md
- investments_br/spc/monitors/portfolio-extremes.spec.md
