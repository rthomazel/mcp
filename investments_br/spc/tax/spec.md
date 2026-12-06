---
id: 2026-12-02-brazil-tax
type: spec
summary: Estimated income tax and transaction tax of each lot, from rules held as configuration, so every holding has a net value beside its gross, or says why it has none.
author: Thom
created: 2026-12-02
agents: claude
---

# Tax

## Description

Every valuation has a gross figure and, when the rules for the holding are known, a net figure after the tax that
redeeming it on the date would cost. The tax depends on how long each purchase has been held and on the kind of
holding, so it is worked out lot by lot, from rules kept as configuration. Where the rule is unknown, assumed
without documents, or the figures needed are missing, the net is withheld with the reason: it is never guessed.
Stage 8 of the plan 2026-11-29-brazil-portfolio-plan, under the spec 2026-11-29-brazil-portfolio, on the core spec
2026-12-01-brazil-core and the valuation spec 2026-12-01-brazil-valuation. The rules are the ones the portfolio spec
recalls, and several are unverified.

## Concepts

**Tax rule.** What an instrument's tax category names. A rule is one of: `exempt` (no tax: the LCA, CRAs,
incentivized debentures and infrastructure funds), `bands` (a rate on the gain by days held), or `withheld` (no
rule is known: gross only). A `bands` rule has bands in ascending order of days, the last with no limit, each with a
rate in percent; it may charge the transaction tax (`iof`) and may credit the tax already withheld by the fund
through come-cotas (`credit`).

**Lot gain.** For a lot, the value it would fetch today, plus the value the fund withheld from it as come-cotas, less
what remains of the cost. A lot with a loss owes nothing and does not reduce another lot's tax.

**Days held.** Calendar days from the effective date of the purchase to the date of the valuation.

**Transaction tax (IOF).** A share of the gain in the first thirty days, 96% on the first day and falling to 0 on the
thirtieth, by a table of the days held, taken off the gain before the income tax is worked out. The income tax is the
band rate on what remains.

**Come-cotas.** A fund's advance withholding, which takes units from the lot, recorded as a QUOTA_CUT event. Each is
worth its units times the quota on its date, and that value counts as tax already paid: it is credited against the
income tax of the lot.

**Past come-cotas.** A come-cotas whose units the app no longer shows, or whose date is not known, is recorded as a TAX
entry on the lot, its amount the tax withheld. It takes no units and moves no cost: it only counts as tax already paid,
so the lot's credit matches the app's.

## Behavior

### Default rules

Held in `taxrules.yml` and replaceable with the file named by `TAX_RULES_FILE`. Keys are the tax categories of the
instruments, upper case. The defaults, from the portfolio spec:

| Category | Rule |
|---|---|
| EXEMPT | no tax |
| REGRESSIVE | 22.5% up to 180 days, 20% up to 360, 17.5% up to 720, 15% above; IOF. Bank fixed income, structured notes. |
| FUND_FIXED_LONG | the regressive bands; IOF; come-cotas credit |
| FUND_FIXED_SHORT | 22.5% up to 180 days, 20% above; IOF; come-cotas credit |
| FUND_EQUITY | 15% on the gain, at any time; no IOF |
| ETF_FIXED_INCOME | 15% on the gain, at any time (the manager's 15% to 25% bands follow the portfolio, not the holding period, and 15% is assumed) |
| PENSION_REGRESSIVE | 35% up to 2 years, 30% up to 4, 25% up to 6, 20% up to 8, 15% up to 10, 10% above |

A category with no rule is withheld.

### Net value

The estimated tax of a holding is the sum of its lots'. Its net is the gross less that. They are given beside the
gross with the lots' detail: days held, gain, IOF, income tax and credit. The market value is not taxed.

By method:

- **Marked.** Each lot with units left is worth its units times the latest price. The cost that remains is the cost of
  the purchase in proportion to the units not sold: the units held plus those taken by come-cotas, over the units
  bought. A lot with no units left owes nothing.
- **Accrual.** A lot's value is the lot's share of the accrual value. The gain is that value less the principal. A lot
  that has paid out any amortization, redemption, repayment or coupon is taxed on what it still holds: its cost is the
  principal in proportion to the value over the value the principal would have grown to with nothing paid out, so a
  partial redemption takes its share of cost with it. Its net is withheld only when that value or growth is not
  positive, or for a coupon placed on no lot.
- **Manual.** The reported value is split across the lots by their share of cost, and each lot is taxed on its part less
  its cost, as an accrual lot is. The net is withheld when the holding has no lots, a lot has paid out, or the total
  cost is not positive. An `exempt` category has a net without lots.
- A liability owes no tax.

The net is withheld, with the reason in `NetWithheld`, when the tax basis of the instrument is UNKNOWN, the category
has no rule or a `withheld` one, there is no price, a QUOTA_CUT has no quota on its date, or a lot's figures are
missing as above.

## Errors

- Invalid input, wrapping the reason, for a rules file (YAML) that does not parse, has an unknown kind, bands out of order, a
  last band with a limit or a rate outside 0 to 100.

## Non-goals

- Tax on coupons and other payments already made, and the tax return.
- Choosing between the progressive and regressive tables of the pension plan, which the plan contract decides.
- The exit fee and performance fee of a fund, and the weeks a redemption takes to convert.
- Working out come-cotas events: the operator records each as QUOTA_CUT.

## Open questions

- Whether the units in the app fall at each come-cotas, as the fund's rules say; to be checked after the next one.
- The listed ETF: the rule gives 15% on the gain and the app shows more, which stays unexplained.
- Every category but the regressive bank table is assumed from one document or one fund (see the portfolio spec);
  each instrument's tax basis records which rules are read and which assumed.
- Whether the pension plan's table is the regressive one: unverified against the plan.

## Refs

- spec: 2026-11-29-brazil-portfolio
- spec: 2026-12-01-brazil-core
- spec: 2026-12-01-brazil-valuation
- plan: 2026-11-29-brazil-portfolio-plan
