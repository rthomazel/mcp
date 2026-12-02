# Functions

## Handler.HandleGetPrices(ctx Context, req CallToolRequest) (\*CallToolResult, error)

List the prices of the required instrument_id, in the optional from and to and limit, with ListPrices and return the views, newest first.

#### Errors

- Return the failure, for a missing instrument, a malformed date or a filter the store refuses.

## Handler.HandleRecordPrice(ctx Context, req CallToolRequest) (\*CallToolResult, error)

1. Read instrument_id, date and price, required, and high, low and volume, optional; volume is absent or a count, zero included.
2. Store the price with UpsertPrices, which refuses an instrument that is not marked and a price the domain rejects.
3. Return recorded, and rebuild_from with a note when the snapshots already cover the date.

#### Errors

- **1, 2.** return the failure.

## Handler.HandleGetRates(ctx Context, req CallToolRequest) (\*CallToolResult, error)

1. List the rates by the optional index_name, from, to and limit with ListRates.
2. If the index and both ends of the range are given, read the gaps of the range with RateGaps.
3. Return the rates, newest first, and the missing and unexpected dates when step 2 ran.

#### Errors

- Return the failure, for an unknown index, a malformed date or a filter the store refuses.

## Handler.HandleRecordRate(ctx Context, req CallToolRequest) (\*CallToolResult, error)

Read index_name, date and value, required, store the rate with UpsertRates and return recorded, with rebuild_from and a note when the snapshots already cover the date.

#### Errors

- Return the failure, for a missing parameter or a rate the domain rejects.

## Handler.HandleRefreshRates(ctx Context, req CallToolRequest) (\*CallToolResult, error)

Run the rates job through refresh, with data type rates.

## Handler.HandleRefreshPrices(ctx Context, req CallToolRequest) (\*CallToolResult, error)

Run the price job through refresh, with data type prices.

## Handler.refresh(ctx Context, tool string, job Runner, dataType string) (\*CallToolResult, error)

1. Run the job, under the long timeout.
2. Return the newest row of the updates log of the data type, which is the run.

#### Errors

- **1.** return the failure; the job has logged its own failed update, which list_updates shows.
