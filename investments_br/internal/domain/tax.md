# Constants

TaxKindExempt = "exempt", TaxKindBands = "bands", TaxKindWithheld = "withheld", the kinds of tax rule.

iofPercent, the transaction tax (IOF) percent by days held, 1 to 29: 96, 93, 90, 86, 83, 80, 76, 73, 70, 66, 63, 60, 56, 53, 50, 46, 43, 40, 36, 33, 30, 26, 23, 20, 16, 13, 10, 6, 3. From the thirtieth day it is zero.

The default rules are the YAML file taxrules.yml, embedded in the binary.

# Types

## TaxBand

1. MaxDays \*int, the last day held the band applies to, nil for the last band
2. Rate Decimal, the percent on the gain

## TaxRule

1. Kind string
2. IOF bool, the transaction tax is charged on the gain of the first thirty days
3. Credit bool, the value come-cotas withheld counts as income tax already paid
4. Bands []TaxBand, ascending in days, only the last unlimited, for a bands rule
5. Note string, where the rule comes from

What a tax category names.

## TaxRules

The rules by tax category, upper case.

## LotFacts

1. LotID int64
2. OpenedOn Date, the effective date of the purchase
3. Cost Decimal, the cost that remains of the lot
4. Value Decimal, what the lot would fetch today, plus the value come-cotas withheld from it
5. Paid Decimal, the value come-cotas withheld, counted as income tax paid

The figures a lot's tax is worked out from.

## LotTax

1. LotID int64
2. OpenedOn Date
3. DaysHeld int, calendar days from the purchase to the date
4. Gain Decimal, negative for a loss
5. IOF Decimal, the transaction tax
6. IncomeTax Decimal, after the credit
7. Credit Decimal, the income tax already paid that was set against it
8. EstimatedTax Decimal, the transaction tax plus the income tax

The estimated tax of one lot on a date.

# Functions

## DefaultTaxRules() TaxRules

Parse the embedded rules. Panics if they do not parse, which a test prevents.

## ParseTaxRules(reader) (TaxRules, error)

1. Decode the YAML mapping of categories, refusing unknown fields; an empty file is an error.
2. Upper-case each category.
3. Check each rule: the kind is exempt, bands or withheld; a bands rule has bands, only the last of which has no day limit, the limits strictly ascending and every rate a number from 0 to 100.

#### Errors

- ErrInvalidInput, wrapping the reason and naming the category.

## TaxRules.Rule(category string) (TaxRule, bool)

Find the rule of a category, ignoring case and surrounding spaces.

## TaxRule.NextStep(daysHeld int) (int, bool)

For a bands rule, the days held at which a lot held daysHeld days next pays less: the thirtieth day while the transaction tax still applies, or the first day after the limit of the current band, whichever is sooner. False for another kind of rule, and for a lot in the last band with no transaction tax left.

## TaxRule.Rates(days int) (income, iof Decimal)

The band rate and the transaction tax percent a lot held days pays, each "0" when none applies, as the monitors name them.

## TaxRule.rate(days int) Decimal

The rate of the first band whose limit is not under the days held, the last band when none.

## TaxRule.Tax(facts LotFacts, date Date) (LotTax, error)

1. Days held are the calendar days from the purchase to the date; the gain is the value less the cost.
2. A gain of zero or less owes nothing.
3. With IOF, the transaction tax is the gain times the percent of the day held, the day of the purchase counting as the first, none from the thirtieth.
4. The income tax is the band rate on the gain less the transaction tax.
5. With a credit, the income tax is reduced by what was paid, but not below zero.
6. The estimated tax is the transaction tax plus the income tax.

#### Errors

- ErrInvalidInput, for a figure that is not a number.

## iofRate(days int) Decimal

The transaction tax percent for the days held, empty from the thirtieth day.
