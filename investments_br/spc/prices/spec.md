---
id: 2026-12-01-brazil-prices
type: spec
summary: Prices of the marked holdings for the Brazil server, exchange closes from brapi and fund quotas from the CVM daily files, loaded by a daily job.
author: Thom
created: 2026-12-01
agents: claude
---

# Prices

## Description

A marked holding is worth its units times its latest price. The server keeps the daily price of each: the close of
a listed instrument from brapi, and the quota of a fund, or of a pension plan valued by a fund, from the daily files of
the CVM. A daily job brings each held instrument up to date and the valuation reads the result. Stage 7 of the plan
2026-11-29-brazil-portfolio-plan, under the spec 2026-11-29-brazil-portfolio and the core spec 2026-12-01-brazil-core;
the valuation spec 2026-12-01-brazil-valuation reads what this stores.

## Concepts

**Price.** One row per instrument and date: the price as exact decimal text, and for a listed instrument the day's high,
low and volume. For a listed instrument it is the unadjusted close; for a fund it is the quota.

**Priced instrument.** A MARKED instrument that has been held, that is, with a lot, and has a source key: a ticker (brapi)
or a CNPJ and subclass (CVM). One without either is not priced by the job, so its price is entered by hand. An instrument
never held is not loaded.

**Carried forward.** A fund quota equal to the previous day's quota of the same fund. The row is stored and flagged,
not dropped, since the valuation tells the operator the quota did not move.

## Behavior

### Sources

**brapi** (brapi.dev) answers `GET /api/quote/{ticker}?interval=1d&range=R` with the quote and, in
`historicalDataPrice`, a row per day: a date as Unix seconds, `close`, `high`, `low` and `volume`. Seen live on
2026-12-01 for IMAB11. The dates are midnight in São Paulo, so a row's date is the calendar date in that zone. The API
reads a key as a bearer token, and some tickers work without one. A `range` of 1d, 5d, 1mo, 3mo, 6mo, 1y, 2y, 5y,
10y or max picks the history, counted back from today; `fromDate` and `toDate` are ignored (tried live), so the
decision of the portfolio spec to load history in consecutive 90 day windows cannot be followed: the client asks the
smallest range that reaches the first date wanted, once. The plan's history limit is whatever the key allows; a range it
refuses is an error of the update, not a silent short history. Prices are the close, not the adjusted close.

**CVM** (dados.cvm.gov.br) publishes one zip per month, `inf_diario_fi_YYYYMM.zip`, holding a semicolon separated file
with one row per fund class, or subclass, per day: `CNPJ_FUNDO_CLASSE`, `ID_SUBCLASSE` (empty when there is none),
`DT_COMPTC` (the date as year-month-day) and `VL_QUOTA` as exact decimal text. The CNPJ is written with punctuation; the
server holds only its digits. Files exist from 2021-01, and a month not yet published or older is answered with 404,
which is no data. A file is about ten megabytes and is read once per month for every fund wanted. The quota of a day
is published after the next business day.

### Storing

Storing prices is idempotent: a price for an instrument and date already stored is replaced only when it differs, and
the count returned is what changed. Validation is of the row alone: a known instrument, a date, a price over zero, a high
at or over the price and a low at or under it, a volume of zero or more. One invalid price stores none of the batch.
Prices are listed newest first by instrument and range, with a limit that defaults to 100 and is capped at 500.

### Ingestion

A daily job, at run times in the market timezone (default 19:00, after the close and brapi's delay), loads the
priced instruments. Each is brought from the day after its newest stored price, or from the date of its first lot when it
has none, up to today. Listed instruments are asked one at a time. Funds are asked together, so a month's file is read
once; a fund keeps only the rows from its own first date. Each instrument logs one row in the updates log with data type
`prices`, its ticker or CNPJ as the reason, the range and the records stored; a completed row has no error and a failed row
has it. An instrument that fails does not stop the others.

An empty answer is not an error: a day not published yet is asked again from the same date. A fund quota equal to the
day before's, counting the last stored price before the range, is stored with carried forward set. A price already stored
is not fetched again, so a revision at the source is not seen.

## Errors

- Invalid input, wrapping the reason, for a malformed price, an unknown instrument, a reversed range or a negative limit.

## Non-goals

- Prices of instruments without a source key, and corrections by hand: the MCP surface stage adds a tool to enter them.
- Gap checks against a trading calendar: the valuation flags a stale or carried price already.
- Quotas before 2021-01, which sit in the older yearly files with another layout.
- Government bonds and the USD/BRL rate.
- Revising a stored price.

## Open questions

- Which history the brapi key in use allows; a 1y range worked live for a ticker, but the plan of the key was not read.
- When the CVM publishes a day's quota; the default run time only guarantees the previous day.
- Whether pension plan funds appear in the CVM daily file; the portfolio spec left it unverified.

## Refs

- spec: 2026-11-29-brazil-portfolio
- spec: 2026-12-01-brazil-core
- spec: 2026-12-01-brazil-valuation
- plan: 2026-11-29-brazil-portfolio-plan
