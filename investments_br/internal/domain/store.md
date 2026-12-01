# Types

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
