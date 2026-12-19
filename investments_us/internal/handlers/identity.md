# Functions

## Handler.HandleRecordInstrumentIdentity(ctx Context, req CallToolRequest) (*CallToolResult, error)

Tool record_instrument_identity. Records a legal identity change of one instrument, through store.RecordInstrumentIdentity.

Description shown to the agent: Record a change of an instrument's legal identity, such as a merger into a successor fund under the same ticker or a rename: its name and security identifiers (CUSIP, ISIN, FIGI, SEDOL) from an effective date on. The instrument's quantities, cost, prices, snapshots and P&L are untouched and no ledger entry is created; its displayed name becomes the new name. The previous identity ends the day before. The first identity recorded for an instrument opens its history. Rejected when the date is not after the current identity's start, when the name and identifiers repeat the current identity, or when another instrument holds one of the identifiers in an overlapping period. It does not change the ticker or the exchange.

- symbol string, required
- exchange string, optional, needed only when the symbol is ambiguous
- name string, required, the legal name from the effective date on
- effective_date string, required, YYYY-MM-DD, the first day of the new identity
- identifiers array, optional, objects of type (CUSIP, ISIN, FIGI or SEDOL) and value
- note string, optional, up to 1000 characters

1. Read the parameters; a missing or malformed required one is a tool error naming it.
2. Parse identifiers; a value that is not an array of type and value objects is ErrInvalidInput.
3. Resolve the instrument by symbol and exchange.
4. Record the identity.
5. Return the recorded identity: name, identifiers, valid_from, valid_to null, note.

#### Errors

- **1.** return the failure result.
- **2.** return the failure result.
- **3.** an unknown or ambiguous symbol returns the failure result.
- **4.** return the failure result.

## Handler.HandleGetInstrumentIdentities(ctx Context, req CallToolRequest) (*CallToolResult, error)

Tool get_instrument_identities. Returns the symbol, exchange and the instrument's identities oldest first; valid_to is null for the current one. The only way to read the history: list_instruments carries the current identifiers only.

Description shown to the agent: Read the identity history of one instrument, oldest first: each legal name and its security identifiers with the first day and last day it applied; the last day is null for the current identity. list_instruments shows only the current identifiers.

- symbol string, required
- exchange string, optional

An instrument with no recorded identity returns an empty list.

## Handler.HandleFindInstrumentByIdentifier(ctx Context, req CallToolRequest) (*CallToolResult, error)

Tool find_instrument_by_identifier. Resolves a security identifier to the instrument that held it on a date, through store.FindInstrumentByIdentifier. The result has an instrument field, null when none held it.

Description shown to the agent: Find the instrument that held a security identifier on a date, for matching a broker statement row to an instrument. Returns the instrument, or null when none held it on that date.

- type string, required, one of CUSIP, ISIN, FIGI, SEDOL
- value string, required
- date string, required, YYYY-MM-DD

An unknown type is ErrInvalidInput from the store.

## parseIdentifiers(req CallToolRequest) ([]domain.Identifier, error)

Nil when the parameter is absent or null. Otherwise round-trips the value through JSON into type and value pairs, so any other shape is ErrInvalidInput. Types and values are normalized later, by the store.
