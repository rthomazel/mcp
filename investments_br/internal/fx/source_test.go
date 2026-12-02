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
