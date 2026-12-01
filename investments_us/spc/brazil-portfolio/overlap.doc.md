---
id: 2026-12-01-brazil-overlap-study
type: documentation
summary: Stage 1 findings of the Brazil portfolio plan, comparing the draft Brazil schema with the US schema and proposing the shared and separate boundary.
author: Thom
created: 2026-12-01
agents: claude
---

# Brazil overlap study

## Status

Draft for review. Stage 1 of the plan 2026-11-29-brazil-portfolio-plan. The Brazil schema was modelled
on its own, in `investments_br/db/migrations/1796090888_initial_schema.up.sql`, and then compared
with the US schema and the US models. The draft was applied to PostgreSQL 16 and its constraints
exercised with a small scenario and with inserts that must be rejected; that shows the schema is
coherent, not that the model is right. Nothing here is code, and the shared module is not built.

All the US models were read for the boundary below, not only the schema. Decided since the first
draft: the notification outbox and the monitors are wanted and are expected to match the US ones, and
the shared plumbing is extracted before the Brazil server is built.

## Method

The classification came first: listed instrument, bank fixed income, credit security, investment
fund, pension plan, structured note and liability. Each class was walked through the spec to find what
it needs recorded, then tables were drawn for the union. The US schema had been read before drafting, so
the overlap that appears may be partly inherited from it; the review should push back where a Brazil
table looks copied and the spec does not call for it.

## Findings

### Identical in shape

- **Updates log.** Same columns and idempotency marker. The data type list gains rates.
- **Events outbox,** with its retry, backoff, expiry and retention policy and its once per subject
  rule. The table is in the Brazil draft as the US one, without the type format check.
- **Notifications:** the channels (Telegram and a stub), the versioned notifications file and the
  handler that routes an event to its channels.
- **Monitors framework:** the monitor contract, the daily task that reads the monitors file on every
  run, the settings accessors, durations, direction and the spacing between announcements.
- **Conventions.** Exact decimals, timestamped migrations, an append-only ledger corrected
  administratively, snapshots preserved as written and never recalculated implicitly,
  all-or-nothing snapshot dates.
- **Sign rules per event type** as a backstop to application validation, including the fee that is
  part of the cash amount and never added to it.

The US schema also lists its enums and formats in CHECK constraints. The Brazil draft does not:
classes, methods, event types, statuses and text formats are plain text validated by the application,
and CHECK is kept for numbers, dates and the sign rules. A sign rule applies to the event types it
names and does not reject others.

### Similar, different content

- **Instruments.** The registry survives, but the key differs: a ticker for listed holdings, CNPJ and
  subclass for funds, nothing for the rest. The currency column goes, since the server is BRL only.
  Class, valuation method and tax category are new and decide everything downstream.
- **Transactions.** Same ledger, different events: purchase, sale, redemption, amortization, coupon,
  quota cut, tax, borrow and repayment. Units are zero for holdings valued by accrual or by manual
  value, whose principal is the cash amount.
- **Prices.** Close only, plus high and low for checking purchase prices. Open and adjusted close are
  dropped, and a repeated fund quota is flagged as carried forward.
- **Snapshots.** One row per holding per date, as in the US server, with a valuation method, gross and
  net values, the date of the value it rests on and a carried forward flag. A liability is negative.

### New

- **Tax lots.** A lot is the purchase event plus an optional purchase yield; later events name their
  lot. The US server uses average cost and has nothing like it.
- **Accrual terms.** The only typed terms table, because it is the only one with amounts and dates
  that the SQL calculations need exact. Other class terms are categories, kept as columns on the
  instrument or in the tax configuration.
- **Index rates,** reported values (curve and market pair, and manual values), liabilities tied to an
  asset, advance withholding as a ledger event.
- **Tax rules** as configuration, keyed by the instrument's tax category, with a record of whether
  each rule was read or assumed.

### Not carried over

- **Cash ledger and cash snapshots.** Cash at a bank is an accrual holding here, so a separate cash
  ledger would count it twice.

### Same plumbing, different content

The outbox and the monitors carry over, but only their machinery. The US monitors ask questions of
USD data, such as drawdown from a peak, a move over a window and a band of allocation, through queries
written for the US tables. The Brazil monitors can ask the same questions, in the same words, but
their queries run over gross values, lots and rates, so the monitor classes and their SQL are
written again. The same holds for messages: the renderers format dollars, and the Brazil ones format
reais.

## Proposed boundary

From a read of every US model. Shared means one copy that both servers import; separate means each
server has its own.

| Unit | Verdict | Note |
| --- | --- | --- |
| Decimal and Date types, parsing and comparison | shared | exact text, no arithmetic in Go |
| Input errors, rate limited, event errors | shared | the errors file mixes these with portfolio errors, so it is split |
| Duration with its units | shared | monitor settings and windows |
| Scheduler and clock times | shared | nothing in it is specific to a portfolio |
| File loader with live reload and last valid fallback | shared | notifications and monitors files |
| Event, draft, outcome, policy, handler and source contracts | shared | the portfolio event names and payloads stay with each server |
| Event store and its SQL | shared | owns the events table |
| Events worker | shared | |
| Update record and its store | shared | with the data type a plain string, so each server names its own; the US table then drops its data type list check |
| Notification channels, config and handler source | shared | the renderers stay with each server |
| Monitor framework: contract, task, config, settings, direction, spacing | shared | the individual monitors stay |
| Postgres core: open with ping retries, transactions, violation checks, migration runner | shared | the US settings in the store core stay |
| Tool helpers: required text, dates, timestamps, JSON results, failures, timeouts | shared | with the remove event and list updates tools, which use only the events and updates stores; to confirm against the code |
| Server skeleton: logging, version, stdio | shared | the wiring in main stays |
| Instruments, ledger, positions, prices, snapshots, history, status, cash | separate | same vocabulary, different behavior |
| Valuation, tax, allocation queries and the other monitor queries | separate | |
| Individual monitors and their parameters | separate | same shape, different questions |
| Notification renderers and money formatting | separate | dollars and reais |
| Providers | separate | Tiingo, and brapi, the central bank and CVM |
| Configuration struct | separate | the environment reading pattern is the same |

Undecided, to settle with the monitors: the shapes of drawdown, high state and value points are
identical in meaning in both servers and could be shared.

## Plumbing first

The plan now extracts the shared packages before the Brazil server is built, one reviewed change per
package in dependency order, with the US tests proving nothing changed. Starting points: decimal,
errors and duration; then the scheduler and the file loader; then the outbox with its worker and
store; then notifications, the monitor framework and the update log; then the postgres core and the
tool helpers.

Two practical constraints the first extraction has to answer:

- **Builds.** Each server's image is built with its own directory as the Docker context, and its
  workflows watch only that directory. A shared module outside it is not in the build, and a change
  to it does not run the servers' checks. Building from the repository root, or tagging the shared
  module like the servers' releases and importing the tagged version, are the two ways. The release workflows,
  the dependency update list and the checks name each module and need the shared one added.
- **Other servers.** bench, keys and postgres repeat the same skeleton. Logging the version at
  startup took the same edit in four places, which is the cost of not sharing it. They are not
  part of this work, but the skeleton package should fit them.

## Decisions in the draft

These follow the spec where it speaks and are proposals where it does not. Each is open to review.

- Cash at a bank is `BANK_FIXED` with no maturity; there is no cash class.
- A lot opens with its purchase event. Sales, redemptions, amortizations, quota cuts and repayments
  name the lot; coupons and tax may not.
- A quota cut is one event per lot, so each lot's units fall by its own share of the withholding.
- Terms are typed only for accrual. Fund long or short term status is a column on the instrument,
  because it is the fund's own and can change.
- Tax category is a key, not a list, so a rule is added without a migration. UNKNOWN withholds the net.
- A snapshot stores the holding total; tax by lot is computed when asked.

## Limits of the schema

The application owns every rule over classes, methods, event types and text formats, and every rule
across tables: units only on marked holdings, quota cuts only on funds, coupons only on accrual
holdings, terms present for every accrual instrument, and a valid class and method pair. The schema
backstops numbers within a row. A lot belonging to the instrument it names is enforced, by a composite
key. The scenario run accepted an unknown class and event type, and a purchase with units on a manual
note, which is what this describes.

## Open questions

- Whether the lot of a sale is chosen by the operator or by a rule such as first in, first out; the
  schema allows either, the tax result differs.
- Whether a fund appears in the pension plan as its own holding or only through the plan's value.
- How the come-cotas event is entered, by the operator or derived from the quota history, as in the spec.
- Where the DDL of the tables the shared plumbing owns lives: a copy in each server's migrations, as
  the draft has for the outbox, or migrations that the shared module provides and each server runs.
- How the shared module is released: a path of its own with tags like the servers, or only built
  from the repository root.

## Refs

- spec: 2026-11-29-brazil-portfolio
- plan: 2026-11-29-brazil-portfolio-plan
- spec: 2026-11-13-investments-mcp
