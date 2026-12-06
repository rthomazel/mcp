package fx

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	hitTTL  = time.Hour
	missTTL = 5 * time.Minute
	// lookback is how many days before the first day asked for are fetched, so a weekend or a holiday finds the day
	// before it.
	lookback = 10
	// settledAfter is how many days old a day must be for its close to be kept for good.
	settledAfter = 2
)

// Source returns the rate of the display currency on a date, fetched from the provider and kept for a while, so the
// monitors of one run share a request. It never fails: no rate is nil, and the event is recorded without one.
type Source struct {
	provider domain.FXProvider
	currency string
	clock    func() time.Time

	mu    sync.Mutex
	cache map[time.Time]entry

	// series are the closes kept by Rates, by day, and the range of days they cover; a day in the range with no close
	// is a day the provider has none for.
	series      map[time.Time]domain.FXRate
	from, to    time.Time
	tailFetched time.Time
	failedUntil time.Time
}

type entry struct {
	rate    *domain.FXRate
	expires time.Time
}

// NewSource builds a Source of currency, USD or EUR. A nil provider or a currency of NONE gives a Source that never
// has a rate.
func NewSource(provider domain.FXProvider, currency string) *Source {
	return &Source{provider: provider, currency: currency, clock: time.Now, cache: map[time.Time]entry{}}
}

// Enabled reports whether the source can have a rate.
func (s *Source) Enabled() bool {
	return s != nil && s.provider != nil && s.currency != "" && s.currency != domain.CurrencyNone
}

// Rate returns the rate on the latest day on or before date, or nil when the source is disabled or the provider
// failed; the failure is logged.
func (s *Source) Rate(ctx context.Context, date decimal.Date) *domain.FXRate {
	if !s.Enabled() {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.clock()
	if cached, ok := s.cache[date]; ok && now.Before(cached.expires) {
		return cached.rate
	}

	rate, err := s.provider.FetchRate(ctx, s.currency, date)
	if err != nil {
		slog.WarnContext(ctx, "fetching the display currency rate failed, events carry BRL only",
			"currency", s.currency, "provider", s.provider.Name(), "err", err)

		s.cache[date] = entry{expires: now.Add(missTTL)}

		return nil
	}

	s.cache[date] = entry{rate: &rate, expires: now.Add(hitTTL)}

	return &rate
}

// Rates returns the rate on each of the dates, the close of the latest day on or before it, keyed by date; a date
// with no rate is left out. A provider that can give a range of days is asked once for all of them, and what it
// returns is kept: the closes of settled days for good, those of the last days for an hour. Only the stretch not yet
// held is fetched. A failure is logged and the rates already held are still served.
func (s *Source) Rates(ctx context.Context, dates []decimal.Date) map[decimal.Date]*domain.FXRate {
	found := map[decimal.Date]*domain.FXRate{}

	if !s.Enabled() || len(dates) == 0 {
		return found
	}

	ranged, ok := s.provider.(domain.FXRangeProvider)
	if !ok {
		for _, date := range dates {
			if rate := s.Rate(ctx, date); rate != nil {
				found[date] = rate
			}
		}

		return found
	}

	first, last := slices.MinFunc(dates, time.Time.Compare), slices.MaxFunc(dates, time.Time.Compare)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.fill(ctx, ranged, first.AddDate(0, 0, -lookback), last)

	days := make([]time.Time, 0, len(s.series))
	for day := range s.series {
		days = append(days, day)
	}

	slices.SortFunc(days, time.Time.Compare)

	for _, date := range dates {
		at, hit := slices.BinarySearchFunc(days, date, time.Time.Compare)
		if !hit {
			at--
		}

		if at >= 0 {
			rate := s.series[days[at]]
			found[date] = &rate
		}
	}

	return found
}

// fill fetches the stretch of [lo, hi] that is not held, or that may still change, and keeps it.
func (s *Source) fill(ctx context.Context, provider domain.FXRangeProvider, lo, hi time.Time) {
	now := s.clock()
	if now.Before(s.failedUntil) {
		return
	}

	type stretch struct{ from, to time.Time }

	var wanted []stretch

	today := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	settled := today.AddDate(0, 0, -settledAfter)

	switch {
	case s.series == nil:
		wanted = append(wanted, stretch{lo, hi})
	default:
		if lo.Before(s.from) {
			wanted = append(wanted, stretch{lo, s.from})
		}

		switch {
		case hi.After(s.to):
			wanted = append(wanted, stretch{s.to, hi})
		case hi.After(settled) && now.Sub(s.tailFetched) > hitTTL:
			wanted = append(wanted, stretch{maxTime(settled, s.from), maxTime(hi, s.to)})
		}
	}

	for _, want := range wanted {
		rates, err := provider.FetchRates(ctx, s.currency, want.from, want.to)
		if err != nil {
			slog.WarnContext(ctx, "fetching the display currency rates failed, they are left out",
				"currency", s.currency, "provider", s.provider.Name(), "err", err)

			s.failedUntil = now.Add(missTTL)

			return
		}

		if s.series == nil {
			s.series, s.from, s.to = map[time.Time]domain.FXRate{}, want.from, want.to
		}

		for _, rate := range rates {
			s.series[rate.Date] = rate
		}

		s.from, s.to = minTime(s.from, want.from), maxTime(s.to, want.to)

		if !want.to.Before(hi) {
			s.tailFetched = now
		}
	}
}

func maxTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}

	return a
}

func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}

	return a
}
