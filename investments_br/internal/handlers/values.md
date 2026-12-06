# Functions

## Handler.HandleGetPortfolio(ctx Context, req CallToolRequest) (\*CallToolResult, error)

1. Read the optional date; today in the market timezone when absent.
2. Read the names of the instruments.
3. Value every holding with GetValuations.
4. Read the rate of the foreign currency on the date, when it is on.
5. Add up the valuations with SumValuations, and again per class, classes in alphabetical order.
6. Return the date, the rate (fx), the totals, the totals of each class and each holding, in the order of the valuations, in BRL to cents and in the foreign currency when there is a rate.

#### Errors

- **1.** return the failure, for a date that is not YYYY-MM-DD.
- **2, 3, 5.** return the failure. A rate that cannot be had is not a failure: the answer is in BRL alone.

## Handler.names(ctx Context) (map[int]string, error)

Map the instrument ids to their names.

## toPortfolioView(day Date, valuations []Valuation, names map[int]string, c converter) (portfolioView, error)

Build the view of steps 5 and 6 above, at the one rate of c.

## Handler.HandleRecordValue(ctx Context, req CallToolRequest) (\*CallToolResult, error)

1. Read instrument_id, date and gross_value, required, and market_value and notes, optional.
2. Store the report with RecordReportedValue.
3. Return recorded, and rebuild_from with a note when the snapshots already cover the date.

#### Errors

- **1.** return the failure.
- **2.** return the failure, for ErrInvalidInput, ErrInstrumentNotFound or anything else.

## Handler.rebuildNote(ctx Context, date Date) recordedView

Return recorded, and rebuild_from and a note when the latest snapshot date is not before date. A failure to read the snapshot date leaves the note out, since the record is made.

## Handler.HandleGetSnapshots(ctx Context, req CallToolRequest) (\*CallToolResult, error)

List the snapshots with ListSnapshots by the optional instrument_id, from, to and limit, read the rates of the foreign currency for all the days at once, and return them grouped by business day, newest first, with each day's totals from SumSnapshots and its own rate.

#### Errors

- Return the failure, for a malformed date or a filter the store refuses.

## snapshotDates(rows []Snapshot) []Date

The distinct business days of the rows, in their order.

## toSnapshotDays(rows []Snapshot, rates map[Date]\*FXRate) ([]snapshotDayView, error)

Group the rows, which come newest first, into one view per business day, each with its totals and, when the day has a rate, its fx and the figures in the foreign currency. No rows give an empty list.

## Handler.HandleRebuildSnapshots(ctx Context, req CallToolRequest) (\*CallToolResult, error)

1. Read from and to, required.
2. Rebuild the range with the snapshot job, under the long timeout.
3. Return the newest row of the updates log of the snapshots data type, which is the run.

#### Errors

- **1.** return the failure.
- **2.** return the failure, for ErrInvalidInput when the range has no business day or is reversed, or anything else.
