# Types

## lotRow

1. id int64
2. openedOn Time, the effective date of the purchase
3. cost Decimal, the cash that opened the lot, positive
4. opened Decimal, the units bought
5. units Decimal, the units held on the date
6. sold Decimal, the units taken by SALE and REDEMPTION events
7. cutValue Decimal, the value come-cotas took: the units of each QUOTA_CUT times the latest quota on or before its day
8. cutUnpriced bool, a QUOTA_CUT had no quota on or before its day

What the ledger says of a lot on a date.

# Functions

## Store.lotsOn(ctx, date, instrumentID \*int) (map[int][]lotRow, error)

Read every lot opened on or before the date, optionally of one holding, by instrument, ordered by lot id, from the opening event and the events that name the lot on or before the date.

## Store.applyTax(valuation \*Valuation, holding, books) error

Work out the estimated tax and the net value of the valuation. When tax gives a reason the tax, the net and the lots are cleared and the reason is the valuation's NetWithheld.

## Store.tax(valuation \*Valuation, holding, books) (string, error)

Return why the net is withheld, empty when it was worked out; the tax, net and lots are set on the valuation.

1. With no gross value: "there is no gross value".
2. A liability owes no tax: the tax is 0 and the net is the gross.
3. An instrument whose tax basis is UNKNOWN: "the tax basis of the instrument is unknown".
4. Find the rule of the tax category: none is "there is no tax rule for the category X"; a withheld rule is "the tax rule of the category X is withheld"; an exempt rule sets the tax to 0 and the net to the gross, for any method.
5. Take the facts of each lot by method: marked from markedFacts, accrual from accrualFacts; a manual holding from manualFacts with the reported value.
6. Work out each lot's tax with the rule, set the tax to their sum and the net to the gross less it, and keep the lots' detail.

#### Errors

- **5, 6.** wrap an error of a figure that is not a number, naming the lot.

## settle(valuation, tax) error

Set the estimated tax and the net, the gross less the tax.

## markedFacts(rule, lots, row) ([]LotFacts, string)

For each lot with units left: no price is "there is no price" and a QUOTA_CUT without a quota is "a come-cotas has no quota on its date", both withholding the net. A lot with no units left is skipped.

## lotFacts(rule, lot, units, price) (LotFacts, error)

1. The value is the units times the price.
2. With a rule that credits come-cotas, the units it took count as part of the holding: the value adds what they were worth, which is also the tax paid; the cost that remains is the cost in proportion to the units bought less those sold.
3. Without one, the value is the units' and the cost that remains is the cost in proportion to the units held, so the units taken are written off with their cost.

## accrualFacts(row accrualRow) ([]LotFacts, string)

1. A coupon placed on no lot withholds the net: "a coupon is placed on no lot, so the tax of what was paid is not modelled".
2. A lot that has paid out amortization, redemption, repayment or a coupon is taxed on what it still holds: its value against remainingCost instead of its principal.
3. Otherwise each lot's value is against its principal, with nothing paid.

## remainingCost(lot lotValue) (Decimal, error)

The cost of a lot that paid out: its principal times the value left over the value it would have with nothing paid out, so a partial redemption takes its share of the cost with it. A lot whose value or untouched value is not above zero has no cost.

## manualFacts(lots []lotRow, reported Decimal) ([]LotFacts, string)

The facts of a manual holding, whose value is the latest report. The reported value is split over the lots in proportion to their cost, and each lot is taxed on its part against its own cost, as an accrual lot is.

1. No lots withholds the net: "a reported value has no lots to tax".
2. A lot that paid out withholds it: "a lot has paid out, and the tax of that is not modelled".
3. Lots with no cost between them withhold it: "the lots of a reported value have no cost".

#### Errors

- the reason is the text of a figure that is not a number.
