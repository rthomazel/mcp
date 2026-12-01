---
id: 2026-12-01-brazil-foundations
type: spec
summary: Skeleton of the Brazil portfolio server on the shared module, with its configuration, its migrations and the instrument registry that holds every class of holding with the terms of each.
author: Thom
created: 2026-12-01
agents: claude
---

# Brazil server foundations

## Description

Stage 3 of the plan 2026-11-29-brazil-portfolio-plan, under the spec 2026-11-29-brazil-portfolio. It
creates the `investments_br` server so later stages add behavior to a running, tested base: the module and
its entry point, the configuration, the database with its migrations, and the registry of instruments.
It exposes no MCP tools yet; the tool surface is stage 11. Nothing here values, prices or taxes a holding.

The server is built on the shared module `pkg` (decimals, the Postgres connection and migration runner,
the server skeleton), as agreed in the overlap study. It copies no code from the US server and imports
nothing from it.

## Concepts

**Instrument.** A holding the portfolio can have. Its class decides which identifying fields it carries,
its valuation method decides how it is valued, and its tax category names the rule that taxes it. Cash at a
bank is a bank fixed income instrument with no maturity; a debt is a liability.

**Class.** One of listed (LISTED), bank fixed income (BANK_FIXED), credit security (CREDIT_SECURITY), fund
(FUND), pension plan (PENSION_PLAN), structured note (STRUCTURED_NOTE) and liability (LIABILITY).

**Valuation method.** Marked (MARKED, quantity times a price or quota from a source), accrual (ACCRUAL,
compounded from the contract terms and an index) or manual (MANUAL, the value the operator last reported).
Not every method fits every class.

| Class            | Methods            | Identity                                    |
| ---------------- | ------------------ | ------------------------------------------- |
| LISTED           | MARKED             | ticker                                      |
| BANK_FIXED       | ACCRUAL, MANUAL    | none                                        |
| CREDIT_SECURITY  | ACCRUAL, MANUAL    | none                                        |
| FUND             | MARKED             | CNPJ, optional subclass and maturity class  |
| PENSION_PLAN     | MARKED, MANUAL     | CNPJ of the fund quota, when MARKED         |
| STRUCTURED_NOTE  | MANUAL             | none                                        |
| LIABILITY        | ACCRUAL, MANUAL    | optional asset the debt is against          |

**Accrual terms.** What an ACCRUAL instrument pays: the index (CDI, SELIC, IPCA or a fixed rate), the
percent of it or the spread over it, the issue and due dates, the face value, the coupon schedule and
how the principal is repaid. They are required for ACCRUAL, optional for MANUAL (the contract terms of a
credit security valued by report) and not allowed for MARKED. They are typed columns, because amounts and
dates stay exact for the calculations in SQL.

**Tax category and basis.** The category is a key into the tax configuration, never a list in the schema.
The basis says whether the rule was read from the holding's own documents (DOCUMENTED), assumed from a
similar holding (ASSUMED) or is not known (UNKNOWN); UNKNOWN withholds the net value later.

## Behavior

### Registering an instrument

Registering takes the instrument with its terms and stores both in one unit of work, or neither. The
application normalizes and validates; the database backstops numbers within a row only, as decided for the
schema.

Normalization trims every text, upper-cases the class, method, tax category, basis, ticker, maturity class
and the terms' index, coupon frequency and amortization, and reduces the CNPJ to its digits.

Validation:

- name, class, method, tax category and basis are required, the class is known and the method is allowed
  for it.
- a LISTED instrument has a ticker and no CNPJ; a FUND has a CNPJ and no ticker; a PENSION_PLAN has a CNPJ
  exactly when MARKED; every other class has neither.
- a CNPJ is 14 digits. A subclass needs a CNPJ; a maturity class needs a FUND.
- a reference is for MANUAL instruments only; the asset a debt is against is for a LIABILITY only, and must
  be a registered instrument that is not a liability itself.
- the terms follow the method as above, and valid terms have: a known index; a percent over zero that is
  100 unless the index is CDI or SELIC; a spread of zero or more, over zero for a fixed rate; an issue date,
  and a due date after it when given; a face value over zero when given; a coupon frequency of NONE, MONTHLY,
  SEMIANNUAL or ANNUAL, where anything but NONE needs a due date and a coupon day from 1 to 31, and NONE has no
  coupon day; an amortization of BULLET or AMORTIZING.

A ticker, and a fund key of CNPJ and subclass, are unique. Registering a taken one fails with the
instrument-exists error. Any other violation is invalid input. The instrument is returned with its id.

### Listing and reading

Listing returns every instrument with its terms, ordered by name and id. Reading one by id returns the
instrument-not-found error for an unknown id.

### Configuration

The server reads `INVESTMENTS_BR_MCP_*` environment variables. The database DSN is required. The market
timezone, default America/Sao_Paulo, names the zone of the B3 trading day; it must be a known zone.

### Startup

The server logs its name and version first, loads the configuration, opens the database, applies the
migrations of its own `db/migrations` (the outbox and updates log tables are its own copies, as decided in
the plan) and serves MCP over stdio. A failure at any step is fatal.

## Errors

- Invalid input, wrapping the reason, for every validation failure.
- Instrument exists, for a taken ticker or fund key.
- Instrument not found, for an unknown id.

## Non-goals

- MCP tools, the ledger, lots, rates, valuation, market data, tax, snapshots, monitors and the outbox
  worker. Their stages add them.
- The Docker image, release workflow and deployment; stage 12.

## Open questions

- Whether PENSION_PLAN holds its funds as instruments; the model keeps the plan as one holding.

## Refs

- spec: 2026-11-29-brazil-portfolio
- plan: 2026-11-29-brazil-portfolio-plan
