# Functions

## Store.RecordTransaction(ctx, draft DraftTransaction) (RecordResult, error)

1. Normalize and validate draft.
2. In one transaction, lock the instrument row, which serializes the writers of that instrument.
3. Read the instrument with its terms and validate the draft against it.
4. When the draft names a lot, check the lot exists, belongs to the instrument and was opened on or before the effective date.
5. Insert the transaction, writing an empty notes and a zero lot id as NULL.
6. When the event opens a lot, insert the lot naming the new transaction as its opening, with the yield at purchase or NULL.
7. For the lot the event opened or acts on, take the running sum of its units over the history in ledger order, the opening event included, and check its lowest value is not negative.
8. Commit and return the entry as ListTransactions reads it, with the id of the lot it opened or acts on.

#### Errors

- **1, 3.** return the validation error.
- **2.** if there is no such instrument, return ErrInstrumentNotFound naming the id.
- **4.** return ErrInvalidInput naming the lot and the reason.
- **7.** return ErrNegativeBalance naming the lot and its lowest units.
- a database check violation is ErrInvalidInput with the database error; any other error is wrapped.

## Store.ListTransactions(ctx, filter TransactionFilter) ([]Transaction, error)

Normalize the filter, then read the entries matching the instrument, the lot (events acting on it and the one that opened it), the type and the effective date range, ordered by effective date, execution time and id descending, up to the limit. The lot of an opening event is the lot it opened.

## Store.ListLots(ctx, filter LotFilter) ([]Lot, error)

Read each lot with the effective date and the absolute cash amount of its opening event, its yield at purchase (empty for NULL) and the units of the opening event plus those of every later event, ordered by opening date, then id.
