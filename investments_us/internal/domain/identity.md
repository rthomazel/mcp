# Constants

IdentifierCUSIP = "CUSIP", IdentifierISIN = "ISIN", IdentifierFIGI = "FIGI", IdentifierSEDOL = "SEDOL", the accepted identifier types.
maxIdentityNote = 1000

# Types

## Identity

One dated legal identity of an instrument. ValidFrom is its first day; ValidTo is its inclusive last day and is nil while the identity is current. Identities of one instrument form a chain with no gaps: each ends the day before the next begins.

## DraftIdentity

A requested change, effective from EffectiveDate and open-ended. Applying it closes the instrument's current identity the day before.

# Functions

## DraftIdentity.Validate() error

1. if the name is empty, the effective date is zero, or the note is longer than maxIdentityNote, return ErrInvalidInput.
2. Validate each identifier; return its error.
3. if an identifier type appears twice, return ErrInvalidInput.
4. Return nil.

Call Normalize first; Validate does not normalize.

## Identifier.Validate() error

1. if the type is not one of the Identifier constants, return ErrInvalidInput.
2. if the value is empty or has anything but letters and digits, return ErrInvalidInput.
3. if the type is CUSIP, the value must be 9 characters; for ISIN, 12; other types have no length rule.
4. Return nil.

Format only: check digits are not verified.

## DraftIdentity.SameAs(name string, identifiers []Identifier) bool

True when the draft has the same name and the same set of identifiers, in any order. Used to reject a change that repeats the current identity.
