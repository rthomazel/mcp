# Types

## TaxBandStepData

The payload of the tax band step event: the instrument id and name, the lot id and its opening date, the date, the step date and how many days away it is, the lot's gain, the income tax rate and the transaction tax percent now and at the step, the estimated tax now and at the step, the saving, and the foreign currency rate when there is one. The gain is held constant, so the saving is the rule's alone.

## HoldingMaturityData

The payload of the holding maturity event: the instrument id and name, the step, the date, the maturity date, the days remaining, the gross value, the net value when worked out and the foreign currency rate when there is one.

## HoldingCouponDueData

The payload of the holding coupon due event: the instrument id and name, the date, the scheduled date, the days ago, the expected coupon when the terms give one and the foreign currency rate when there is one.

## ReportStaleData

The payload of the report stale event: the instrument id and name, the date, the date and value of the latest report (none when there is none), the age in days and the foreign currency rate when there is one.
