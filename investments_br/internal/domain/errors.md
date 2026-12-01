# Vars

## ErrInvalidInput = "invalid input"

The same error as apperr.ErrInvalidInput in pkg/apperr, shared with the other servers: wrapped with the specific reason for any validation failure, so callers match with errors.Is and show the detail.

## ErrInstrumentNotFound = "instrument not found"

Returned for an unknown instrument id.

## ErrInstrumentExists = "instrument already registered"

Returned when the ticker, or the CNPJ and subclass of a fund, is already registered.

## ErrNegativeBalance = "transaction would make a lot negative"

Returned, wrapped with the lot and its units, for an event that would leave a lot with fewer than zero units at some point of its history in ledger order.
