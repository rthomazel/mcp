package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

// seedRates stores the same daily rate for every business day from the first date to the last, inclusive.
func seedRates(t *testing.T, store *Store, index, value, from, to string) {
	t.Helper()

	var rates []domain.Rate

	for date := day(from); !date.After(day(to)); date = date.AddDate(0, 0, 1) {
		if domain.IsBusinessDay(date) {
			rates = append(rates, domain.Rate{IndexName: index, Date: date, Value: decimal.Decimal(value)})
		}
	}

	_, err := store.UpsertRates(context.Background(), rates)
	require.NoError(t, err)
}

func TestUpsertAndListRates(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)

	changed, err := store.UpsertRates(ctx, []domain.Rate{
		{IndexName: "cdi", Date: day("2026-11-25"), Value: "0.050788"},
		{IndexName: "CDI", Date: day("2026-11-26"), Value: "0.050788"},
		{IndexName: "SELIC", Date: day("2026-11-26"), Value: "0.050788"},
		{IndexName: "IPCA", Date: day("2026-10-01"), Value: "0.14"},
	})
	require.NoError(t, err)
	require.Equal(t, 4, changed)

	changed, err = store.UpsertRates(ctx, []domain.Rate{
		{IndexName: "CDI", Date: day("2026-11-26"), Value: "0.050788"}, // the same
		{IndexName: "CDI", Date: day("2026-11-25"), Value: "0.05"},     // a revision
	})
	require.NoError(t, err)
	require.Equal(t, 1, changed, "only the changed value counts")

	t.Run("an invalid rate stores nothing", func(t *testing.T) {
		_, err := store.UpsertRates(ctx, []domain.Rate{
			{IndexName: "CDI", Date: day("2026-11-27"), Value: "0.05"},
			{IndexName: "IPCA", Date: day("2026-11-15"), Value: "0.1"},
		})
		require.ErrorIs(t, err, domain.ErrInvalidInput)

		latest, err := store.LatestRateDate(ctx, "CDI")
		require.NoError(t, err)
		require.True(t, latest.Equal(day("2026-11-26")))
	})

	all, err := store.ListRates(ctx, domain.RateFilter{})
	require.NoError(t, err)
	require.Len(t, all, 4)
	require.True(t, all[0].Date.Equal(day("2026-11-26")), "newest first")

	cdi, err := store.ListRates(ctx, domain.RateFilter{IndexName: "cdi"})
	require.NoError(t, err)
	require.Len(t, cdi, 2)
	require.EqualValues(t, "0.05", cdi[1].Value, "the revision replaced the value")

	from, to := day("2026-11-26"), day("2026-11-26")
	ranged, err := store.ListRates(ctx, domain.RateFilter{From: &from, To: &to, Limit: 1})
	require.NoError(t, err)
	require.Len(t, ranged, 1)

	none, err := store.ListRates(ctx, domain.RateFilter{IndexName: "SELIC", From: &to})
	require.NoError(t, err)
	require.Len(t, none, 1)

	_, err = store.ListRates(ctx, domain.RateFilter{IndexName: "DI"})
	require.ErrorIs(t, err, domain.ErrInvalidInput)
}

func TestLatestRateDate(t *testing.T) {
	store := newTestStore(t)

	latest, err := store.LatestRateDate(context.Background(), "CDI")
	require.NoError(t, err)
	require.Nil(t, latest)
}

func TestEnsureCalendar(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)

	require.NoError(t, store.EnsureCalendar(ctx, day("2025-06-01"), day("2026-02-01")))
	require.NoError(t, store.EnsureCalendar(ctx, day("2026-01-01"), day("2026-01-01")), "idempotent")

	var count int

	require.NoError(t, store.db.Get(&count, `SELECT count(*) FROM business_days`))
	require.Equal(t, len(domain.BusinessDays(2025))+len(domain.BusinessDays(2026)), count)

	var years int

	require.NoError(t, store.db.Get(&years, `SELECT count(*) FROM calendar_years`))
	require.Equal(t, 2, years)
}

func TestRateGaps(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)

	seedRates(t, store, "CDI", "0.05", "2026-02-02", "2026-02-27") // Carnival on the 16th and 17th is skipped
	_, err := store.db.ExecContext(ctx, `DELETE FROM index_rates WHERE date = '2026-02-10'`)
	require.NoError(t, err)

	_, err = store.UpsertRates(ctx, []domain.Rate{{IndexName: "CDI", Date: day("2026-02-14"), Value: "0.05"}}) // a Saturday
	require.NoError(t, err)

	gaps, err := store.RateGaps(ctx, "cdi", day("2026-02-02"), day("2026-03-02"))
	require.NoError(t, err)
	require.Equal(t, "CDI", gaps.IndexName)
	require.Equal(t, []string{"2026-02-10", "2026-03-02"}, dateStrings(gaps.Missing))
	require.Equal(t, []string{"2026-02-14"}, dateStrings(gaps.Unexpected))

	t.Run("a complete range", func(t *testing.T) {
		clean, err := store.RateGaps(ctx, "CDI", day("2026-02-16"), day("2026-02-20"))
		require.NoError(t, err)
		require.Equal(t, []string{}, append([]string{}, dateStrings(clean.Missing)...))
		require.Empty(t, clean.Unexpected)
	})

	t.Run("monthly", func(t *testing.T) {
		_, err := store.UpsertRates(ctx, []domain.Rate{
			{IndexName: "IPCA", Date: day("2026-01-01"), Value: "0.4"},
			{IndexName: "IPCA", Date: day("2026-03-01"), Value: "0.3"},
		})
		require.NoError(t, err)

		monthly, err := store.RateGaps(ctx, "IPCA", day("2026-01-15"), day("2026-04-02"))
		require.NoError(t, err)
		require.Equal(t, []string{"2026-02-01", "2026-04-01"}, dateStrings(monthly.Missing))
	})

	t.Run("invalid", func(t *testing.T) {
		for _, call := range []func() error{
			func() error { _, err := store.RateGaps(ctx, "", day("2026-01-01"), day("2026-01-02")); return err },
			func() error { _, err := store.RateGaps(ctx, "DI", day("2026-01-01"), day("2026-01-02")); return err },
			func() error { _, err := store.RateGaps(ctx, "CDI", day("2026-01-03"), day("2026-01-02")); return err },
		} {
			require.ErrorIs(t, call(), domain.ErrInvalidInput)
		}
	})
}

func dateStrings(dates []time.Time) []string {
	var out []string
	for _, date := range dates {
		out = append(out, date.Format(time.DateOnly))
	}

	return out
}
