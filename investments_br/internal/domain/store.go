package domain

import "context"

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
