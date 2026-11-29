---
id: 2026-11-29-brazil-portfolio
type: spec
summary: Separate BRL portfolio server for a fragmented Brazilian portfolio, with accrual, marked and manual valuation, automated tax and source-backed prices.
author: Thom
created: 2026-11-29
agents: claude
---

# Brazil portfolio

## Status

Draft. It grows out of the idea 2026-11-13-brazil-portfolio, which it supersedes, and a data
source discovery done on 2026-11-28 and 2026-11-29. Findings marked unverified come from
search results or recollection, not from a live call, and must be confirmed before they are
relied on.

## Intent

Track a Brazilian portfolio in BRL that is much larger than the USD one and more varied: a
listed ETF, many fixed income products, investment funds, a private pension plan and an
illiquid structured note. The point is trustworthy valuation, performance and, new here,
tax computed by the tool instead of by the operator.

It is a sibling of the Investments MCP, not an extension. The USD portfolio spec stays
unchanged, and its non-goals about non-USD instruments and FX continue to hold for it.

## Scope

Included:

- A separate server with its own database, BRL only, built with the same design elements as
  the USD one: ledger of events, daily snapshots, updates log, provider boundary,
  ingestion job, access through LiteLLM.
- Three valuation methods, chosen per holding: marked price, accrual against a rate index,
  and manually reported value.
- Tax computed from the purchase date and the product's rules.
- Daily values for every holding that has a retrievable source.
- A weekly manual check routine for holdings with no source.
- A combined read-only view of both portfolios, as a later capability.

## Non-goals

- Merging the two portfolios' data, tables or ledgers. There is no combined total stored.
- Brokerage integration and automated trading.
- Secondary market pricing of fixed income. No free source was found; see the holdings below.
- Tax filing. The tool estimates tax to value holdings net; it does not produce declarations.

## The portfolio

The holdings themselves are kept out of this repository, which is public. Only the kinds of
holding that drive the design are described; positions, amounts, dates and identifiers live
in the database.

**Listed ETF.** A fixed income index ETF on the B3 stock exchange. It behaves like the USD
instruments: a ticker, daily prices, quantity times price, with each purchase kept as its
own fill with its own fee.

**Cash at a digital bank.** Pays a share of the CDI rate. Accrual.

**Bank fixed income.** CDBs and LCAs paying a percentage of the CDI until a due date. The
bank app shows gross and net value. Accrual with tax.

**Corporate fixed income.** CRAs and debentures with different issuers and due dates, expected
to pay an index plus a spread. Accrual from the terms, or manual. These are meant to be sold
on the secondary market rather than held to maturity, so a gain over accrual is possible but
not required to be tracked daily.

**Investment funds.** Several open funds, valued by the fund's daily quota. Some funds have
subclasses, each with its own quota, so a fund is keyed by CNPJ and subclass.

**Private pension plan (VGBL).** Holds public CVM funds with daily quotas. Gross values are
before tax; the operator's understanding, to confirm, is that nothing is taxed until
redemption.

**Structured note.** A bank structured note, illiquid until a fixed date. Manual value.

## Data sources

What was found, with what was verified live.

- **Index rates, verified.** The Central Bank's open time series API, with no authentication.
  Daily CDI (series 12, 0.050788% per day on 2026-11-26), annualized CDI (series 4389,
  13.65% a year), daily Selic (series 11) and monthly IPCA (series 433) were all
  retrieved. Daily series queries need a date range of at most ten years, which the client
  must split. The daily and annualized CDI agree over 252 business days a year.
- **Investment funds, verified.** The CVM open data daily report files, one zip per month with
  an older history back to 2000, carry the quota value per fund by CNPJ as exact decimal text,
  published with a one business day lag. The November 2026 file was downloaded and read.
  Funds are registered after the 2025 rule change as classes and subclasses, so the lookup
  key and the handling of a subclass need a design decision. Whether the pension plan funds
  appear in this file is unverified.
- **Index ETFs are not in the CVM files, verified.** IMAB11 is a registered fund but has no rows
  in the daily report, so the ETF needs a market price source.
- **B3 historical quotations file does not cover IMAB11, verified.** The COTAHIST annual
  files (public, one zip per year, fixed width, exact two decimal prices) hold equities and
  equity index ETFs, but not the fixed income ETFs: IMAB11 has no rows in the 2022 or 2025
  files, while other ETFs from the same issuer do. It is not a source for this holding.
- **ETF prices from brapi, partly verified.** Four sample tickers work without a key; others
  need a free token. A quote and three months of daily history were retrieved for PETR4,
  with float prices and an adjusted close. Free tier limits (about fifteen thousand
  requests a month, one ticker per request, about thirty minutes of delay, three months
  of history) come from secondary sources and need confirming with the token. It
  keeps the daily values current after the one time history load. The paid tier is not needed, since
  history is a one time load.
- **Exchange rate, verified.** Tiingo, already used by the USD portfolio, returns daily USD/BRL.
  It is only needed for the combined view.
- **Government bonds.** No holdings today. The Treasury's daily rates and unit price file was
  downloaded and works, for later.
- **Corporate fixed income, found none.** No free secondary market price source for CRAs,
  debentures, CDBs or LCAs. Valuation is accrual from terms plus a weekly manual check of the bank
  app.
- **Sources that are not usable.** The Treasury's commercial site and the main B3 site return a
  bot challenge. Yahoo Finance and Stooq are not reachable from the current environment and
  are unofficial.

## Concepts

The USD concepts apply: instruments, transactions, prices, snapshots, updates. What differs:

**Instruments** carry a valuation method and, for accrual holdings, their terms: the index,
the percentage of it or the spread over it, the issue and due dates, and the tax category.

**Valuation.** The value on a date is one of three. A marked value is quantity times a daily
price or fund quota from a source. An accrued value compounds the invested amount by the
index over the days held, per the terms. A manual value is what the operator last reported,
with its date, and is shown as stale after a period.

**Gross and net.** Every value has a gross figure and a net figure after estimated tax and
fees, so the app's two numbers can be compared with the tool's.

**Tax lots.** Where the USD portfolio uses average cost, tax here depends on how long each
investment has been held, so each purchase keeps its own date and amount. This is a
deliberate difference from the USD spec.

**Rates.** Index rate history is stored like prices, one row per index per date.

## Behavior

### Valuation and snapshots

Daily snapshots follow the USD design: one row per holding per date, with the quantity or
principal, the value used, the date of that value and gross and net amounts. A holding with
no new source value that day keeps its last value and is flagged as carried forward, so a
snapshot is never silently wrong. Accrual holdings advance every business day from the
index rates; a rate not yet published for a date leaves the snapshot incomplete, as a
missing price does in the USD design.

### Tax

Tax is computed from rules held as configuration, not code, because they change. As the
operator describes them, income tax is withheld at the source and depends on the holding
period, so the purchase date is required for every lot. Recollection, unverified and to be
confirmed against current rules before it is specified further:

- Bank fixed income and ordinary funds use a regressive table with higher rates for shorter
  holding periods, plus a transaction tax in the first thirty days.
- Some products, such as the LCA and certain CRAs and debentures, are exempt for individuals.
- Open funds have a semiannual advance withholding on gains.
- The private pension plan has its own table, chosen at purchase, applying only to the gain on
  redemption.

The tool shows net value and the estimated tax due if a lot were redeemed on a date. Where
a product has an unknown or changed rule, the net figure is withheld and the gross is shown.
Whether the figure matches the app is how the operator verifies it.

### Separation and the combined view

The two portfolios are separate servers with separate data, because taxation, currency and
valuation methods differ. The operator wants to look at both together. This is a read-only
capability, later, that reads both and converts BRL to USD with the Tiingo rate for display
only. Nothing is stored combined. Whether it lives in a third small server or in one of
the two is open.

### Manual holdings

Holdings with no source are valued from operator entries, each with a date. The agent
reminds the operator weekly about stale values. This covers the structured note and any
corporate bond marked above accrual.

## Decisions

- The ETF's prices come from brapi on its free plan: daily quote for updates, and history in
  consecutive 90 day windows. The paid plan is not needed and is not used.
- The ETF is valued as an ordinary instrument in BRL; each fill is its own ledger entry with
  its fee, and the average cost is derived from them.
- The brokerage app is a reference to compare against, not the source of truth; where its
  figures cannot be reproduced from the fills, the fills win and the difference is noted.
- Net value of the ETF is withheld until its tax rule is confirmed.
- Funds are keyed by CNPJ and subclass, since a class can have subclasses with their own
  quotas, and a repeated daily row is flagged as carried forward.
- Personal positions, amounts and dates are data, not documentation, and stay out of the
  public repository.

## Open questions

- The tax rule for the ETF: sources disagree between a flat rate and a rate set by the
  fund's average portfolio duration, and on whether there is an advance withholding.
- Whether brapi's ETF prices are adjusted, and how to validate them without a second source.
- Exact tax rules and tables for each product, to confirm in a separate step.
- Single server or two, for the combined view; and whether the two portfolios share a Go
  module for the common design elements.
- Whether the combined view is needed before the Brazil portfolio is useful alone.
- How to record accrual terms for CRAs and debentures whose index is IPCA or a prefixed rate.

## Refs

- idea: 2026-11-13-brazil-portfolio
- spec: 2026-11-13-investments-mcp
