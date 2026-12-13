---
id: 2026-12-13-monitor-instrument-recovery
type: spec
summary: A monitor on instrument prices that announces, during a recovery from a drawdown, each drawdown level the price climbs back above.
author: Thom
created: 2026-12-13
agents: claude
---

# Monitor: instrument recovery

## Status

Draft for review, with the portfolio recovery spec.

## Description

The instrument counterpart of the portfolio recovery monitor, built on the same monitor mechanism and configured in the
monitors configuration. It watches the price series of chosen instruments instead of the securities value, with the same
rules, so 2026-12-13-monitor-portfolio-recovery describes both.

## Concepts

**Series, selection.** As 2026-11-23-monitor-instrument-extremes defines them: an instrument's daily adjusted closes over
every stored price, and a list of tickers or the word held.

**Reference high, decline, low, reached level, recovered level, recovery date.** As the portfolio recovery spec defines them,
over an instrument's series. A level is announced per instrument.

## Behavior

Runs daily at 7:00 AM Eastern and judges each selected instrument on the latest price date of the store. An instrument with
no price on that date is skipped.

For the shallowest recovered level of an instrument it records one instrument recovery event, unless one exists for that
instrument, level and recovery date. The subject of the event is the instrument, the level and the recovery date. It records
nothing for an instrument whose decline reached no level, that is still at its deepest reached level, or that has no prices.

The rules for a rise through several levels in a day, a fall back, a new high, weekends, enabling the monitor, changing the
increment and removing an event are those of the portfolio recovery monitor.

The message follows the instrument drawdown message: the instrument, its last adjusted close with its date, the distance
from the reference high with the high and its date, the level and the date the price has been above it, and the low with its
date, as in
`SOXX closed at $190.00 26-12-07, -4.9% from $200.00 26-06-22. Above -6% since 26-12-05, after a low of -11.2% on 26-11-20.`

### Configuration

The monitor is named instrument.recovery and records notification.instrument.recovery.

```yaml
monitors:
  instrument.recovery:
    increment_pct: "5"           # required, a percent greater than zero, written as text
    instruments: held            # required, held or a list of tickers
```

Settings are as for the instrument drawdown monitor: a missing or non-positive increment, a missing or invalid
`instruments`, or any other setting makes the file invalid.

## Non-goals

As the portfolio recovery spec.

## Acceptance criteria

- As the portfolio recovery spec, for each selected instrument, with a level, recovery date and subject per instrument.
- An instrument with no price on the latest price date, or a ticker that is not registered, records nothing; an unregistered
  ticker is logged and the other instruments are still judged.
- With `held`, an instrument bought after the monitor was enabled is watched from its next run, and one sold is not.

## Refs

- Related: 2026-12-13-monitor-portfolio-recovery, whose rules this applies to instruments.
- Related: 2026-11-23-monitor-instrument-extremes, the drawdown and all-time high monitors for instruments.
