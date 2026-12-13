---
id: 2026-12-13-brazil-monitor-instrument-recovery
type: spec
summary: A monitor on the unadjusted prices of instruments that announces each drawdown level the price climbs back above during a recovery. Draft.
author: Thom
created: 2026-12-13
agents: claude
---

# Monitor: instrument recovery

## Status

Draft for review, with the US spec.

## Concepts

As 2026-12-13-monitor-instrument-recovery, over the price series of 2026-12-02-brazil-monitor-instrument-extremes: unadjusted
prices in the instrument's currency, so a split or a dividend reads as a fall and the monitors say so, as the drawdown monitor
does.

## Behavior

Runs at the monitor time. Records `instrument.recovery` for the shallowest recovered level of each selected instrument, unless one
exists for the instrument, level and recovery date; the subject starts with the instrument id and an at sign. Rules and the message
are as the US spec, with amounts in the instrument's currency. Configuration:

```yaml
monitors:
  instrument.recovery:
    increment_pct: "5"
    held_instruments: true   # optional, false by default
    instruments: [4, 7]      # optional with held_instruments, a list of instrument ids
```

## Refs

- investments_us/spc/monitors/instrument-recovery.spec.md
- investments_br/spc/monitors/instrument-extremes.spec.md
