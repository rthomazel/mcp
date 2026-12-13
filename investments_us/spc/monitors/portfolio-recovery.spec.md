---
id: 2026-12-13-monitor-portfolio-recovery
type: spec
summary: A monitor on the securities value that announces, during a recovery from a drawdown, each drawdown level the value climbs back above.
author: Thom
created: 2026-12-13
agents: claude
---

# Monitor: portfolio recovery

## Status

Draft for review. The decisions marked open below are recommendations, not agreed.

## Description

The portfolio drawdown monitor announces the deepest level the securities value has fallen to, once for each stay at or
below it; when several levels are crossed at once only the deepest is announced. This monitor announces the same levels on
the way back up: when the value, after falling to a level, rises above it again. A
long decline that is slowly recovered then produces a message for each step of the recovery, instead of silence until a
new all-time high. It is a separate monitor with its own entry, built on the same levels as the drawdown monitor,
because an operator may want one without the other and may want a different increment for each.

## Concepts

**Series, drawdown, increment, level.** As 2026-11-23-monitor-portfolio-extremes defines them, over the stocks value.

**Reference high.** The highest value among the dates before the latest, the earliest date winning a tie. The latest value
is judged against it. When the latest value is above it, the latest date is a new high and its drawdown is zero. Judging
against the earlier values, and not against a high the latest date has just set, is what lets the day of a new high still
announce the last level of the recovery that ended in it.

**Decline.** The dates from the reference high to the latest. A new high starts a new decline, which has no levels yet.

**Low.** The lowest value of the decline, the earliest date winning a tie, and its drawdown as the depth.

**Reached level.** A level the value was at or below on some date of the decline: every level from the first down to
the depth. A decline shallower than the first level reached none.

**Recovered level.** A reached level the latest value is now shallower than. At the low none is recovered, and each
step up recovers the next shallower reached level, so with an increment of 3 and a low of -11 the reached levels are
-3, -6 and -9, and at a drawdown of -5 the recovered levels are -9 and -6.

**Recovery date.** The date the value last rose above a recovered level: the day after the most recent date at or below
it. A level that is lost again and recovered again has a new recovery date.

## Crypto

Crypto is left out as for the other portfolio monitors: the stocks value is judged. See the crypto spec.

## Behavior

The monitor runs daily at 7:00 AM Eastern, with the other portfolio monitors, and judges the latest date of the series.

- For the shallowest recovered level, the one the value most recently rose above, it records one recovery event unless
  one exists for that level and recovery date. The subject of the event is the level and its recovery date. The deeper
  recovered levels are not announced.
- It records nothing when the decline reached no level, when the value is still at or below the deepest reached level,
  when there are fewer than two dates, or when the shallowest recovered level has been announced for its recovery date.

As for the drawdown, each recovery is announced once with no state of its own, because the recovery date is part of the
subject:

- While the value stays above a level, the recovery date does not change, so nothing more is announced for it.
- If the value rises through several levels in one day, only the shallowest is announced, so a rise from -10 to -1 with an
  increment of 3 records the -3 level and not the -9 or -6. Rising one level a day records each in turn.
- If the value falls back to a level it had recovered, the level is no longer recovered and nothing is announced for it;
  the drawdown monitor announces the new crossing. The next rise above it has a new recovery date and is announced again.
- A new high is judged against the previous high, so the day it is set announces the shallowest level once, if that level
  had not been announced on an earlier day of the recovery. The next day starts a new decline with no levels reached,
  and nothing is announced until the value falls to the first level and rises above it. The new high itself is the
  all-time high monitor's to announce.
- Weekends and holidays have no new snapshot, so the same date is judged again and nothing is recorded.
- When the monitor is first enabled while the value is part way up from a low, the shallowest recovered level is announced,
  one message.
- Changing the increment keeps levels that are still multiples of it as they were, and announces the new levels that are
  recovered, as for the drawdown.
- Removing an announced event makes the monitor announce that level again while the value is still above it. Fully handled
  events are deleted after a year, so a recovery that lasts longer than a year announces its level once more.

The message is short and has the wording of the drawdown messages, through pkg/notify: the securities value with its date,
the distance from the reference high with its sign and the high with its date, the level and the date the value has been
above it, and the low with its date, as in
`Securities worth $96000 26-12-07, -4.0% from $100000 26-11-01. Above -6% since 26-12-05, after a low of -11.2% on 26-11-20.`
On the day of a new high the distance is above zero. Dates are written `yy-mm-dd`. Only the message is rounded.

### Not a return

As for the other portfolio monitors the value is not a return, and the message says, on its own line, that this value change
is affected by sales and withdrawals.

### Configuration

The monitor is named portfolio.recovery and records notification.portfolio.recovery, routed by the notifications
configuration like any other event.

```yaml
monitors:
  portfolio.recovery:
    increment_pct: "3"           # required, a percent greater than zero, written as text
```

- A missing or non-positive increment makes the file invalid.
- Any other setting is invalid, whether or not the entry is disabled.
- With no entry the monitor does not run.

## Non-goals

- Announcing the return to the all-time high: that is a new high, and the all-time high monitor announces it, subject to its
  interval. A recovery that ends in a new high within the interval of the last announced one still announces its last level here.
- Announcing a smaller peak during a long decline that has not recovered a level, or a rolling-window high.
- Announcing every recovered level, or levels the decline never reached.
- A buffer before a level is considered recovered; a value moving across a level repeatedly announces each recovery.
- A window other than the all-time high, a flow-adjusted measure, account equity.

## Decisions

- Open: a separate monitor, with its own increment, and not a setting of the drawdown monitor. The alternative is one entry
  that announces both directions.
- Open: only the shallowest recovered level is announced, the mirror of announcing only the deepest level on the way down.
- Open: the return to the high is not announced here.
- Only levels the decline reached can be recovered, and the decline is bounded by the reference high, so enabling the monitor
  never announces a recovery that ended before the latest decline began.
- The reference high is the highest earlier value, so the last level of a recovery that ends in a new high is not lost on
  the day of the high.
- Once per level and recovery date, decided by the recovery date in the subject, with no state beyond the outbox.
- Same levels, series and low as the drawdown monitor, so the two never disagree about where the value stands.

## Acceptance criteria

- With an increment of 3, a high of 100 and a low of 89 (a drawdown of -11), a rise to a drawdown of -5 records one recovery
  event, for the -6 level, once; running again on later days at -5 records nothing.
- A rise on the next day to a drawdown of -2 records the -3 level; a rise from -10 to -1 in one day records only the -3 level.
- A fall back to -7 records no recovery event; a later rise to -5 records the -6 level again with a new recovery date.
- At the low, or in a decline that reached no level, nothing is recorded.
- On a day that sets a new high after the -3 level had not been announced, the -3 level is announced once; the next day records nothing.
- With the monitor enabled for the first time at a drawdown of -5 after a low of -11, one event is recorded, for the -6 level.
- With fewer than two dates, or no entry in the monitors configuration, nothing is recorded.
- The recovery the monitor reads agrees with the drawdown monitor: the levels it calls recovered are levels the drawdown
  monitor announced, or would have, in the same decline.
- A missing or non-positive increment makes the monitors file invalid.
- The message names the dates, the amounts, the level and the low as described above, and says the figure is a change in value.

## Refs

- Related: 2026-11-23-monitor-portfolio-extremes, the drawdown and all-time high monitors whose levels this reuses.
- Related: 2026-11-23-monitor-instrument-extremes and 2026-12-13-monitor-instrument-recovery, the same for instrument prices.
- Related: 2026-11-22-monitors-configuration, the file that turns it on and sets its settings.
