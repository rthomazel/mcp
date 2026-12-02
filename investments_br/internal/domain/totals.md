# Types

## Totals

1. GrossValue Decimal, empty when a holding has no gross value
2. EstimatedTax Decimal, empty when a holding's net is withheld
3. NetValue Decimal, empty when a holding's net is withheld
4. Holdings int, how many holdings were added up
5. Unvalued int, holdings with no gross value
6. NetWithheld int, holdings whose net is withheld
7. Incomplete int, holdings with reasons their value cannot be trusted

The sums of a set of holdings. A sum is only given when every holding has the figure, so a total is never partial; the counts say which were left out. A liability adds its negative value.

# Functions

## SumValuations(valuations []Valuation) (Totals, error)

Add up the gross value, estimated tax and net value of the valuations with Amount, and count the holdings left out.

#### Errors

- ErrInvalidInput, for an amount that is not a number.

## SumSnapshots(snapshots []Snapshot) (Totals, error)

The same over snapshots, which are meant to be those of one business day.

#### Errors

- ErrInvalidInput, for an amount that is not a number.
