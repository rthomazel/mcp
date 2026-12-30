---
id: 2026-12-30-stock-discovery-monitor
type: idea
summary: Daily scan of the whole US equity universe that ranks promising companies the operator does not own, from momentum, relative strength, volume, 52-week highs and catalysts, fed by bulk end-of-day files.
author: Thom
created: 2026-12-30
agents: claude
---

# Stock discovery monitor

## Status

Idea only. Everything below is to be decided, including whether this lives in the Investments MCP or as a separate server.

## Idea

A monitor that scans the US equity universe every trading day and surfaces companies the operator does not currently hold that look promising.
It looks for improving momentum, relative strength, unusual volume, 52-week highs and catalyst-driven moves, not a list of the day's top gainers.
The output is a ranked discovery feed: the operator reviews unfamiliar names and decides which deserve research.

LLM analysis of a company and its news may be layered on top for the names that rank well.
The core ranking must work without it.

## How it differs from the existing server

- The Investments MCP tracks what is owned: its price refresh covers held instruments only.
  Discovery needs the whole market, roughly 20,000 listed stocks, and exists precisely for names the operator does not know.
- The technical indicators idea computes indicators for holdings.
  Discovery needs a similar set across the universe and then ranks by it, so the two should share definitions, not code paths that drift apart.
- The base spec leaves broad market research to a separate workflow.
  Discovery is that edge, which argues for it being its own bounded area.

## Data approach

Pull bulk end-of-day files, one per trading day, instead of one request per ticker.
Ingestion adds about 20,000 rows per trading day, about 5 million a year, which is a modest load for PostgreSQL.

Candidates discussed:

- **Massive (formerly Polygon.io):** downloadable daily US stock aggregates.
- **Nasdaq Data Link, including Sharadar:** bulk datasets, with a quality reputation for adjusted history and delisted names.
- **Tiingo:** already the provider for held instruments; useful as a supplement, for example to enrich a shortlist.

Whether Tiingo offers a bulk daily file on the current plan has not been checked.

## Storage

PostgreSQL holding four things: the stock universe, historical daily prices, calculated indicators and discovery history.
Discovery history is what makes the feed reviewable over time: when a name first appeared, how it ranked, and what the operator decided.

## Signals

Rank on a combination, not a single filter:

- Momentum that is improving, not just high.
- Relative strength against the market or a benchmark.
- Volume well above the stock's own recent norm.
- Proximity to or a break of the 52-week high.
- Catalyst-driven movement: a large move on abnormal volume, as opposed to drift.

## Gaps to resolve

- **Universe hygiene.** The universe includes penny stocks, thin issues, ETFs, funds, warrants and preferred shares.
  Without liquidity and price floors and a security-type filter the feed fills with noise.
- **Adjusted history.** Splits and dividends distort raw closes, so momentum and 52-week highs need adjusted prices.
  A bulk daily file gives that day's raw bar, so splits have to be detected and history repaired, as the split-check feature already worries about for holdings.
- **Survivorship.** A backtest or a history of past rankings is misleading if delisted names are missing from the data.
- **Excluding what is owned.** The held set lives in the Investments MCP database.
  A separate server needs a way to learn it: a periodic export, a read-only call, or a configured list.
- **Ranking is opinionated.** Weights and thresholds will need tuning against what the operator actually finds useful.
  Recording the operator's decisions in discovery history gives the data to tune against.
- **Catalyst detection without news.** Abnormal volume with a gap is a proxy; knowing why needs news, which is the optional LLM layer.
- **Provider licensing.** Redistribution is not a concern for a personal system, but terms for bulk files and commercial versus personal plans should be checked.

## To be decided

- One server or two. The hub idea says to consolidate only if the shared core does not bend.
  Here the data volume (a market-wide table against a handful of holdings), the refresh job and the audience of the tools all differ, which points to a separate server in this repository with its own database, reusing the shared packages for scheduling, notifications and the MCP plumbing. Not decided.
- Which provider for the bulk files, after checking coverage, history depth, delisted names, adjusted prices and cost.
- Which signals ship first, and whether the ranking is a weighted score or a set of named screens.
- Whether the feed is pulled by the agent on request, pushed as a daily Telegram digest through the notification outbox, or both.
- How decisions are recorded: dismissed, watching, promoted to research, bought.
- Whether to store computed indicators or compute them on request; at this scale, storing the latest day's indicators for the universe is likely worth it.
- Which LLM analysis to attach to a shortlisted name, and when.

## Related

- 2026-11-15-technical-indicators
- 2026-11-13-financial-automation-hub
