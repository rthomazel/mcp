---
id: 2026-12-02-brazil-monitor-portfolio-extremes
type: spec
summary: Two monitors on the gross value of the assets, drawdown in configured steps below the all-time high and new all-time highs spaced by a configured number of days. Built, with the limit below.
author: Thom
created: 2026-12-02
updated: 2026-12-11
agents: claude
---

# Monitors: portfolio drawdown and portfolio all-time high

## Status

Built, off until configured. The decision to leave them out is kept here, since it still describes what they are worth: the series they watch moves with the operator's own
deposits, redemptions and the daily accrual of fixed income, so a redeemed CDB looks like a drawdown and an accrual-heavy
portfolio sets a new high almost every day. They are useful only for a portfolio dominated by marked holdings, which is not
this one. The instrument monitors and the portfolio movement monitor, which take trades out, were built first. These were
built on request without a way to remove flows from the series, so their messages say that deposits, redemptions and accrual
move it as well as the market.

Day completeness. A day is absent when any asset has no gross value that day, since the total would be short. A snapshot
flagged incomplete for another reason, such as a stale price, still counts, since such flags are common in its history.

## Concepts

As 2026-11-23-monitor-portfolio-extremes, over this series:

**Series.** The gross value of the assets (liabilities left out) on each business day with a complete snapshot, from the
earliest. A day whose total is withheld because a holding has no gross value is absent. The all-time high is the highest
value, the earliest date winning a tie.

**Drawdown, increment, level, crossing, new high, interval.** As the US spec.

## Behavior

Both run at the monitor time and judge the latest complete snapshot day. Portfolio drawdown records `portfolio.drawdown`
for the deepest level the drawdown is at or below, unless one exists for the level and crossing; portfolio all-time high records
`portfolio.ath` for a new high not announced within the interval. Subjects and configuration are as the US spec, and the messages are short, with dates as `yy-mm-dd` and amounts in BRL
alone. The all-time high message also gives the gain over the previous high in BRL, as in
`Assets at all-time high R$ 1.100.000,00 26-12-01, +R$ 100.000,00 (+10.0%) over R$ 1.000.000,00 26-06-01.` Configuration:

```yaml
monitors:
  portfolio.drawdown:
    increment_pct: "3"
  portfolio.ath:
    interval: 15d
```

## Known limits

- Deposits and redemptions move the series and are not told apart from the market. A way to remove flows from the series is
  the condition for building these, and would also serve a return calculation, which this server does not have.

## Refs

- spc/notifications/spec.md, spc/snapshots/spec.md
- investments_us/spc/monitors/portfolio-extremes.spec.md
