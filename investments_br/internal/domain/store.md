# Types

## LedgerStore

The persistence interface of the ledger, implemented by internal/storage/postgres. Each method is a self-contained unit of work.

### RecordTransaction(ctx, draft DraftTransaction) (RecordResult, error)

Normalize and validate draft, then in one transaction serialize with the other writers of its instrument, check it against the instrument and the lot, store it and the lot it opens, and check no lot goes negative. Return the stored entry.

#### Errors

- ErrInvalidInput, from validation, from a lot that does not exist, belongs to another instrument or was opened after the effective date, or from a database check.
- ErrInstrumentNotFound, for an unknown instrument.
- ErrNegativeBalance, for an event after which a lot holds fewer than zero units at some point of its history in ledger order.

### ListTransactions(ctx, filter TransactionFilter) ([]Transaction, error)

Return the entries matching filter, newest first in ledger order (effective date, execution time, id). An empty result is an empty list, not nil.

#### Errors

- ErrInvalidInput, for an invalid filter.

### ListLots(ctx, filter LotFilter) ([]Lot, error)

Return the lots matching filter, oldest first by opening date, then id, with the units each holds now.

## InstrumentStore

The persistence interface of the instrument registry, implemented by internal/storage/postgres. Each method is a self-contained unit of work in its own transaction.

### RegisterInstrument(ctx, draft Instrument) (Instrument, error)

Normalize and validate draft, then insert the instrument and its terms in one transaction, or neither. Return the stored instrument with its id.

#### Errors

- ErrInvalidInput, from validation, from an asset a debt is against that is unknown or is a liability, or from a database check.
- ErrInstrumentExists, when the ticker or the fund key is taken.

### GetInstrument(ctx, id int) (Instrument, error)

Return the instrument with its terms.

#### Errors

- ErrInstrumentNotFound, for an unknown id.

### ListInstruments(ctx) ([]Instrument, error)

Return every instrument with its terms, ordered by name, then id. An empty registry returns an empty list, not nil.
