# Functions

## daysBetween(from Date, to Date) int

The whole days from one date to a later one, negative when it is earlier.

## selectionOr(params Params) (IDSelection, error)

Read the optional instruments setting; the held instruments when it is absent.

## holds(valuation Valuation) (bool, error)

Whether the valuation is of a holding that is held: a gross value of at least 0.10 BRL (`minHeldValue`, under it is dust such as a cent left on a redeemed investment) and not a liability.

## selected(selection IDSelection, id int) bool

Whether the instrument is in the selection.

## termsByID(ctx Context, instruments InstrumentStore) (map[int]Instrument, error)

List the instruments by id.
