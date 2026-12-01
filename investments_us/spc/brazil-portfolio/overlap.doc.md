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

## Method

The classification came first: listed instrument, bank fixed income, credit security, investment
fund, pension plan, structured note and liability. Each class was walked through the spec to find what
it needs recorded, then tables were drawn for the union. The US schema had been read before drafting, so
the overlap that appears may be partly inherited from it; the review should push back where a Brazil
table looks copied and the spec does not call for it.

## Findings

### Identical in shape

- **Updates log.** Same columns and idempotency marker. The data type list gains rates.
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
- **Events outbox, monitors and notifications.** The Brazil spec does not ask for them. If it does
  later, the outbox table is expected to be copied as it is.

## Proposed boundary

Candidates for the shared module, to be confirmed when stage 2 reads the Go of the US server. Only
the decimal and scheduler models were read for this study; the rest comes from the package layout and
the US constitution:

- the decimal type, which is exact text with no arithmetic in Go, and the input errors;
- the scheduler and its clock times, whose models describe nothing specific to the US portfolio;
- the file loader with live reload and last valid fallback, which the tax configuration needs;
- the migration runner and the server skeleton: logging, version, stdio and the container wrapper.

Stay separate: the instrument, ledger, price and snapshot stores and their SQL, valuation, tax and the
provider clients. They share vocabulary, not behavior, and extracting them would hide the
differences the Brazil spec depends on.

The updates domain and store are close to identical and could be shared, but only the Brazil data type
list differs from the US one, so that is left to stage 2 to decide.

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

## Refs

- spec: 2026-11-29-brazil-portfolio
- plan: 2026-11-29-brazil-portfolio-plan
- spec: 2026-11-13-investments-mcp
