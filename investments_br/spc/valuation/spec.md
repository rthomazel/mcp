---
id: 2026-12-01-brazil-valuation
type: spec
summary: Gross value of every Brazil holding on a date by marked price, accrual against an index or reported value, with the flags that keep an unreliable value from looking reliable.
author: Thom
created: 2026-12-01
agents: claude
---

# Valuation

## Description

The value of each holding on a date, in reais, by the method of its instrument. Stage 6 of the plan
2026-11-29-brazil-portfolio-plan, under the spec 2026-11-29-brazil-portfolio, on the core spec 2026-12-01-brazil-core
and the rates spec 2026-12-01-brazil-rates. It values gross: tax and the net figure are stage 8. The growth of accrual holdings is
worked out in Go in exact decimals, from the business days and rates the database holds; the rest of the
figures are read as text.

## Concepts

**Held.** A holding is valued on a date when it has a lot opened on or before it.

**Marked value.** The units held on the date times the latest price or quota on or before it. The units are the
sum of the ledger's units up to that date. A holding whose units are all sold is worth zero, with no price needed.

**Accrued value.** The sum over the lots of the principal grown from its opening date to the date, less every
amortization, redemption, repayment and coupon grown from its own date. The principal is the cash that opened the
lot. Cash paid out reduces the balance by its amount; the tax on it is a separate event and does not touch the value.
Accrual stops at the due date: a later date has the value at the due date.

**Growth.** Over the business days from a start, inclusive, to an end, exclusive: the money works from the first day,
and the end day is not yet counted, so the value of a date rests on the last business day before it.

- CDI and SELIC: each day's rate, as a percent per day, times the percent of the index of the terms, compounded
  day by day, over the stored rates of those days.
- IPCA: the whole monthly figures from the month before the start month to two months before the end month, so
  every figure used is published. This is an approximation of how the bank apps index inflation, which pro rate
  the month; the difference to the operator's own figure is shown, not hidden.
- Every index, and a fixed rate alone: the annual spread over the index, or the fixed rate, as 252 business days a year.

**Purchase yield.** A lot opened with a yield at purchase grows with that yield in place of the terms' spread, or as
the fixed rate: the yield of a holding bought after issue, not the contract's.

**Reported value.** What the operator last reported, with its date: the value of a manual holding, and for an accrual
holding the curve figure the bank app shows, with an optional market value beside it, what a sale would fetch.
Reports are stored one per holding and date and replace one for the same date; a debt is entered as a positive amount.

**Carried forward.** No new source value arrived that day and the last is kept: a price older than the date, a quota
the source repeated, a report older than the date. The value date says which date the value rests on.

**Incomplete.** Reasons the value is not to be trusted as it stands, listed with the value: a missing rate, a price or
report older than its limit, no source value at all, a coupon that cannot be placed. A value is never silently wrong.

## Behavior

### Valuing

Valuing takes a date and optionally one holding, and returns for each holding held, ordered by name then id: its class,
method, units (marked holdings), gross value, value date, whether it is carried forward, the market value of its latest
report, the curve check and the reasons it is incomplete. A liability's gross value is negative.

Totals add the holdings' gross values, as before, and also split them: `assets_gross` adds the assets, a credit security
at its market value when it has one, which is the figure a broker app shows as its total; `liabilities` adds the
liabilities, negative; `net_worth` is the two together. `gross_value` stays the sum of every holding at its own value, so
the two views sit side by side. All three are empty when a holding has no value.

**Amounts in the tools.** `get_portfolio` and `get_snapshots` write every BRL amount (values, tax, net, market value, the
figures of a lot and of the curve check, the totals) rounded to cents; units and the stored figures keep their
precision. With a foreign currency on (`FOREIGN_CURRENCY`, USD by default; EUR or NONE), each holding, snapshot and
totals object also carries the same figures in that currency, rounded to cents, under its lower case code (`usd`,
`eur`): `gross_value`, `estimated_tax`, `net_value` and `market_value` for a holding, and the six totals for totals.
The totals are converted from the BRL totals, not summed from rounded holdings. A response carries `fx`, the
`currency`, the `rate` in BRL per unit and the `rate_date` of the close it used: the close of the latest day on or
before the valuation date. `get_snapshots` carries one per day, each day at its own close. The rate comes from the
provider of the foreign currency (see the notifications spec); the lots keep BRL alone. With the foreign currency off,
or no rate, the `fx` member and the foreign figures are absent and BRL is unchanged. The rates are fetched in one
request per currency pair for all the days of a call, and kept in memory: the closes of settled days for good, those of
the last two days for an hour, so a repeated call asks no one and a failure serves what is held.

- Marked: no price on or before the date leaves the value empty and the holding incomplete. A price older than the limit
  (default 5 days) is incomplete, and the value is still given.
- Manual: no report leaves the value empty and incomplete; a report older than the limit (default 10 days) is incomplete.
- Accrual: the number of business days without a rate, or months without an IPCA figure, is the missing rates, which makes
  the holding incomplete and the value that of the rates there are. Business days after the latest rate of a daily index
  (CDI, SELIC) are not counted while that rate is at most 3 days (`STALE_RATE_DAYS`) older than the end of the window:
  they are only not yet published. A day missing before the latest rate, a window with no rate at all, and a latest rate
  older than the limit are always counted. The value date of a daily-index holding is the last day that has a rate. A holding with no terms cannot accrue.
- A coupon that names no lot goes to the only lot open on its date; with several it cannot be placed, and is counted as
  a reason the holding is incomplete.

The business calendar of every year from the first holding's date to the date is ensured before valuing.

### Curve check

For an accrual holding with a report on or before the date, the value from the terms is also taken on the date of that
report and returned beside the reported curve figure. The two are the same for a holding whose terms are the app's, and a
difference is information: the app's indexing, or a purchase yield not entered.

### Reporting a value

Reporting takes the holding, the date, the gross value and optionally the market value and notes. The amounts are over
zero; the market value is for credit securities only; marked holdings take no report; the holding must exist.

## Errors

- Invalid input, for a missing date, a bad amount, a report on a marked holding or a market value on another class.
- Instrument not found, for a report on an unknown holding.

## Non-goals

- Net value and tax; stage 8. Snapshots of the values; stage 9.
- Prices and quotas themselves: stage 7 stores them, and valuation reads whatever is stored.
- The expected coupon schedule; coupons are recorded events.
- Matching the apps' pro rata of the monthly inflation figure.

## Open questions

- Whether the purchase yield replaces the spread for an index paying a percent of the index, such as 110% of CDI: it is
  taken as a spread in this version.
- The convention of the first and last day of accrual, from the purchase date inclusive to the valuation date exclusive.
  Checked against the bank app's figures only once the operator's data is loaded.
- The size of the two month lag for IPCA against the apps.
- A redemption's cash is the gross amount taken out; if the operator records it net of tax, the balance falls too little.

## Refs

- spec: 2026-11-29-brazil-portfolio
- spec: 2026-12-01-brazil-core
- spec: 2026-12-01-brazil-rates
- plan: 2026-11-29-brazil-portfolio-plan
