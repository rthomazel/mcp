---
id: 2026-12-02-brazil-tools
type: spec
summary: The MCP tools of the Brazil server, reading and writing the registry, ledger, rates, prices, values and snapshots, and starting the jobs on demand.
author: Thom
created: 2026-12-02
agents: claude
---

# MCP tools

## Description

Everything the server stores and works out is read and written through MCP tools: the registry and the ledger, the
reported values, the prices and rates, the valuation of the portfolio on a date, the snapshots, and the log of the
jobs. The tools follow the US server's: plain dense descriptions, JSON results with snake_case keys, exact decimal
strings and `YYYY-MM-DD` dates, read-only hints on reads, and caller mistakes shown as they are while anything else is
logged and hidden. Stage 11 of the plan 2026-11-29-brazil-portfolio-plan, under the spec 2026-11-29-brazil-portfolio,
on the core, rates, valuation, prices, tax and snapshots specs.

## Concepts

**Instrument id.** A holding is named by its `instrument_id`, from `add_instrument` or `list_instruments`. Names are
not unique, and a ticker exists for listed instruments only.

**Totals.** The sums of a set of holdings: the gross value, the estimated tax and the net value. A sum is only given
when every holding it covers has the figure: one holding with no source value withholds the gross total, and one with
its net withheld withholds the tax and net totals. The counts of holdings left out and of holdings with reasons are
given beside, so a total is never silently partial.

## Behavior

### Tools

Registry and ledger:

- `add_instrument` registers an instrument with its terms. Nothing is fetched: prices of a marked holding are loaded by
  the price job, or on demand with `refresh_prices`.
- `list_instruments` lists every instrument with its terms.
- `add_transaction` appends a ledger entry. The result carries `rebuild_from`, the date to give `rebuild_snapshots`,
  when the entry changes days the snapshots already cover; recording never rebuilds on its own.
- `list_transactions` lists entries, newest first, by instrument, lot, event type and range of effective dates.
- `list_lots` lists the lots of the holdings, oldest first, with what each holds now.

Values:

- `get_portfolio` values every holding on a date (default today in the market timezone), with the totals of the whole
  portfolio and of each class. Each holding carries the method, units, gross, estimated tax, net and why it is
  withheld, market value, the date of the value it rests on, carried forward, the tax of each lot and the reasons the
  value cannot be trusted.
- `record_value` stores a value the operator reports: the value of a manual holding, the curve and market pair of a
  credit security, or the debt of a liability.
- `get_snapshots` lists stored snapshots grouped by business day with each day's totals, newest first.
- `rebuild_snapshots` values and saves every business day of a range again, after a correction to history.

Market data:

- `get_prices` lists stored prices of an instrument, newest first.
- `record_price` stores the price of a marked instrument on a date by hand, for a day the sources lack.
- `get_rates` lists stored index rates, with the missing and unexpected dates of the range.
- `record_rate` stores one index rate by hand, for a day the source lacks.
- `refresh_rates` and `refresh_prices` run the jobs now, each logging its own update, and report that update.

Operations:

- `list_updates` reads the updates log, newest first, by data type and status.
- `get_status` says whether the data is healthy: the latest date of each rate series, the latest stored price and snapshot
  dates, the number of instruments, and every data type's latest run, with a reason for each problem. The verdict is
  healthy only when no data type's latest run failed or was incomplete, every priced instrument has a price, and the
  snapshots reach the latest business day before today, since today's are written in the evening. It also lists the
  events given up on and the expired ones (id, type, subject, recorded time, failures, never the data); events given up
  on are a problem.
- `remove_event` removes an event the outbox gave up on or that expired, after the operator has seen it.
- `run_monitor` runs a monitor now, by default as a dry run that lists the events it would record without storing them,
  or for real to record them; see spc/monitors/run-monitor.spec.md.

### Parameters

Dates are `YYYY-MM-DD` and times RFC 3339. A decimal is text. A list limit defaults to 100 and is capped at 500. A
missing or malformed required parameter is invalid input and names the parameter.

### Deadlines

A tool that calls a provider or rewrites many rows (`refresh_rates`, `refresh_prices`, `rebuild_snapshots`, `run_monitor`) has three
minutes. Every other tool has the query timeout of the configuration (`QUERY_TIMEOUT`, default 30 seconds).

### Hints

Reads carry the read-only hint. `rebuild_snapshots` and `remove_event` carry the destructive hint, since they replace or delete stored rows. The
refreshes, the rebuild, `run_monitor` and the record tools for prices, rates and values carry the idempotent hint.

## Errors

- Invalid input, wrapping the reason, for a malformed or missing parameter, or a value the domain refuses.
- Instrument not found, instrument already registered and a negative lot are shown to the caller as they are.
- A timeout reports that nothing further was attempted. Anything else reports an internal error and is logged.

## Non-goals

- The monitors themselves: stage 10, see spc/notifications and spc/monitors. Only running one on demand is a tool.
- A value history with windows and drawdown: `get_snapshots` gives the series and its totals.
- Editing or deleting ledger entries and instruments.

## Open questions

- Whether `get_value_history` is wanted beside `get_snapshots`.

## Refs

- investments_us/internal/handlers: the tools this mirrors
- spc/snapshots/spec.md, spc/valuation/spec.md, spc/prices/spec.md, spc/rates/spec.md, spc/tax/spec.md
