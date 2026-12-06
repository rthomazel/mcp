# Types

## HoldingMaturityData

The payload of the holding maturity event: the instrument id and name, the step, the date, the maturity date, the days remaining, the gross value, the net value when worked out and the foreign currency rate when there is one.

## HoldingCouponDueData

The payload of the holding coupon due event: the instrument id and name, the date, the scheduled date, the days ago, the expected coupon when the terms give one and the foreign currency rate when there is one.

## ReportStaleData

The payload of the report stale event: the instrument id and name, the date, the date and value of the latest report (none when there is none), the age in days and the foreign currency rate when there is one.
