# Vars

## ErrInvalidInput = "invalid input"

The same error as apperr.ErrInvalidInput in pkg/apperr, shared with the other servers: wrapped with the specific reason for any validation failure, so callers match with errors.Is and show the detail.

## ErrInstrumentNotFound = "instrument not found"

## ErrInstrumentExists = "instrument already registered"

Returned when the symbol and exchange pair already exists.

## ErrSymbolNotFound = "symbol not found"

Returned by a PriceProvider that does not cover a symbol.

## ErrRateLimited = "provider rate limited"

Returned by a PriceProvider that throttles a request. Callers stop and retry later.

## ErrNegativeBalance = "transaction would make ownership negative"

Matched through NegativeBalanceError.

## ErrSnapshotIncomplete = "snapshot incomplete"

Matched through IncompleteSnapshotError. Some active instrument has no price dated on the snapshot date. Logged where it arises, in the store and the job.

## ErrSnapshotExists = "snapshot already exists"

Returned when snapshot rows exist for a date that is not marked completed. The price refresh job never overwrites them; a rebuild replaces them. Logged at error level where it arises.

## ErrEventNotFound, ErrEventNotRemovable

The errors of pkg/outbox, shared.

## ErrEventNotFound = "event not found"

## ErrEventNotRemovable = "event is not given up or expired"

Returned when removing an event that is pending, backing off or fully handled. Only an event that was given up on or has expired can be removed.

# Types

## NegativeBalanceError

1. InstrumentID int
2. OnDate Date, the effective date of the first ledger entry at which ownership goes negative
3. Quantity Decimal, the running quantity at that entry

Is(ErrNegativeBalance) is true.
