# Constants

Event types: EventPurchase = "PURCHASE", EventSale = "SALE", EventRedemption = "REDEMPTION", EventAmortization = "AMORTIZATION", EventQuotaCut = "QUOTA_CUT", EventCoupon = "COUPON", EventTax = "TAX", EventBorrow = "BORROW", EventRepayment = "REPAYMENT".

maxNotesLength = 1000.

What each event type allows, as the spec's table:

| Event        | Units | Cash | Lot      | Fee | Allowed for                  |
| ------------ | ----- | ---- | -------- | --- | ---------------------------- |
| PURCHASE     | in    | out  | opens    | yes | any but a liability          |
| SALE         | out   | in   | required | yes | marked instruments           |
| REDEMPTION   | out   | in   | required | yes | any but a liability          |
| AMORTIZATION | none  | in   | required | no  | any but a liability          |
| QUOTA_CUT    | out   | none | required | no  | funds                        |
| COUPON       | none  | in   | optional | no  | instruments with terms       |
| TAX          | none  | out  | optional | no  | any but a liability          |
| BORROW       | none  | in   | opens    | no  | liabilities                  |
| REPAYMENT    | none  | out  | required | no  | liabilities                  |

Units are the rule's direction on a marked instrument and zero on any other.

# Types

## Transaction

1. ID int64
2. InstrumentID int
3. LotID int64, the lot the event opened or acts on, 0 for a coupon or tax on the whole holding
4. EventType string
5. QuantityChange Decimal, units
6. CashAmount Decimal, the cash that moved against the holding
7. Fee Decimal, part of the cash amount, never additional
8. ExecutedAt Time
9. EffectiveDate Date, the date the event economically applies to, supplied by the caller
10. Notes string

A stored ledger entry.

## DraftTransaction

1. InstrumentID int
2. LotID int64, 0 for an event that opens a lot
3. EventType string
4. QuantityChange Decimal
5. CashAmount Decimal
6. Fee Decimal
7. ExecutedAt Time
8. EffectiveDate Date
9. Notes string
10. YieldAtPurchase Decimal, the annual percent yield of a holding bought after issue, empty for none

Caller input that is not yet saved. An empty amount means zero.

## RecordResult

1. Transaction Transaction

## Lot

1. ID int64
2. InstrumentID int
3. OpenedOn Date, the effective date of the opening event
4. YieldAtPurchase Decimal, empty for none
5. Principal Decimal, the cash that opened the lot, positive
6. Units Decimal, the units it holds now, zero for holdings not valued by units

## TransactionFilter

1. InstrumentID \*int
2. LotID \*int64
3. EventType string, empty for any
4. From \*Date, inclusive effective date
5. To \*Date, inclusive effective date
6. Limit int, zero meaning the default, capped at the maximum of pkg/listing

## LotFilter

1. InstrumentID \*int

# Functions

## DraftTransaction.Normalize() DraftTransaction

Trim and upper-case the event type, trim the notes and the yield, and replace an empty quantity, cash amount or fee with 0.

## DraftTransaction.Validate() error

1. if the event type is unknown, return ErrInvalidInput.
2. if the instrument id is not positive, return ErrInvalidInput.
3. if executed at or the effective date is zero, return ErrInvalidInput.
4. if the notes are over maxNotesLength characters, return ErrInvalidInput.
5. if the cash amount is not a decimal number, or its sign is not the event's, return ErrInvalidInput.
6. if the fee is not a decimal number, is negative, or is over zero for an event with no fee, return ErrInvalidInput.
7. if the lot id is negative, is set on an event that opens a lot, or is missing on an event that requires one, return ErrInvalidInput.
8. if a yield at purchase is set on any event but a purchase, is not a decimal number or is not over zero, return ErrInvalidInput.
9. Return nil.

Call Normalize first; Validate does not normalize.

## DraftTransaction.ValidateFor(instrument Instrument) error

1. if the event is not allowed for the instrument, return ErrInvalidInput.
2. if the quantity is not a decimal number, return ErrInvalidInput.
3. if the instrument is not marked and the quantity is not zero, return ErrInvalidInput.
4. if the instrument is marked and the quantity is not positive for an event moving units in, or not negative for one moving units out, or is anything but zero for one moving none, return ErrInvalidInput.
5. Return nil.

Call it on a validated draft.

## DraftTransaction.Opens() bool

Whether the event type opens a lot: a purchase or a borrowing.

## TransactionFilter.Normalize() (TransactionFilter, error)

Reject a negative limit, apply the limit default and cap, trim and upper-case the event type.

#### Errors

- if the limit is negative, the event type is set and unknown, or from is after to, return ErrInvalidInput.
