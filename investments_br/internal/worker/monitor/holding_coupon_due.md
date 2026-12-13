# Types

## HoldingCouponDue

1. valuations ValuationStore
2. instruments InstrumentStore
3. ledger LedgerStore
4. events EventStore
5. fx FX
6. today Today

Watches scheduled coupons that no ledger entry covers. Specified in spc/monitors/holding-coupon-due.spec.md.

# Functions

## NewHoldingCouponDue(valuations ValuationStore, instruments InstrumentStore, ledger LedgerStore, events EventStore, fx FX, today Today) \*HoldingCouponDue

Build the monitor.

## HoldingCouponDue.Name() string

The event type without its prefix: holding.coupon_due.

## HoldingCouponDue.ValidateParams(params Params) error

Accept `grace` (default 3d), `lookback` (default 30d, not shorter than the grace), `tolerance` (default 5d) and `held_instruments` and `instruments` (default the held ones); refuse any other key.

## HoldingCouponDue.Run(ctx Context, params Params) error

For each selected instrument with terms, and each scheduled coupon date from the lookback before today to the grace before today:

1. Skip the date if the holding was not held on it.
2. Skip it if a coupon entry exists within the tolerance of it.
3. Record a holding coupon due event with the scheduled date, the days ago, the expected coupon (a fixed rate with a face value: face value times the rate over the coupons in a year) and the rate of today, and as subject the instrument id, an at sign and the date.

#### Errors

- Return the failures joined, each naming the instrument and date.
