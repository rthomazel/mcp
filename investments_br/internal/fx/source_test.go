package fx

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

type provider struct {
	calls int
	err   error
}

func (p *provider) Name() string { return "fake" }

func (p *provider) FetchRate(_ context.Context, currency string, date decimal.Date) (domain.FXRate, error) {
	p.calls++

	return domain.FXRate{Currency: currency, Rate: "5.5", Date: date}, p.err
}

func day(value string) time.Time {
	parsed, _ := time.Parse(time.DateOnly, value)

	return parsed
}

func TestRateIsKept(t *testing.T) {
	fake := &provider{}
	source := NewSource(fake, "USD")
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	source.clock = func() time.Time { return now }

	rate := source.Rate(context.Background(), day("2026-12-01"))
	require.Equal(t, "5.5", string(rate.Rate))
	require.Equal(t, "USD", rate.Currency)

	_ = source.Rate(context.Background(), day("2026-12-01"))
	require.Equal(t, 1, fake.calls, "the second asks no one")

	_ = source.Rate(context.Background(), day("2026-11-30"))
	require.Equal(t, 2, fake.calls, "another date is another request")

	now = now.Add(2 * time.Hour)
	_ = source.Rate(context.Background(), day("2026-12-01"))
	require.Equal(t, 3, fake.calls, "a rate is kept for an hour")
}

func TestFailureIsNilAndRetriedLater(t *testing.T) {
	fake := &provider{err: errors.New("down")}
	source := NewSource(fake, "EUR")
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	source.clock = func() time.Time { return now }

	require.Nil(t, source.Rate(context.Background(), day("2026-12-01")))
	require.Nil(t, source.Rate(context.Background(), day("2026-12-01")))
	require.Equal(t, 1, fake.calls)

	now = now.Add(10 * time.Minute)
	fake.err = nil
	require.NotNil(t, source.Rate(context.Background(), day("2026-12-01")))
	require.Equal(t, 2, fake.calls)
}

func TestDisabled(t *testing.T) {
	for name, source := range map[string]*Source{
		"none":        NewSource(&provider{}, domain.CurrencyNone),
		"no provider": NewSource(nil, "USD"),
		"empty":       NewSource(&provider{}, ""),
		"nil source":  nil,
	} {
		t.Run(name, func(t *testing.T) {
			require.False(t, source.Enabled())
			require.Nil(t, source.Rate(context.Background(), day("2026-12-01")))
		})
	}
}

type rangeProvider struct {
	provider
	asked [][2]time.Time
	bars  map[time.Time]string
}

func (p *rangeProvider) FetchRates(_ context.Context, currency string, from, to decimal.Date) ([]domain.FXRate, error) {
	p.asked = append(p.asked, [2]time.Time{from, to})

	if p.err != nil {
		return nil, p.err
	}

	var rates []domain.FXRate

	for date := from; !date.After(to); date = date.AddDate(0, 0, 1) {
		if rate, ok := p.bars[date]; ok {
			rates = append(rates, domain.FXRate{Currency: currency, Rate: decimal.Decimal(rate), Date: date})
		}
	}

	return rates, nil
}

func newRanged() (*Source, *rangeProvider, *time.Time) {
	fake := &rangeProvider{bars: map[time.Time]string{
		day("2026-11-26"): "5.60", day("2026-11-27"): "5.61", day("2026-11-30"): "5.62", day("2026-12-01"): "5.63",
		day("2026-12-02"): "5.64", day("2026-12-03"): "5.65", day("2026-12-04"): "5.66",
	}}
	source := NewSource(fake, "USD")
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	source.clock = func() time.Time { return now }

	return source, fake, &now
}

func TestRatesAreOneRequestAndKept(t *testing.T) {
	source, fake, now := newRanged()
	ctx := context.Background()
	dates := []decimal.Date{day("2026-11-27"), day("2026-11-28"), day("2026-12-04"), day("2026-12-06")}

	got := source.Rates(ctx, dates)
	require.Len(t, fake.asked, 1, "every date in one request")
	require.Equal(t, day("2026-11-17"), fake.asked[0][0], "with the lookback before the first date")
	require.Equal(t, day("2026-12-06"), fake.asked[0][1])

	require.EqualValues(t, "5.61", got[day("2026-11-27")].Rate)
	require.EqualValues(t, "5.61", got[day("2026-11-28")].Rate, "a Saturday takes the Friday before")
	require.Equal(t, day("2026-11-27"), got[day("2026-11-28")].Date)
	require.EqualValues(t, "5.66", got[day("2026-12-06")].Rate, "a Sunday takes the Friday before")

	_ = source.Rates(ctx, dates)
	require.Len(t, fake.asked, 1, "the second asks no one")

	_ = source.Rates(ctx, []decimal.Date{day("2026-12-01")})
	require.Len(t, fake.asked, 1, "a date inside the range asks no one")

	*now = now.Add(30 * time.Minute)
	_ = source.Rates(ctx, dates)
	require.Len(t, fake.asked, 1, "the last days are kept for an hour")

	*now = now.Add(2 * time.Hour)
	_ = source.Rates(ctx, dates)
	require.Len(t, fake.asked, 2, "then fetched again")
	require.Equal(t, day("2026-12-04"), fake.asked[1][0], "only the last days")

	_ = source.Rates(ctx, []decimal.Date{day("2026-11-27")})
	require.Len(t, fake.asked, 2, "settled days are kept for good")
}

func TestRatesFetchOnlyTheMissingStretch(t *testing.T) {
	source, fake, _ := newRanged()
	ctx := context.Background()

	_ = source.Rates(ctx, []decimal.Date{day("2026-12-01")})
	require.Len(t, fake.asked, 1)

	_ = source.Rates(ctx, []decimal.Date{day("2026-11-27")})
	require.Len(t, fake.asked, 2)
	require.Equal(t, [2]time.Time{day("2026-11-17"), day("2026-11-21")}, fake.asked[1], "the days before what is held")

	_ = source.Rates(ctx, []decimal.Date{day("2026-12-04")})
	require.Len(t, fake.asked, 3)
	require.Equal(t, day("2026-12-01"), fake.asked[2][0], "the days after what is held")
}

func TestRatesFailureServesWhatIsHeld(t *testing.T) {
	source, fake, now := newRanged()
	ctx := context.Background()

	require.NotEmpty(t, source.Rates(ctx, []decimal.Date{day("2026-12-01")}))

	fake.err = errors.New("down")
	got := source.Rates(ctx, []decimal.Date{day("2026-12-01"), day("2026-11-01")})
	require.Contains(t, got, day("2026-12-01"), "what is held is served")
	require.NotContains(t, got, day("2026-11-01"))

	asked := len(fake.asked)
	_ = source.Rates(ctx, []decimal.Date{day("2026-11-01")})
	require.Len(t, fake.asked, asked, "a failure is not retried at once")

	*now = now.Add(10 * time.Minute)
	fake.err = nil
	_ = source.Rates(ctx, []decimal.Date{day("2026-11-01")})
	require.Greater(t, len(fake.asked), asked, "it is retried later")
}

func TestRatesWithoutRangeAskOneByOne(t *testing.T) {
	fake := &provider{}
	source := NewSource(fake, "USD")

	got := source.Rates(context.Background(), []decimal.Date{day("2026-12-01"), day("2026-12-02")})
	require.Len(t, got, 2)
	require.Equal(t, 2, fake.calls)
}

func TestRatesDisabled(t *testing.T) {
	require.Empty(t, NewSource(&rangeProvider{}, "NONE").Rates(context.Background(), []decimal.Date{day("2026-12-01")}))
	require.Empty(t, NewSource(nil, "USD").Rates(context.Background(), []decimal.Date{day("2026-12-01")}))
}
