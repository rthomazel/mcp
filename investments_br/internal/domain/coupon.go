package domain

import (
	"time"

	"github.com/rthomazel/mcp/pkg/decimal"
)

// monthsPerCoupon is the months between two coupons of a frequency.
var monthsPerCoupon = map[string]int{CouponMonthly: 1, CouponSemiannual: 6, CouponAnnual: 12}

// CouponDates returns the dates a coupon is due from the first date to the last, inclusive, ascending: the coupon day of
// every month, half year or year from the issue date's month, after the issue date and not after the maturity date, a
// day the month lacks moved to its last, and a day that is not a business day moved to the next one. Terms with no
// coupon, no coupon day or no issue date have none. The schedule is a function of the terms alone.
func CouponDates(terms AccrualTerms, from, to decimal.Date) []decimal.Date {
	step, ok := monthsPerCoupon[terms.CouponFrequency]
	if !ok || terms.CouponDay < 1 || terms.IssueDate.IsZero() {
		return nil
	}

	var dates []decimal.Date

	for month := 0; ; month += step {
		nominal := couponDay(terms.IssueDate, month, terms.CouponDay)
		due := NextBusinessDay(nominal)

		if due.After(to) || (!terms.MaturityDate.IsZero() && nominal.After(terms.MaturityDate)) {
			return dates
		}

		if nominal.After(terms.IssueDate) && !due.Before(from) {
			dates = append(dates, due)
		}
	}
}

// couponDay is the coupon day of the month that is the given number of months after the issue date's month, clamped
// to the length of that month.
func couponDay(issue decimal.Date, months, day int) decimal.Date {
	first := time.Date(issue.Year(), issue.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()

	return first.AddDate(0, 0, min(day, last)-1)
}

// CouponsPerYear is how many coupons a frequency pays in a year, zero for none.
func CouponsPerYear(frequency string) int {
	if step, ok := monthsPerCoupon[frequency]; ok {
		return 12 / step
	}

	return 0
}
