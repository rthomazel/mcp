---
id: 2026-11-29-brazil-portfolio
type: spec
summary: Separate BRL portfolio server for a fragmented Brazilian portfolio, with accrual, marked and manual valuation, automated tax and source-backed prices.
author: Thom
created: 2026-11-29
agents: claude
updated: 2026-12-01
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
  ingestion job, notification outbox with scheduled monitors, access through LiteLLM.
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

**Structured note.** A bank structured note, illiquid until a fixed date, tracking an index that
no free source publishes. Manual value, with the index named as its reference.

**Credit line.** A bank credit line taken against the structured note, costing a share of the CDI
rate, repaid in part over time and due on the note's date. It is a liability: a negative holding
that accrues like cash at a bank, and it belongs with the note when judging the outcome.

## Data sources

What was found, with what was verified live.

- **Index rates, verified.** The Central Bank's open time series API, with no authentication.
  Daily CDI (series 12, 0.050788% per day on 2026-11-26), annualized CDI (series 4389,
  13.65% a year), daily Selic (series 11) and monthly IPCA (series 433) were all
  retrieved. Daily series queries need a date range of at most ten years, which the client
  must split. The daily and annualized CDI agree over 252 business days a year.
- **Investment funds, verified.** The CVM open data daily report files, one zip per month with
  an older history back to 2000, carry the quota value per fund by CNPJ as exact decimal text,
  published with a one business day lag. The November 2026 file was downloaded and read, and a fund's monthly return computed from the
  quota series (September 30 to October 30, 2026) matched the figure on the manager's own fact
  sheet to two decimals.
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
- **Corporate fixed income, no price source.** No free secondary market price source for CRAs,
  debentures, CDBs or LCAs. The bank app shows two values for each CRA and debenture: a curve value
  and a market value, and both are entered by the operator. Contract terms (index, spread, payment
  dates, whether principal is repaid at the end) can be read from public debenture listings and the
  issuance deed; the listings are secondary sources and the deed is the authority.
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

**Units and come-cotas.** A fund holding is units times the quota, and the unit count falls twice a
year when the advance withholding is charged, so the ledger records those reductions as events;
a unit count taken from an old purchase would overstate the holding.

**Tax lots.** Where the USD portfolio uses average cost, tax here depends on how long each
investment has been held, so each purchase keeps its own date and amount. This is a
deliberate difference from the USD spec.

**Rates.** Index rate history is stored like prices, one row per index per date.

**Curve value and market value.** For CRAs and debentures the app shows a curve value, which is
what the position is worth on its own terms, and a market value, which is what a sale would
fetch and can sit far below the curve. The curve value, not the market value, is the basis for
accrual; the market value is entered by the operator and shown beside it, because the operator
plans to sell some of these before maturity and the gap is what a sale would cost.

**Purchase yield and contract terms.** A holding bought after issue, on the secondary market, is
shown in the app with the yield at purchase, which differs from the contract rate when it was
bought above or below face value. Coupons follow the contract; the curve value is the price paid
grown at the purchase yield less the coupons received. Both sets of figures are kept.

**Coupons and principal.** Periodic payments follow a schedule of dates, normally the same day
each month or half year; a payment due on a non business day is made on the next business day,
and interest accrues up to the payment date. The principal is repaid at the end unless the terms
say it amortizes. Coupons are cash events, so the value of the holding does not rise along its
curve and total return counts the coupons received.

**Liabilities.** A debt is a holding with a negative value that accrues, with dated repayments.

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
  holding periods, plus a transaction tax in the first thirty days. The table was reproduced from
  the bank app's own figures at all four steps, with the holding counted in calendar days from
  purchase: 22.5% up to 180 days, 20% from 181 to 360, 17.5% from 361 to 720, 15% above. The
  structured note falls under the same table.
- Some products, such as the LCA, CRAs and incentivized debentures, are exempt for individuals;
  the operator's bank and broker apps show no tax on these, and public listings mark the
  debentures as incentivized.
- Fixed income funds have a semiannual advance withholding on gains (come-cotas), confirmed
  from the rules of one such fund, taken from the operator's app. The tax is charged on the last
  business day of May and November at 15% for a fund classified as long term (average portfolio
  maturity above 365 days) or 20% for short term, by reducing the number of units held, not by
  taking cash. On redemption the difference to the regressive rate for the holding period is
  charged (22.5% up to 180 days, 20% to 360, 17.5% to 720, 15% above for long term; 22.5% up to
  180 days and 20% above for short term). A transaction tax applies in the first thirty days, up to
  96% of the gain on day one and falling to zero on day thirty. The fund's own portfolio is
  exempt. The fund does not guarantee long term status. - Equity funds, from the rules of one equity fund of funds: no advance withholding; income tax of
  15% is charged only on redemption, on the gain; the transaction tax is currently zero and may
  be raised by decree up to 1.5% a day. Such a fund can also charge an exit fee, here 10% of the
  amount for an early redemption, a performance fee over a benchmark, and converts a normal
  redemption weeks after the request, so what a redemption would fetch today is less than the
  value shown.
- Tax on a fund is worked out lot by lot: a purchase that has lost value does not reduce the tax
  on another purchase that has gained. Shown by the app on an equity fund with four purchases, two
  of them in loss: the tax equals 15% of the gains of the two winning lots alone, to the centavo,
  while the net gain over all four is only a few hundred reais. So the net value of a fund is its
  gross value minus the tax of each lot with a gain, and the ledger keeps each purchase with its
  date, amount and quota.
- Checked against the app's own gain figures, which are net of estimated tax: an equity fund's
  gain is exactly 15% below the gross gain, a second equity fund is within three reais of that, a
  fund in loss shows no tax, and a fixed income fund with come-cotas shows, as the tax still to be
  paid, 15% of the gain since the last come-cotas (within 30 centavos); a second fixed income fund
  shows more than that, as expected if part of its money is under 720 days old. An incentivized
  infrastructure fund shows net equal to gross.
- The listed fixed income ETF, from the manager's own page: income tax is charged only on a
  distribution or on a redemption or sale, withheld at source, with no advance withholding. The
  rate follows the average repricing term of the fund's portfolio: 25% up to 180 days, 20% from 181
  to 720 and 15% above 720, on the condition that the portfolio holds at least 75% of the assets
  of the reference index, otherwise 30%. The base is the sale value minus the acquisition cost,
  excluding the transaction tax and the costs of the operations. A long maturity index ETF is
  expected to sit in the 15% band, which the page does not state. The holding period does not
  matter. The operator's app shows a net that implies a higher rate, which stays unexplained.
- Gap, accepted for now: the other equity funds are assumed to follow the same rule (15% on
  redemption, no advance withholding) and other fixed income funds the same rule as the fixed
  income fund above, without their own documents having been read. A fund of a different kind,
  such as a multimercado or an incentivized infrastructure fund, has no assumed rule and shows
  gross only. Each assumption is to be closed by reading that fund's rules, and each fund's record
  notes which rule is assumed and which is read.
- Funds held inside the private pension plan: the fund itself withholds no income tax for the
  plan's insurer, and charges only the transaction tax in the first thirty days. The tax that
  matters is the plan's, chosen between the regressive and progressive tables in the plan contract,
  not in the fund's rules, so it needs the plan certificate.
- The private pension plan has its own table, applying only to the gain on redemption. The operator's
  plan uses the regressive table, which public sources describe as 35% for contributions up to two
  years old, then 30%, 25%, 20%, 15% in two year steps, and 10% above ten years, counted per
  contribution. The table itself is unverified against the plan's terms.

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

- The ETF's prices come from brapi on its free plan: daily quote for updates, and history in one
  request by range, since brapi ignores date parameters (see the prices spec). The paid plan is not
  needed and is not used.
- The ETF is valued as an ordinary instrument in BRL; each fill is its own ledger entry with
  its fee, and the average cost is derived from them.
- The brokerage app is a reference to compare against, not the source of truth; where its
  figures cannot be reproduced from the fills, the fills win and the difference is noted.
- Net value of the ETF, the open funds and the pension plan is withheld until their tax rules are
  confirmed against the operator's app.
- Funds are keyed by CNPJ and subclass, since a class can have subclasses with their own
  quotas, and a repeated daily row is flagged as carried forward.
- Personal positions, amounts and dates are data, not documentation, and stay out of the
  public repository.
- Accrual follows the business day convention: 252 business days a year, the daily factor taken
  from the published CDI or from the contract's fixed rate, valued through the last business day.
  Checked against the bank app on bank fixed income, an LCA, CRAs and a debenture: matches to the
  cent or within 0.5%, with the remaining differences in how the app indexes inflation.
- The value of a CRA or debenture is entered as a pair, curve and market, as the app shows them;
  the tool derives the curve from the contract terms and compares it with the app's.
- A debt is recorded as a liability with its own accrual and dated repayments, and shown with the
  asset it was taken against.
- The ETF's prices use the daily close, not the adjusted close. The operator's purchase prices
  all fell inside brapi's high and low for their days, which validates the unadjusted figures
  without a second source.
- A holding's schedule is recorded as terms separate from the purchase: index, spread or rate,
  face value, payment frequency and day, whether and how principal amortizes, and maturity, plus
  per lot the purchase date, price paid and yield at purchase. The contract terms drive coupons;
  the purchase yield drives the curve value.
- Inflation indexing starts with whole month index figures and the operator's entered curve value
  stays the reference; the difference against the app, a few hundredths of a percent, is shown, not
  hidden. Matching the app's pro rata of the monthly index is deferred.
- Liabilities are shown as their own line with the asset they were taken against, and a net
  position line subtracts them, so the gross assets stay visible.
- Two servers, one per taxing country, and no shared storage: the existing server is renamed
  to the US server and the new one is the Brazil server. Code common to both is extracted into
  a shared module, the aggregator for shared packages, before the Brazil server is built, so it
  starts on shared plumbing instead of a copy. Top level directories hold servers, the shared module holds
  flat, descriptively named packages. There is no wrapper server over both; the agent reads
  each server and summarizes.
- Every server's image is built from the repository root, so the shared module is part of each build.
  Sharing is of code only: each server keeps its own migrations, including a copy of the tables the
  shared code reads and writes, such as the outbox and the updates log.
- The notification outbox and the monitors work as in the US server: the same event model, retry
  policy, notification channels and monitors configuration. What the Brazil monitors judge is
  their own, over BRL data, and their messages are written in reais.
- The rename of the existing server, including its released package, is its own change made
  before any Brazil code, and is kept out of the documentation change that carries this spec.
- The Brazil server is useful alone: the combined view comes after it, as a later read only
  capability, and does not block the first build.

## Open questions

- Tax for the private pension plan: the table is the regressive one and the layers match the
  contributions, and the net of the larger plan fits it. The other plan's cost is unknown and shows
  a loss (a recent fund switch is the likely cause), so its tax stays unconfirmed.
- The listed ETF's net: the manager's rule gives 15% on the gain, and the app shows more. The tool
  shows the figure from the rule and notes the difference.
- Whether a fund's unit count in the app falls at each advance withholding: the app's value for
  one fixed income fund equals its original unit count times the quota, which does not show the
  reduction the fund's rules describe. To be checked after the next withholding.
- How come-cotas events enter the ledger: the app shows the withholding as a reduction in units, so
  either the operator enters each one or the tool derives it from the fund's quota history and
  the rate, to be checked against the app twice a year.

## Refs

- idea: 2026-11-13-brazil-portfolio
- spec: 2026-11-13-investments-mcp
