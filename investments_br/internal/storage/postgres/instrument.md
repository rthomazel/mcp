# Functions

## Store.RegisterInstrument(ctx, draft Instrument) (Instrument, error)

1. Normalize and validate draft.
2. In one transaction, when the draft is a liability against an instrument, look the class of that instrument up.
3. Insert the instrument, writing an empty text, a zero against id as NULL.
4. When the draft has terms, insert them with the new instrument id, writing a zero maturity date and an empty face value as NULL and a zero coupon day as NULL.
5. Return the stored instrument as GetInstrument reads it.

#### Errors

- **1.** return the validation error.
- **2.** if the asset is not registered, or is a liability, return ErrInvalidInput naming it.
- **3, 4.** if the database reports a unique violation, return ErrInstrumentExists naming the instrument; for a check violation return ErrInvalidInput with the database error; any other error is wrapped.

## Store.GetInstrument(ctx, id int) (Instrument, error)

Read the instrument, writing NULL texts as empty and a NULL against id as 0. Read its terms when it has a row of them, giving a NULL maturity date as the zero date, a NULL face value as empty and a NULL coupon day as 0; no row leaves Terms nil.

#### Errors

- if there is no instrument, return ErrInstrumentNotFound naming the id.

## Store.ListInstruments(ctx) ([]Instrument, error)

Read every instrument ordered by name, then id, and the terms of every instrument that has them, and join them by instrument id. Return an empty list when there are none.
