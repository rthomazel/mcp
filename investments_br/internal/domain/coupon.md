# Functions

## CouponDates(terms AccrualTerms, from Date, to Date) []Date

The dates coupons are due within the range, both ends inclusive. Nominal dates fall on the coupon day every month, six months or year from the issue month; one must be after the issue date and not after the maturity date, and a coupon day the month lacks is its last day. A nominal date on a non-business day is due the next business day, and that due date is the one tested against the range. None for terms with no coupon.

## CouponsPerYear(frequency string) int

12, 2 or 1 for monthly, semiannual or annual, 0 for none.
