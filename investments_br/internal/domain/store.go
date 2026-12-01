package domain

import "context"

// LedgerStore is the persistence interface of the ledger, implemented by internal/storage/postgres.
type LedgerStore interface {
	// RecordTransaction normalizes and validates draft, serializes with the other writers of the
	// instrument and stores it, with the lot it opens. Returns ErrInvalidInput, ErrInstrumentNotFound
	// or ErrNegativeBalance.
	RecordTransaction(ctx context.Context, draft DraftTransaction) (RecordResult, error)
	// ListTransactions returns the entries matching filter, newest first in ledger order.
	ListTransactions(ctx context.Context, filter TransactionFilter) ([]Transaction, error)
	// ListLots returns the lots matching filter, oldest first.
	ListLots(ctx context.Context, filter LotFilter) ([]Lot, error)
}

// InstrumentStore is the persistence interface of the instrument registry. Each method is
// a self-contained unit of work, implemented by internal/storage/postgres.
type InstrumentStore interface {
	// RegisterInstrument normalizes, validates and inserts draft with its terms, or none of
	// them. Returns ErrInvalidInput, or ErrInstrumentExists for a taken ticker or fund key.
	RegisterInstrument(ctx context.Context, draft Instrument) (Instrument, error)
	// GetInstrument returns the instrument with its terms, or ErrInstrumentNotFound.
	GetInstrument(ctx context.Context, id int) (Instrument, error)
	// ListInstruments returns every instrument with its terms, ordered by name, then id.
	ListInstruments(ctx context.Context) ([]Instrument, error)
}
