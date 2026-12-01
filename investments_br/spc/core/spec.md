---
id: 2026-12-01-brazil-core
type: spec
summary: Core of the Brazil portfolio server on the shared module: configuration, migrations, the instrument registry that holds every class of holding with its terms, and the ledger of events and tax lots.
author: Thom
created: 2026-12-01
agents: claude
---

# Brazil server core

## Description

Stages 3 and 4 of the plan 2026-11-29-brazil-portfolio-plan, under the spec 2026-11-29-brazil-portfolio.
It creates the `investments_br` server so later stages add behavior to a running, tested base: the module and
its entry point, the configuration, the database with its migrations, the registry of instruments and the
ledger of events with its tax lots. This spec is the core and keeps growing with it; other features get their
own specs. It exposes no MCP tools yet; the tool surface is stage 11. Nothing here values, prices or taxes a holding.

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

**Event.** A ledger entry on one instrument, never edited: a correction deletes the bad row and records the
corrected one, administratively. It carries the units that moved, the cash that moved against the holding,
the part of that cash that was a fee, when it was executed and the date it economically applies to, which the
caller supplies.

**Tax lot.** One investment with its own date and amount, because tax depends on how long each has been held.
A purchase opens a lot; so does a borrowing, for a debt. Later events on the holding name the lot they act on.
A lot may carry the yield at purchase of a holding bought after issue, which drives its curve value later.

| Event        | Units       | Cash     | Lot      | Instruments                                   |
| ------------ | ----------- | -------- | -------- | --------------------------------------------- |
| PURCHASE     | in          | out      | opens    | any but a liability                           |
| SALE         | out         | in       | required | marked                                        |
| REDEMPTION   | out         | in       | required | any but a liability                           |
| AMORTIZATION | none        | in       | required | any but a liability                           |
| QUOTA_CUT    | out         | none     | required | funds                                         |
| COUPON       | none        | in       | optional | any with contract terms                       |
| TAX          | none        | out      | optional | any but a liability                           |
| BORROW       | none        | in       | opens    | liabilities                                   |
| REPAYMENT    | none        | out      | required | liabilities                                   |

Units move only on marked holdings; on the others the principal is the cash amount and units stay zero. A fee
is part of the cash amount, never in addition to it, and applies to purchases, sales and redemptions.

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

### Recording an event

Recording takes an event and stores it, with the lot it opens, in one unit of work. It serializes with the
other writers of the same instrument, so two concurrent sales cannot both pass the balance check.

Validation of the event itself: a known type; decimal amounts, an empty amount meaning zero; executed at and
effective date present; notes of at most 1000 characters; a fee of zero or more; the sign of the cash as the
table says; the lot as the table says; a yield at purchase only on a purchase, over zero.

Validation against the instrument, which must be registered: the type is allowed for its class, method and terms
as the table says; units are zero unless the instrument is marked, and then have the direction the table says.
A lot named by an event must exist, belong to the same instrument and be opened on or before the event's
effective date. After the event no lot may hold fewer than zero units at any point of its history in ledger order,
which is effective date, then execution time, then id. The principal of a lot valued by accrual is not checked: what
a redemption returns includes interest, which only the valuation stage can tell.

The result is the stored event, with the id of the lot it opened or acts on.

### Listing

Events are listed newest first in ledger order, by instrument, lot, type or a range of effective dates, with a
limit that defaults to 100 and is capped at 500. A reversed range, an unknown type or a negative limit is invalid input.

Lots are listed by instrument, oldest first, each with its opening date, its yield at purchase, the principal
that opened it as a positive amount and the units it holds now.

### Configuration

The server reads plain environment variables, set in the `.env` of the service directory, so they carry no
prefix. `DSN`, the database connection string, is required. `MARKET_TIMEZONE`, default America/Sao_Paulo,
names the zone of the B3 trading day; it must be a known zone.

### Startup

The server logs its name and version first, loads the configuration, opens the database, applies the
migrations of its own `db/migrations` (the outbox and updates log tables are its own copies, as decided in
the plan) and serves MCP over stdio. A failure at any step is fatal.

## Errors

- Invalid input, wrapping the reason, for every validation failure.
- Instrument exists, for a taken ticker or fund key.
- Instrument not found, for an unknown id.
- Negative balance, for an event that would leave a lot with fewer than zero units.

## Non-goals

- MCP tools, rates, valuation, market data, tax, snapshots, monitors and the outbox worker. Their stages
  add them. Positions as a whole, and the snapshot rebuild an event may call for, come with valuation and snapshots.
- Choosing the lot of a sale by a rule such as first in, first out: the operator names it for now.
- The Docker image, release workflow and deployment; stage 12.

## Open questions

- Whether PENSION_PLAN holds its funds as instruments; the model keeps the plan as one holding.
- Lot selection by rule, and how come-cotas events are entered, when the tax stage needs them; the ledger takes both as recorded events.

## Refs

- spec: 2026-11-29-brazil-portfolio
- plan: 2026-11-29-brazil-portfolio-plan
