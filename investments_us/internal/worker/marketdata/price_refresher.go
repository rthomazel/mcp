package marketdata

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

// PriceRefresher orchestrates the provider and the store. It holds no state of its own.
type PriceRefresher struct {
	store    domain.GenericStore
	prices   domain.PriceStore
	provider domain.PriceProvider
	filler   domain.PriceProvider // fills the days of a crypto series the provider left out, nil for none
}

// RefreshResult is the outcome of refreshing one instrument.
type RefreshResult struct {
	Instrument domain.Instrument
	From       *domain.Date // nil for a full history
	Bars       int
	Err        error
}

// NewPriceRefresher builds a PriceRefresher over the store and the provider.
func NewPriceRefresher(store domain.GenericStore, prices domain.PriceStore, provider domain.PriceProvider) *PriceRefresher {
	return &PriceRefresher{store: store, prices: prices, provider: provider}
}

// WithGapFiller sets the provider that fills the days a crypto instrument has no price for,
// after the primary provider was read. It never fails a refresh.
func (r *PriceRefresher) WithGapFiller(filler domain.PriceProvider) *PriceRefresher {
	r.filler = filler

	return r
}

// RegisterInstrument fetches the full history, registers the instrument and
// stores the history. The history is fetched first so a mistyped symbol never
// creates an instrument that can never be priced. If storing fails after
// registering, the instrument is returned with the error and the next refresh
// backfills it.
func (r *PriceRefresher) RegisterInstrument(ctx context.Context, draft domain.Instrument) (domain.Instrument, error) {
	draft = draft.Normalize()
	if err := draft.Validate(); err != nil {
		return domain.Instrument{}, err
	}

	bars, err := r.provider.FetchPrices(ctx, draft, nil)
	if errors.Is(err, domain.ErrSymbolNotFound) {
		return domain.Instrument{}, fmt.Errorf("%w: %s is not covered by %s: %w",
			domain.ErrInvalidInput, draft.Symbol, r.provider.Name(), err)
	}

	if err != nil {
		return domain.Instrument{}, fmt.Errorf("fetching history for %s: %w", draft.Symbol, err)
	}

	instrument, err := r.store.RegisterInstrument(ctx, draft)
	if err != nil {
		return domain.Instrument{}, err
	}

	if err := r.prices.Upsert(ctx, instrument.ID, bars); err != nil {
		return instrument, fmt.Errorf("instrument %s registered but backfill failed: %w", instrument.Symbol, err)
	}

	r.fillGaps(ctx, instrument)

	return instrument, nil
}

// RefreshInstrument fetches from the latest stored date inclusive, since the
// provider revises a day after first publishing it, or the full history when
// the instrument has no prices. A from date earlier than that re-fetches older
// history; the start is never later than the latest stored date, so no gap opens.
// It ignores holdings: a caller can refresh any named instrument.
func (r *PriceRefresher) RefreshInstrument(ctx context.Context, instrument domain.Instrument, from *domain.Date) RefreshResult {
	result := RefreshResult{Instrument: instrument}

	fail := func(step string, err error) RefreshResult {
		result.Err = fmt.Errorf("%s for %s: %w", step, instrument.Symbol, err)

		return result
	}

	latest, err := r.prices.LatestDate(ctx, instrument.ID)
	if err != nil {
		return fail("reading latest price date", err)
	}

	start := latest
	if from != nil && latest != nil && from.Before(*latest) {
		start = from
	}

	bars, err := r.provider.FetchPrices(ctx, instrument, start)
	if err != nil {
		return fail("fetching prices", err)
	}

	if err := r.prices.Upsert(ctx, instrument.ID, bars); err != nil {
		return fail("storing prices", err)
	}

	result.From = start
	result.Bars = len(bars)

	r.fillGaps(ctx, instrument)

	return result
}

// fillGaps asks the filler for the days of a crypto series that have no price, from the first
// holding or price through the latest stored price, and stores what it has. Only missing days are written, so the primary's
// bars are never replaced. A failure leaves the gap, which the next refresh tries again, and is
// only logged: the primary provider's refresh stands.
func (r *PriceRefresher) fillGaps(ctx context.Context, instrument domain.Instrument) {
	if r.filler == nil || instrument.InstrumentType != domain.InstrumentCrypto {
		return
	}

	missing, err := r.prices.MissingDates(ctx, instrument.ID)
	if err != nil {
		slog.WarnContext(ctx, "reading missing price dates failed", "symbol", instrument.Symbol, "err", err)

		return
	}

	if len(missing) == 0 {
		return
	}

	bars, err := r.filler.FetchPrices(ctx, instrument, &missing[0])
	if err != nil {
		slog.WarnContext(ctx, "filling price gaps failed", "symbol", instrument.Symbol, "provider", r.filler.Name(),
			"missing", len(missing), "from", missing[0].Format(time.DateOnly), "to", missing[len(missing)-1].Format(time.DateOnly), "err", err)

		return
	}

	wanted := make(map[time.Time]bool, len(missing))
	for _, date := range missing {
		wanted[date] = true
	}

	filled := make([]domain.PriceBar, 0, len(missing))

	for _, bar := range bars {
		if wanted[bar.Date] {
			filled = append(filled, bar)
		}
	}

	if err := r.prices.Upsert(ctx, instrument.ID, filled); err != nil {
		slog.WarnContext(ctx, "storing filled prices failed", "symbol", instrument.Symbol, "err", err)

		return
	}

	if len(filled) > 0 {
		slog.WarnContext(ctx, "price gaps filled", "symbol", instrument.Symbol, "provider", r.filler.Name(), "filled", len(filled),
			"from", filled[0].Date.Format(time.DateOnly), "to", filled[len(filled)-1].Date.Format(time.DateOnly))
	}

	if remaining := len(missing) - len(filled); remaining > 0 {
		slog.WarnContext(ctx, "price gaps remain", "symbol", instrument.Symbol, "provider", r.filler.Name(), "missing", remaining)
	}
}

// RefreshAll refreshes every held instrument, those with a positive quantity,
// in order. Rate limiting stops the run and marks the remaining instruments;
// any other failure is left in that instrument's result and the run continues.
// A sold instrument costs no provider request.
func (r *PriceRefresher) RefreshAll(ctx context.Context, from *domain.Date) ([]RefreshResult, error) {
	positions, err := r.store.GetPositions(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("reading held instruments: %w", err)
	}

	instruments := make([]domain.Instrument, 0, len(positions.Positions))
	for _, position := range positions.Positions {
		instruments = append(instruments, domain.Instrument{
			ID: position.InstrumentID, Symbol: position.Symbol, Exchange: position.Exchange,
			InstrumentType: position.InstrumentType,
		})
	}

	results := make([]RefreshResult, 0, len(instruments))

	for i, instrument := range instruments {
		if err := ctx.Err(); err != nil {
			return results, err
		}

		result := r.RefreshInstrument(ctx, instrument, from)
		results = append(results, result)

		if errors.Is(result.Err, domain.ErrRateLimited) {
			for _, skipped := range instruments[i+1:] {
				results = append(results, RefreshResult{Instrument: skipped, Err: domain.ErrRateLimited})
			}

			break
		}
	}

	return results, nil
}

const runTimeout = 30 * time.Minute

// RunTimesDescription renders the run times for the startup log.
func RunTimesDescription(runTimes []domain.ClockTime, timezone string) string {
	parts := make([]string, 0, len(runTimes))
	for _, runTime := range runTimes {
		parts = append(parts, runTime.String())
	}

	return strings.Join(parts, ", ") + " " + timezone
}

// RefreshTask is the price refresh job as a task for the domain scheduler, run at
// runTimes. A failed run never stops the schedule; the next slot retries.
func RefreshTask(job *Job, runTimes []domain.ClockTime) domain.ScheduledTask {
	return domain.ScheduledTask{
		Name: "price refresh", At: runTimes, Timeout: runTimeout,
		Run: func(ctx context.Context) error {
			report, err := job.Run(ctx)
			if err != nil {
				return err
			}

			slog.InfoContext(ctx, "price refresh report", "refreshed", report.Refreshed, "failed", report.Failed)

			return nil
		},
	}
}
