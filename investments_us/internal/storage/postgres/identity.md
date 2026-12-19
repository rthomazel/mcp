# Constants

lockIdentitiesSQL = take the transaction-scoped advisory lock named instrument_identities.
currentIdentitySQL = select the instrument's open identity (valid_to null): id, name, valid_from.
closeIdentitySQL = set valid_to to the given date minus one day.
identifierHolderSQL = select the symbol and exchange of another instrument holding an identifier type and value in an identity open on or after a date, at most one row.
insertIdentitySQL = insert an instrument_identities row, empty note stored as null, returning its id.
findByIdentifierSQL = select the instrument whose identity held the identifier on a date: valid_from on or before, valid_to null or on or after.

# Functions

## Store.RecordInstrumentIdentity(ctx Context, draft domain.DraftIdentity) (domain.Identity, error)

1. Normalize and validate draft.
2. Run inside withTx:
   1. Lock the instrument row with lockInstrumentSQL.
   2. Take the identities advisory lock.
   3. Call closeCurrentIdentity.
   4. Call checkIdentifiersFree.
   5. Call insertIdentity.
3. Return the recorded identity with ValidTo nil.

#### Errors

- **1.** if validation fails, return the domain.ErrInvalidInput error.

---

- **2.1.** if the instrument does not exist, return domain.ErrInstrumentNotFound.

---

- **2.3.** see closeCurrentIdentity.
- **2.4.** see checkIdentifiersFree.

The instrument lock serializes writers of one instrument, and the advisory lock serializes all identity writers, because the identifier check spans instruments and an exclusion constraint would need btree_gist. A failure anywhere rolls back the whole change, including the closing of the previous identity.

## closeCurrentIdentity(ctx Context, tx *Tx, draft domain.DraftIdentity) error

1. Read the instrument's open identity; if there is none, return nil: this is the first identity.
2. if the draft's date is not after its valid_from, return domain.ErrInvalidInput.
3. Read its identifiers; if the draft has the same name and identifier set, return domain.ErrInvalidInput.
4. Close it with the draft's date, so it ends the day before.

Identities only ever append, so a date at or before the open identity's start cannot be inserted between existing ones.

## checkIdentifiersFree(ctx Context, tx *Tx, draft domain.DraftIdentity) error

For each draft identifier, ask identifierHolderSQL for another instrument holding it from the draft's date onward; the first holder found yields domain.ErrInvalidInput naming the identifier and the holder.

The draft is open-ended, so any other identity that is still open, or that ends on or after the draft's date, overlaps it.

## insertIdentity(ctx Context, tx *Tx, draft domain.DraftIdentity) error

1. Insert the identity row.
2. Insert one identifier row per draft identifier.
3. Set the instrument's name to the draft's name.

## Store.FindInstrumentByIdentifier(ctx Context, identifier domain.Identifier, date domain.Date) (*domain.Instrument, error)

Normalize and validate the identifier, then select via findByIdentifierSQL. Return nil, not an error, when no row matches.

At most one row can match because identifiers never overlap across instruments; an instrument without identities is never found.

## Store.currentIdentifiers(ctx Context) (map[int][]domain.Identifier, error)

The identifiers of every instrument's open identity, by instrument id, ordered by type. ListInstruments attaches them to its rows; it runs as a second query, not in one transaction with the instrument rows.
