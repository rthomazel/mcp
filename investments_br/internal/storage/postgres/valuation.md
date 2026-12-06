# Types

## held

1. id int
2. class string
3. method string
4. taxCategory string
5. taxBasis string
6. first Time, the first date a lot of the holding opened

A holding to value.

# Functions

## Store.GetValuations(ctx, date Date, filter ValuationFilter) ([]Valuation, error)

1. Reject a zero date.
2. List the holdings with a lot opened on or before the date, ordered by name then id, optionally only the one named. Return an empty list when there are none.
3. Ensure the business calendar from the earliest opening to the date.
4. Read, on the date: for the marked holdings the units and the latest price on or before it; for every holding the latest report on or before it; for the accrual holdings the value by lot; for every holding what the ledger says of each lot, as tax.md describes.
5. For each holding value it by its method, below, then work out its net with applyTax (tax.md), and return the valuations.

The marked value is the units times the price, in the database. With no units the value is 0 and the value date is the date, and no price is needed. Otherwise: no price is incomplete "no price on or before the date" with no value; the value date is the price's date; the value is carried forward when the price is older than the date or the stored row says the quota was repeated; a price older than StalePriceDays is incomplete "the price is N days old".

The manual value is the latest report: none is incomplete "no reported value on or before the date"; the value date is its date, carried forward when older than the date; older than StaleReportDays is incomplete "the reported value is N days old". The market value is the report's.

The accrual value is worked out in Go (accrual.go) over the lots of the holding opened by the date, read in one query, with the flows out of them in another and, per holding, its business days and index figures covering its lots:

1. The principal of a lot is the absolute cash of its opening event; its start is that event's effective date; its end is the date, or the due date of the terms when earlier.
2. Its growth is Curve.Growth over the terms' index and percent, with the lot's yield at purchase in place of the spread when it has one, from the start to the end.
3. Every AMORTIZATION, REDEMPTION, REPAYMENT or COUPON of the holding on or before the date that names the lot, by the absolute cash, grown from its own date to the end, is taken off. A coupon naming no lot counts for the lot when the holding had only one lot on the coupon's date, and counts as unplaced otherwise.
4. The value of the lot is the principal grown less those, negated for a liability; the holding's is their sum. The principal grown with nothing taken out is kept as well, as the lot's untouched value, and whether the lot paid anything out, for the tax (tax.md).
5. The value date is the last business day before the end that has a rate, for CDI and SELIC, or the last business day for the other indexes, or the start when there is none.
6. The missing rates are the sum of the gaps of the growth of each lot itself, not of its flows, less the days not yet published (domain accrual.md): incomplete "N rates are missing". The curve takes the limit from StaleRateDays. Unplaced coupons are incomplete "N coupons name no lot and the holding has several".

A holding with no terms row has no accrual value: incomplete "no contract terms to accrue from". For an accrual holding with a report, the market value is the report's, and the accrual value is taken again on the report's date, giving the curve check beside the reported figure.

#### Errors

- **1.** ErrInvalidInput.
- wrap any database error naming the step.

## Store.RecordReportedValue(ctx, report ReportedValue) error

1. Normalize and validate report.
2. Read the instrument, then validate the report against it.
3. Insert the report, writing an empty market value and notes as NULL; for a holding and date already reported, replace the amounts and notes and set the entry time to now.

#### Errors

- **1, 2.** return the validation error; ErrInstrumentNotFound for an unknown holding.
- wrap any database error.
