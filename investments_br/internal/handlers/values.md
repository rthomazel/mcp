# Functions

## Handler.HandleGetPortfolio(ctx Context, req CallToolRequest) (\*CallToolResult, error)

1. Read the optional date; today in the market timezone when absent.
2. Read the names of the instruments.
3. Value every holding with GetValuations.
4. Add up the valuations with SumValuations, and again per class, classes in alphabetical order.
5. Return the date, the totals, the totals of each class and each holding, in the order of the valuations.

#### Errors

- **1.** return the failure, for a date that is not YYYY-MM-DD.
- **2, 3, 4.** return the failure.

## Handler.names(ctx Context) (map[int]string, error)

Map the instrument ids to their names.

## toPortfolioView(day Date, valuations []Valuation, names map[int]string) (portfolioView, error)

Build the view of steps 4 and 5 above.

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

List the snapshots with ListSnapshots by the optional instrument_id, from, to and limit, and return them grouped by business day, newest first, with each day's totals from SumSnapshots.

#### Errors

- Return the failure, for a malformed date or a filter the store refuses.

## toSnapshotDays(rows []Snapshot) ([]snapshotDayView, error)

Group the rows, which come newest first, into one view per business day, each with its totals. No rows give an empty list.

## Handler.HandleRebuildSnapshots(ctx Context, req CallToolRequest) (\*CallToolResult, error)

1. Read from and to, required.
2. Rebuild the range with the snapshot job, under the long timeout.
3. Return the newest row of the updates log of the snapshots data type, which is the run.

#### Errors

- **1.** return the failure.
- **2.** return the failure, for ErrInvalidInput when the range has no business day or is reversed, or anything else.
