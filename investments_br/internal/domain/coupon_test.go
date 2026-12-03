package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func day(text string) time.Time {
	parsed, err := time.Parse(time.DateOnly, text)
	if err != nil {
		panic(err)
	}

	return parsed
}

func dates(list []time.Time) []string {
	out := []string{}
	for _, date := range list {
		out = append(out, date.Format(time.DateOnly))
	}

	return out
}

func TestCouponDates(t *testing.T) {
	semiannual := AccrualTerms{
		IssueDate: day("2026-01-15"), MaturityDate: day("2028-01-15"), CouponFrequency: CouponSemiannual, CouponDay: 15,
	}

	require.Equal(t, []string{"2026-07-15", "2027-01-15", "2027-07-15", "2028-01-17"},
		dates(CouponDates(semiannual, day("2026-01-01"), day("2030-01-01"))),
		"half a year apart, the last on the maturity date moved from a Saturday to the next business day")

	require.Equal(t, []string{"2027-01-15", "2027-07-15"}, dates(CouponDates(semiannual, day("2027-01-01"), day("2027-12-31"))),
		"only the range asked for")

	monthly := AccrualTerms{IssueDate: day("2026-01-31"), MaturityDate: day("2026-05-31"), CouponFrequency: CouponMonthly, CouponDay: 31}
	require.Equal(t, []string{"2026-03-02", "2026-03-31", "2026-04-30", "2026-06-01"},
		dates(CouponDates(monthly, day("2026-01-01"), day("2026-12-31"))),
		"the 31st clamps to the month's last day, Feb 28 is a Saturday and moves to Monday Mar 2; the issue day itself is not a coupon")

	annual := AccrualTerms{IssueDate: day("2026-03-10"), CouponFrequency: CouponAnnual, CouponDay: 10}
	require.Equal(t, []string{"2027-03-10", "2028-03-10"}, dates(CouponDates(annual, day("2026-01-01"), day("2028-12-31"))),
		"no maturity date, the range ends it")

	for name, terms := range map[string]AccrualTerms{
		"no coupon":    {IssueDate: day("2026-01-15"), CouponFrequency: CouponNone, CouponDay: 15},
		"no day":       {IssueDate: day("2026-01-15"), CouponFrequency: CouponMonthly},
		"no issue":     {CouponFrequency: CouponMonthly, CouponDay: 15},
		"unknown freq": {IssueDate: day("2026-01-15"), CouponFrequency: "WEEKLY", CouponDay: 15},
	} {
		require.Empty(t, CouponDates(terms, day("2026-01-01"), day("2030-01-01")), name)
	}
}

func TestCouponsPerYear(t *testing.T) {
	require.Equal(t, 12, CouponsPerYear(CouponMonthly))
	require.Equal(t, 2, CouponsPerYear(CouponSemiannual))
	require.Equal(t, 1, CouponsPerYear(CouponAnnual))
	require.Zero(t, CouponsPerYear(CouponNone))
}
