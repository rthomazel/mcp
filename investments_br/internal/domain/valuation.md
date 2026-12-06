# Types

## ValuationSettings

1. StalePriceDays int, the age in days of a price or quota past which a value is flagged
2. StaleReportDays int, the age in days of a reported value past which a value is flagged
3. StaleRateDays int, how many days old the latest rate of a daily index may be before the business days after it count as missing rates
3. TaxRules TaxRules, the tax rules by category the net values are worked out from

The valuation's tunables, taken from the server configuration; the packages hold no defaults.

## Valuation

1. InstrumentID int
2. Class string
3. Method string
4. Date Date
5. Units Decimal, for a marked holding, empty for the others
6. GrossValue Decimal, empty when there is no source value at all, negative for a liability
7. ValueDate Date, the date of the price, quota, rate or report the value rests on
8. CarriedForward bool, no new source value arrived that day and the last is kept
9. MarketValue Decimal, what a sale would fetch, from the latest report, empty for none
10. EstimatedTax Decimal, the tax a redemption of every lot on the date would cost, empty when the net is withheld
11. NetValue Decimal, the gross less the tax, empty when withheld
12. NetWithheld string, why the net is withheld, empty when it was worked out
13. Lots []LotTax, the tax of each lot, for a net worked out lot by lot
14. CurveCheck \*CurveCheck, nil when there is no report to compare with
15. Incomplete []string, the reasons the value cannot be trusted as it stands, empty when it can

The value of one holding on a date.

## CurveCheck

1. Date Date, the date of the report
2. Computed Decimal, the value from the contract terms on that date
3. Reported Decimal, the curve figure the operator reported

## ValuationFilter

1. InstrumentID \*int

## ReportedValue

1. InstrumentID int
2. Date Date
3. GrossValue Decimal, the curve value of a credit security or the reported value of a manual holding; a debt is entered positive
4. MarketValue Decimal, for credit securities, empty for none
5. EnteredAt Time
6. Notes string

## ValuationStore

The persistence interface of the valuation, implemented by internal/storage/postgres: GetValuations(ctx, date, filter) ([]Valuation, error) and RecordReportedValue(ctx, report) error; their behavior is in the storage model.

# Functions

## ReportedValue.Normalize() ReportedValue

Trim the amounts and the notes.

## ReportedValue.Validate() error

1. if the instrument id is not positive, or the date is zero, return ErrInvalidInput.
2. if the gross value is empty, not a decimal number, or not over zero, return ErrInvalidInput.
3. if the market value is set and is not a decimal number over zero, return ErrInvalidInput.
4. if the notes are over maxNotesLength characters, return ErrInvalidInput.
5. Return nil.

## ReportedValue.ValidateFor(instrument Instrument) error

1. if the instrument is marked, return ErrInvalidInput: it takes its value from prices.
2. if a market value is set and the class is not CREDIT_SECURITY, return ErrInvalidInput.
3. Return nil.
