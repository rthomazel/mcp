package fx

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	hitTTL  = time.Hour
	missTTL = 5 * time.Minute
)

// Source returns the rate of the display currency on a date, fetched from the provider and kept for a while, so the
// monitors of one run share a request. It never fails: no rate is nil, and the event is recorded without one.
type Source struct {
	provider domain.FXProvider
	currency string
	clock    func() time.Time

	mu    sync.Mutex
	cache map[time.Time]entry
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
		slog.WarnContext(ctx, "fetching the display currency rate failed, events carry reais only",
			"currency", s.currency, "provider", s.provider.Name(), "err", err)

		s.cache[date] = entry{expires: now.Add(missTTL)}

		return nil
	}

	s.cache[date] = entry{rate: &rate, expires: now.Add(hitTTL)}

	return &rate
}
