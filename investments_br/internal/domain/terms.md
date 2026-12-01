# Constants

IndexCDI = "CDI", IndexSelic = "SELIC", IndexIPCA = "IPCA", IndexFixed = "FIXED".

CouponNone = "NONE", CouponMonthly = "MONTHLY", CouponSemiannual = "SEMIANNUAL", CouponAnnual = "ANNUAL".

AmortizationBullet = "BULLET", AmortizationAmortizing = "AMORTIZING".

# Types

## AccrualTerms

1. IndexName string
2. IndexPercent Decimal, the percent of the index, 100 being the index itself
3. SpreadRate Decimal, the annual percent over the index, or the fixed rate itself for FIXED
4. IssueDate Date
5. MaturityDate Date, zero for holdings with daily liquidity
6. FaceValue Decimal, empty when unknown
7. CouponFrequency string
8. CouponDay int, the day of the month a coupon is due, 0 when there is none
9. Amortization string

The contract terms of an ACCRUAL instrument, kept apart from any purchase: they drive the coupons and the due date. CDI and SELIC pay IndexPercent of the index plus SpreadRate, IPCA pays the index plus SpreadRate and FIXED pays SpreadRate alone.

# Functions

## AccrualTerms.Normalize() AccrualTerms

Upper-case the index, coupon frequency and amortization, trim the decimals and fill the defaults: percent 100, spread 0, coupon frequency NONE, amortization BULLET.

## AccrualTerms.Validate() error

1. if the index is not one of the Index constants, return ErrInvalidInput.
2. if the percent or the spread is not a decimal number, return ErrInvalidInput.
3. if the percent is not over zero, or is not 100 for an index other than CDI and SELIC, return ErrInvalidInput.
4. if the spread is negative, or zero for FIXED, return ErrInvalidInput.
5. if the issue date is zero, or the maturity date is given and not after it, return ErrInvalidInput.
6. if the face value is given and is not a decimal number over zero, return ErrInvalidInput.
7. if the coupon frequency is not one of the Coupon constants, return ErrInvalidInput.
8. if the coupon frequency is NONE and a coupon day is given, return ErrInvalidInput.
9. if the coupon frequency is not NONE and the coupon day is not 1 to 31 or the maturity date is zero, return ErrInvalidInput.
10. if the amortization is not one of the Amortization constants, return ErrInvalidInput.
11. Return nil.

Call Normalize first; Validate does not normalize.
