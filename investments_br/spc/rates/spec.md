---
id: 2026-12-01-brazil-rates
type: spec
summary: Index rate history for the Brazil server, CDI, SELIC and IPCA from the Central Bank, with the business calendar, ingestion, and gap checks against that calendar.
author: Thom
created: 2026-12-01
agents: claude
---

# Index rates

## Description

Accrual holdings grow against an index, so the server keeps the history of the indexes it needs: CDI and
SELIC, daily, and IPCA, monthly. It loads them from the Central Bank's open time series API, keeps them current
with a daily job, and checks the stored series against the business calendar so a missing day is found and not
silently valued as no growth. Stage 5 of the plan 2026-11-29-brazil-portfolio-plan, under the spec
2026-11-29-brazil-portfolio and the core spec 2026-12-01-brazil-core.

## Concepts

**Rate.** The value of an index on a date, stored as the exact decimal text the source gives, one row per index
and date. CDI and SELIC are the percent per business day, for that day. IPCA is the percent of the month, dated
the first day of that month.

**Business calendar.** The business days of the national fixed income market: weekdays except the national
holidays. These are 1 January, Carnival Monday and Tuesday, Good Friday, 21 April, 1 May, Corpus Christi,
7 September, 12 October, 2 November, 15 November, 25 December and, from 2024, 20 November. 24 and 31 December are
business days. Easter, and the holidays that follow it, are computed. The calendar is stored a year at a time, in
the database, because the SQL calculations count business days.

**Gap.** A business day of a daily index with no stored rate, or a month with no IPCA figure. The opposite is
also reported: a rate dated on a day the calendar calls a holiday, which points at the calendar.

## Behavior

### Source

The Central Bank's time series API needs no authentication. The series are 12 (CDI), 11 (SELIC) and 433 (IPCA).
Each answers a date range with rows of a date, written day/month/year, and a value as exact decimal text. A range may
span at most ten years, so a longer one is asked for in windows. A range with no published value is answered with
status 404, which is no rate, not a failure. Seen live on 2026-12-01: CDI 0.050788 per day on 2026-11-26,
IPCA of October 2026 dated 2026-10-01, SELIC published for 2026-11-30 a day before CDI.

The calendar was compared with the live CDI of November 2026: it has no rate on 2 November or 20 November, and none
is missing otherwise.

### Storing

Storing rates is idempotent: a rate for an index and date already stored is replaced only if its value differs, and
the count returned is what changed. Validation is of the rate alone: a known index, a date, a decimal value, and an
IPCA date on the first day of its month. One invalid rate stores none of the batch. Rates are listed newest first by
index and range, with a limit that defaults to 100 and is capped at 500.

### Gap check

The check takes an index and a range, inclusive, and returns the missing dates and the unexpected ones. The end of the
range is the caller's choice, because the rate of the last business day is published after it, and the figure of
a month in the weeks after it.

### Ingestion

A daily job, at run times in the market timezone (default 08:00), brings each index up to today. For each index it
fetches from the day after the newest stored rate, or the month after for IPCA, or from the history start when there
is none (default 2018-01-01), up to today; stores them; checks the gaps from there to the newest stored rate; and
logs one row in the updates log with data type `rates`, the index as its reason, the range and the records stored.
A completed row means no gap, an incomplete row has the gaps in its message, and a failed row has the error. An index
that fails does not stop the others. The job keeps the business calendar two years ahead.

Nothing is fetched when the newest stored rate is today's, and an empty answer is not an error: the next run asks again
from the same date. Rates already stored are never fetched again, so a revision at the source is not seen.

## Errors

- Invalid input, wrapping the reason, for an unknown index, a malformed rate, a reversed range or a negative limit.

## Non-goals

- Treasury bond rates and the USD/BRL rate.
- Revising a stored rate from the source.
- Choosing the run time from the source's publication time, which is unknown: the default is a hypothesis to adjust.

## Open questions

- When the Central Bank publishes the daily CDI. It was not out for 2026-11-30 at 00:43 in São Paulo.
- Whether a holiday the calendar misses, or one added by law, needs the stored year rebuilt by hand; it does today.

## Refs

- spec: 2026-11-29-brazil-portfolio
- spec: 2026-12-01-brazil-core
- plan: 2026-11-29-brazil-portfolio-plan
