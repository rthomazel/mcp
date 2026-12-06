# Types

## Totals

1. GrossValue Decimal, empty when a holding has no gross value
2. EstimatedTax Decimal, empty when a holding's net is withheld
3. NetValue Decimal, empty when a holding's net is withheld
4. AssetsGross Decimal, the assets: every holding with a gross value of zero or more, a holding with a market value at that market value; empty when a holding has no gross value
5. Liabilities Decimal, the holdings with a negative gross value added up, negative; empty when a holding has no gross value
6. NetWorth Decimal, the assets and the liabilities together; empty when a holding has no gross value
7. Holdings int, how many holdings were added up
8. Unvalued int, holdings with no gross value
9. NetWithheld int, holdings whose net is withheld
10. Incomplete int, holdings with reasons their value cannot be trusted

The sums of a set of holdings. A sum is only given when every holding has the figure, so a total is never partial; the counts say which were left out. A liability adds its negative value to the gross value, and to the liabilities beside it. GrossValue stays every holding at its own value; AssetsGross is the figure a broker app shows as its total, the credit securities at market.

# Functions

## SumValuations(valuations []Valuation) (Totals, error)

Add up the gross value, estimated tax and net value of the valuations with Amount, and count the holdings left out. Split the gross values into assets, at the market value when the holding has one, and liabilities with addSide, and give the net worth when every holding has a gross value.

#### Errors

- ErrInvalidInput, for an amount that is not a number.

## SumSnapshots(snapshots []Snapshot) (Totals, error)

The same over snapshots, which are meant to be those of one business day.

#### Errors

- ErrInvalidInput, for an amount that is not a number.
