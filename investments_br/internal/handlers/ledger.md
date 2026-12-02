# Functions

## Handler.HandleAddTransaction(ctx Context, req CallToolRequest) (\*CallToolResult, error)

1. Read instrument_id, event_type, effective_date and executed_at (RFC 3339), required, and lot_id, quantity_change, cash_amount, fee, yield_at_purchase and notes, optional, with parseDraft.
2. Record the transaction with RecordTransaction, under the query timeout.
3. Read the latest snapshot date.
4. If the effective date is not after it, set rebuild_from to the effective date and add a note.
5. Return the stored transaction, rebuild_from and the note.

#### Errors

- **1.** return the failure, for a missing or malformed parameter or a negative lot id.
- **2.** return the failure, for ErrInvalidInput, ErrInstrumentNotFound, ErrNegativeBalance or anything else.
- **3.** return the failure saying the entry is recorded and reading the snapshot failed.

Recording never rebuilds on its own.

## Handler.HandleListTransactions(ctx Context, req CallToolRequest) (\*CallToolResult, error)

Read the optional instrument_id, lot_id, event_type, from, to and limit into a TransactionFilter, list with ListTransactions and return the views, newest first. A lot id of zero or absent is no filter.

#### Errors

- Return the failure, for a malformed date or a filter the store refuses.

## Handler.HandleListLots(ctx Context, req CallToolRequest) (\*CallToolResult, error)

List the lots, optionally of one instrument, with ListLots and return the views, oldest first.
