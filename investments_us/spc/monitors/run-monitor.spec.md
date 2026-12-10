---
id: 2026-12-10-monitor-run-on-demand
type: spec
summary: A tool that runs any monitor now, by default as a dry run that shows what it would announce, or for real to announce on demand.
author: Thom
created: 2026-12-10
agents: claude
updated: 2026-12-10
---

# Running a monitor on demand

## Description

Monitors run once a day, at the monitor time, and nothing else starts them. That makes a monitor hard to test, since
its judgment can only be seen the next morning, and it gives the operator no way to ask for an announcement the schedule
would make later. The tool `run_monitor` runs any monitor now, on the notification mechanism of
2026-11-21-notifications and the monitors of this directory.

A run is a dry run unless the caller says otherwise: the monitor judges the current data and the result shows what it
would announce, while nothing is stored and nothing is delivered. Testing a monitor, or finding out why one did or did
not speak, is the common use and must never send a message by accident. The result also shows the text of the
message each event produces, so a dry run previews exactly what a real run would send.

The behavior is the same as that of the Brazil server's tool, 2026-12-10-brazil-monitor-run-on-demand, and both servers
share the implementation. This spec restates it for this server, so it can be read alone.

## Behavior

### Naming the monitor

The monitor is named by the key of its entry in the monitors file, such as `portfolio.drawdown`. An unknown name is
invalid input and the message lists the names the server has. Every monitor can be run, whether or not the monitors file
mentions it.

### Settings

The monitor runs with, in this order of preference:

- the settings the caller gives, which replace the monitor's entry entirely rather than merge with it, and are checked
  as the monitors file is, so a setting the monitor does not know is invalid input;
- the monitor's entry in the monitors file;
- the monitor's defaults, when it has no entry.

The result says which of the three was used.

### Dry run

A dry run is the default. The monitor judges the data as it is now, exactly as the scheduled run would, and records
nothing in the outbox, so nothing is delivered. The result lists every event the run would record, each with its type,
its subject and its data, and whether it is new or already exists. An event exists when a scheduled or earlier run
recorded one of the same type and subject: a monitor announces a subject once, so only a new event would be announced
by a real run now. Removing an event from the outbox makes its subject new again.

A monitor that reads the events it recorded earlier, to space its announcements, reads the stored ones only. The events
of a dry run do not count, not even for the later judgments of the same run. A monitor records only through the outbox
and holds no other state, which is what makes a dry run leave nothing behind.

### Real run

With the dry run switched off the monitor runs as the schedule would: the events it records go to the outbox and the
worker delivers them like any other. The result lists them the same way, new for those that were recorded now and not new
for those that already existed. A real run announces nothing twice, however often it is run, and it may overlap a
scheduled run safely.

Only a monitor that the schedule would run can be run for real: one with an enabled entry in the monitors file. A
monitor with no entry or a disabled entry is refused as invalid input, with the reason, and can still be dry run. This
keeps the monitors file the one place that decides what may announce.

### Result

The result names the monitor, says whether it was a dry run, which settings were used and the events as above, with the
count of the new ones. Each event also carries its message: the plain text of the notification, built from the event's
data by the same renderer the delivery worker uses, so a dry run shows the real text without sending it and a real run
shows what was sent. An event the server has no text for carries no message, and one whose text cannot be built carries
the reason instead; neither is a tool error, since a renderer that fails is what a tester needs to see. A monitor that fails, as it can after recording some events when an instrument is not registered,
is not a tool error: the result carries the failure message beside the events it had listed up to then, since that is
what a tester needs. A tool error is only for the caller's mistakes: the unknown name, settings the monitor refuses, and
a real run of a monitor that is not enabled.

### Deadline and hints

The run has the three minutes of the tools that call the provider or rewrite many rows, since a monitor can read a long
price history. The tool is not a read: it carries no read-only hint, and no destructive hint since it deletes nothing. It
carries the idempotent hint, as a second run records nothing new.

## Errors

- Invalid input, wrapping the reason, for an unknown monitor, settings the monitor refuses, and a real run of a monitor
  that is not enabled.
- A timeout reports that nothing further was attempted. Anything else outside the monitor's own failure reports an
  internal error and is logged.

## Non-goals

- Previewing how a channel presents the text, such as its length limit: the message is the plain text every channel is given.
- Running a monitor as of another date.
- Changing the monitors file, or running the jobs: `refresh_prices` and `rebuild_snapshots` exist.

## Acceptance criteria

- A dry run of a monitor that has something to announce lists the events and leaves the outbox unchanged; running it
  again lists the same events as new.
- A real run records them once; running it again lists them as not new and records nothing.
- With a subject already recorded, a dry run lists its event as not new.
- Given settings replace the monitor's entry: a monitor run with its own settings shows the events of those settings.
- An unknown name, a setting the monitor does not know, and a real run of a disabled or unconfigured monitor are refused;
  the same dry run succeeds.
- A monitor that fails after recording an event returns it, with the failure message, and not as a tool error.
- Every listed event of a monitor with a renderer carries its message, in a dry run and in a real run, and the dry run
  still stores and sends nothing.
- An event with no renderer lists without a message, and a renderer that fails lists the reason, without failing the run.
- The scheduled runs behave as before: the monitors are the same, only built over the wrapper that a run on demand
  diverts.

## Refs

- 2026-12-10-brazil-monitor-run-on-demand
- spc/notifications, spc/monitors/*.spec.md, spc/monitors/configuration.spec.md
