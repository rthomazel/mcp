package marketdata

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

func day(d int) domain.Date { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }

func bar(d int) domain.PriceBar {
	return domain.PriceBar{Date: day(d), Open: "1", High: "1", Low: "1", Close: "1", AdjustedClose: "1", Volume: 1}
}

type fetchCall struct {
	symbol string
	from   *domain.Date
}

// fakeProvider serves history per symbol, from the date inclusive.
type fakeProvider struct {
	history map[string][]domain.PriceBar
	errs    map[string]error
	calls   []fetchCall
	types   []string // the instrument type of each call
}

func (p *fakeProvider) Name() string { return "fake" }

func (p *fakeProvider) FetchPrices(_ context.Context, instrument domain.Instrument, from *domain.Date) ([]domain.PriceBar, error) {
	symbol := instrument.Symbol
	p.calls = append(p.calls, fetchCall{symbol, from})
	p.types = append(p.types, instrument.InstrumentType)

	if err := p.errs[symbol]; err != nil {
		return nil, err
	}

	history, ok := p.history[symbol]
	if !ok {
		return nil, domain.ErrSymbolNotFound
	}

	bars := []domain.PriceBar{}

	for _, b := range history {
		if from == nil || !b.Date.Before(*from) {
			bars = append(bars, b)
		}
	}

	return bars, nil
}

// fakeStore implements the Store and PriceStore methods the refresher uses.
type fakeStore struct {
	domain.GenericStore

	instruments []domain.Instrument
	prices      map[int]map[time.Time]domain.PriceBar
	registerErr error
	upsertErr   map[int]error
	listErr     error
	latestErr   error
	missingErr  error
	sold        map[int]bool
}

func newFakeStore() *fakeStore {
	return &fakeStore{prices: map[int]map[time.Time]domain.PriceBar{}, upsertErr: map[int]error{}, sold: map[int]bool{}}
}

func (s *fakeStore) add(symbol string, bars ...domain.PriceBar) domain.Instrument {
	instrument := domain.Instrument{ID: len(s.instruments) + 1, Symbol: symbol, Exchange: "NYSE"}
	s.instruments = append(s.instruments, instrument)

	s.prices[instrument.ID] = map[time.Time]domain.PriceBar{}
	for _, b := range bars {
		s.prices[instrument.ID][b.Date] = b
	}

	return instrument
}

func (s *fakeStore) RegisterInstrument(_ context.Context, draft domain.Instrument) (domain.Instrument, error) {
	if s.registerErr != nil {
		return domain.Instrument{}, s.registerErr
	}

	instrument := s.add(draft.Symbol)
	instrument.InstrumentType = draft.InstrumentType
	s.instruments[len(s.instruments)-1] = instrument

	return instrument, nil
}

func (s *fakeStore) ListInstruments(context.Context) ([]domain.Instrument, error) {
	return s.instruments, s.listErr
}

// GetPositions reports every instrument as held unless it is marked sold.
func (s *fakeStore) GetPositions(context.Context, *domain.Date) (domain.PositionsResult, error) {
	if s.listErr != nil {
		return domain.PositionsResult{}, s.listErr
	}

	result := domain.PositionsResult{}

	for _, instrument := range s.instruments {
		if !s.sold[instrument.ID] {
			result.Positions = append(result.Positions, domain.Position{
				InstrumentID: instrument.ID, Symbol: instrument.Symbol, Exchange: instrument.Exchange,
				InstrumentType: instrument.InstrumentType, Quantity: "1",
			})
		}
	}

	return result, nil
}

// fakePrices is the PriceStore over a fakeStore.
type fakePrices struct {
	domain.PriceStore

	s *fakeStore
}

func (s *fakeStore) priceStore() domain.PriceStore { return fakePrices{s: s} }

func (p fakePrices) Upsert(_ context.Context, id int, bars []domain.PriceBar) error {
	if err := p.s.upsertErr[id]; err != nil {
		return err
	}

	for _, b := range bars {
		p.s.prices[id][b.Date] = b
	}

	return nil
}

func (p fakePrices) LatestDate(_ context.Context, id int) (*domain.Date, error) {
	if p.s.latestErr != nil {
		return nil, p.s.latestErr
	}

	var latest *domain.Date

	for d := range p.s.prices[id] {
		if latest == nil || d.After(*latest) {
			latest = &d
		}
	}

	return latest, nil
}

func (p fakePrices) MissingDates(_ context.Context, id int) ([]domain.Date, error) {
	if p.s.missingErr != nil {
		return nil, p.s.missingErr
	}

	var first, last *domain.Date

	for d := range p.s.prices[id] {
		if first == nil || d.Before(*first) {
			first = &d
		}

		if last == nil || d.After(*last) {
			last = &d
		}
	}

	missing := []domain.Date{}

	if first == nil {
		return missing, nil
	}

	for d := first.AddDate(0, 0, 1); d.Before(*last); d = d.AddDate(0, 0, 1) {
		if _, ok := p.s.prices[id][d]; !ok {
			missing = append(missing, d)
		}
	}

	return missing, nil
}

func newRefresher(store *fakeStore, provider domain.PriceProvider) *PriceRefresher {
	return NewPriceRefresher(store, store.priceStore(), provider)
}

func draft(symbol string) domain.Instrument {
	return domain.Instrument{Symbol: symbol, Exchange: "nyse", Name: symbol + " fund", Currency: "usd", InstrumentType: "etf"}
}

func TestRegisterInstrumentBackfillsFullHistory(t *testing.T) {
	provider := &fakeProvider{history: map[string][]domain.PriceBar{"VOO": {bar(10), bar(11), bar(12)}}}
	store := newFakeStore()

	instrument, err := newRefresher(store, provider).RegisterInstrument(context.Background(), draft(" voo "))
	require.NoError(t, err)

	assert.Equal(t, "VOO", instrument.Symbol)
	assert.Equal(t, []fetchCall{{"VOO", nil}}, provider.calls, "full history by normalized symbol")
	assert.Len(t, store.prices[instrument.ID], 3)
}

func TestRegisterInstrumentRejections(t *testing.T) {
	ctx := context.Background()

	t.Run("invalid draft never reaches the provider", func(t *testing.T) {
		provider := &fakeProvider{}
		bad := draft("VOO")
		bad.Currency = "BRL"

		_, err := newRefresher(newFakeStore(), provider).RegisterInstrument(ctx, bad)
		assert.ErrorIs(t, err, domain.ErrInvalidInput)
		assert.Empty(t, provider.calls)
	})

	t.Run("unknown symbol registers nothing", func(t *testing.T) {
		store := newFakeStore()

		_, err := newRefresher(store, &fakeProvider{}).RegisterInstrument(ctx, draft("NOPE"))
		assert.ErrorIs(t, err, domain.ErrInvalidInput)
		assert.ErrorIs(t, err, domain.ErrSymbolNotFound)
		assert.Empty(t, store.instruments)
	})

	t.Run("provider failure registers nothing", func(t *testing.T) {
		store := newFakeStore()
		provider := &fakeProvider{errs: map[string]error{"VOO": domain.ErrRateLimited}}

		_, err := newRefresher(store, provider).RegisterInstrument(ctx, draft("VOO"))
		assert.ErrorIs(t, err, domain.ErrRateLimited)
		assert.NotErrorIs(t, err, domain.ErrInvalidInput)
		assert.Empty(t, store.instruments)
	})

	t.Run("store error is returned unchanged", func(t *testing.T) {
		store := newFakeStore()
		store.registerErr = domain.ErrInstrumentExists
		provider := &fakeProvider{history: map[string][]domain.PriceBar{"VOO": {bar(12)}}}

		_, err := newRefresher(store, provider).RegisterInstrument(ctx, draft("VOO"))
		assert.Equal(t, domain.ErrInstrumentExists, err)
	})
}

func TestRegisterInstrumentBackfillFailureKeepsInstrument(t *testing.T) {
	store := newFakeStore()
	store.upsertErr[1] = errors.New("disk full")
	provider := &fakeProvider{history: map[string][]domain.PriceBar{"VOO": {bar(11), bar(12)}}}
	refresher := newRefresher(store, provider)

	instrument, err := refresher.RegisterInstrument(context.Background(), draft("VOO"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "backfill failed")
	assert.Equal(t, "VOO", instrument.Symbol, "the registered instrument is returned with the error")
	require.Len(t, store.instruments, 1)

	// The next refresh finds no prices and fetches the full history.
	delete(store.upsertErr, 1)
	provider.calls = nil

	result := refresher.RefreshInstrument(context.Background(), instrument, nil)
	require.NoError(t, result.Err)
	assert.Nil(t, result.From)
	assert.Equal(t, 2, result.Bars)
	assert.Equal(t, []fetchCall{{"VOO", nil}}, provider.calls)
}

func TestRefreshInstrumentStartsAtLatestStoredDateInclusive(t *testing.T) {
	store := newFakeStore()
	instrument := store.add("VOO", bar(10), bar(11))

	revised := bar(11)
	revised.Volume = 999

	provider := &fakeProvider{history: map[string][]domain.PriceBar{"VOO": {bar(10), revised, bar(12), bar(13)}}}

	result := newRefresher(store, provider).RefreshInstrument(context.Background(), instrument, nil)
	require.NoError(t, result.Err)

	require.NotNil(t, result.From)
	assert.Equal(t, day(11), *result.From)
	assert.Equal(t, 3, result.Bars, "the latest stored day is fetched again")
	assert.EqualValues(t, 999, store.prices[instrument.ID][day(11)].Volume, "and replaced")
	assert.Len(t, store.prices[instrument.ID], 4)
	assert.Equal(t, instrument, result.Instrument)
}

func TestRefreshInstrumentFailuresNameTheSymbol(t *testing.T) {
	ctx := context.Background()

	t.Run("reading", func(t *testing.T) {
		store := newFakeStore()
		instrument := store.add("VOO")
		store.latestErr = errors.New("db down")

		result := newRefresher(store, &fakeProvider{}).RefreshInstrument(ctx, instrument, nil)
		require.Error(t, result.Err)
		assert.Contains(t, result.Err.Error(), "VOO")
		assert.Zero(t, result.Bars)
	})

	t.Run("fetching", func(t *testing.T) {
		store := newFakeStore()
		instrument := store.add("VOO")
		provider := &fakeProvider{errs: map[string]error{"VOO": domain.ErrRateLimited}}

		result := newRefresher(store, provider).RefreshInstrument(ctx, instrument, nil)
		assert.ErrorIs(t, result.Err, domain.ErrRateLimited)
		assert.Contains(t, result.Err.Error(), "VOO")
	})

	t.Run("storing", func(t *testing.T) {
		store := newFakeStore()
		instrument := store.add("VOO")
		store.upsertErr[instrument.ID] = errors.New("disk full")
		provider := &fakeProvider{history: map[string][]domain.PriceBar{"VOO": {bar(12)}}}

		result := newRefresher(store, provider).RefreshInstrument(ctx, instrument, nil)
		require.Error(t, result.Err)
		assert.Zero(t, result.Bars)
	})
}

func TestRefreshAll(t *testing.T) {
	ctx := context.Background()

	t.Run("one failure does not stop the others", func(t *testing.T) {
		store := newFakeStore()
		store.add("AAA")
		store.add("BBB")
		store.add("CCC")

		provider := &fakeProvider{
			history: map[string][]domain.PriceBar{"AAA": {bar(12)}, "CCC": {bar(12)}},
			errs:    map[string]error{"BBB": errors.New("boom")},
		}

		results, err := newRefresher(store, provider).RefreshAll(ctx, nil)
		require.NoError(t, err)
		require.Len(t, results, 3)
		assert.NoError(t, results[0].Err)
		assert.Error(t, results[1].Err)
		assert.NoError(t, results[2].Err)
		assert.Equal(t, 1, results[2].Bars)
	})

	t.Run("rate limiting stops and marks the rest", func(t *testing.T) {
		store := newFakeStore()
		store.add("AAA")
		store.add("BBB")
		store.add("CCC")

		provider := &fakeProvider{
			history: map[string][]domain.PriceBar{"AAA": {bar(12)}},
			errs:    map[string]error{"BBB": domain.ErrRateLimited},
		}

		results, err := newRefresher(store, provider).RefreshAll(ctx, nil)
		require.NoError(t, err)
		require.Len(t, results, 3)
		assert.NoError(t, results[0].Err)
		assert.ErrorIs(t, results[1].Err, domain.ErrRateLimited)
		assert.Equal(t, domain.ErrRateLimited, results[2].Err)
		assert.Equal(t, "CCC", results[2].Instrument.Symbol)
		assert.Len(t, provider.calls, 2, "CCC was never requested")
	})

	t.Run("listing failure", func(t *testing.T) {
		store := newFakeStore()
		store.listErr = errors.New("db down")

		results, err := newRefresher(store, &fakeProvider{}).RefreshAll(ctx, nil)
		require.Error(t, err)
		assert.Nil(t, results)
	})

	t.Run("cancelled context stops the run", func(t *testing.T) {
		store := newFakeStore()
		store.add("AAA")

		cancelled, cancel := context.WithCancel(ctx)
		cancel()

		results, err := newRefresher(store, &fakeProvider{}).RefreshAll(cancelled, nil)
		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, results)
	})

	t.Run("no instruments", func(t *testing.T) {
		results, err := newRefresher(newFakeStore(), &fakeProvider{}).RefreshAll(ctx, nil)
		require.NoError(t, err)
		assert.Empty(t, results)
	})
}

func TestRefreshAllSkipsSoldInstruments(t *testing.T) {
	store := newFakeStore()
	store.add("VTI", bar(2))
	sold := store.add("BND", bar(2))
	store.sold[sold.ID] = true
	provider := &fakeProvider{history: map[string][]domain.PriceBar{"VTI": {bar(2)}, "BND": {bar(2)}}}

	results, err := newRefresher(store, provider).RefreshAll(context.Background(), nil)

	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "VTI", results[0].Instrument.Symbol)
	assert.Equal(t, []fetchCall{{"VTI", new(day(2))}}, provider.calls, "a sold instrument costs no provider request")
}

func TestRefreshInstrumentFromEarlierDateRefetchesHistory(t *testing.T) {
	store := newFakeStore()
	instrument := store.add("VTI", bar(2), bar(5))
	provider := &fakeProvider{history: map[string][]domain.PriceBar{"VTI": {bar(1), bar(2), bar(3), bar(5), bar(6)}}}

	result := newRefresher(store, provider).RefreshInstrument(context.Background(), instrument, new(day(1)))

	require.NoError(t, result.Err)
	assert.Equal(t, day(1), *result.From)
	assert.Equal(t, 5, result.Bars)
	assert.Contains(t, store.prices[instrument.ID], day(3), "the gap is filled")
}

func TestRefreshInstrumentFromLaterDateNeverOpensAGap(t *testing.T) {
	store := newFakeStore()
	instrument := store.add("VTI", bar(2))
	provider := &fakeProvider{history: map[string][]domain.PriceBar{"VTI": {bar(2), bar(3)}}}

	result := newRefresher(store, provider).RefreshInstrument(context.Background(), instrument, new(day(10)))

	require.NoError(t, result.Err)
	assert.Equal(t, day(2), *result.From, "the start is clamped to the latest stored date")
}

var testRunTimes = []domain.ClockTime{{Hour: 6}, {Hour: 20, Minute: 30}}

func TestRunTimesDescription(t *testing.T) {
	assert.Equal(t, "06:00, 20:30 America/New_York", RunTimesDescription([]domain.ClockTime{{Hour: 6}, {Hour: 20, Minute: 30}}, "America/New_York"))
}

func TestRefreshTaskRunsTheJob(t *testing.T) {
	fake := &jobStore{instruments: twoInstruments(), latest: new(day(2)), snapshot: domain.SnapshotResult{Date: day(2), Complete: true}}
	task := RefreshTask(newJob(fake, &jobProvider{}), testRunTimes)

	assert.Equal(t, testRunTimes, task.At)
	assert.Equal(t, runTimeout, task.Timeout)
	require.NoError(t, task.Run(context.Background()))
	assert.Equal(t, []domain.Date{day(2)}, fake.snapshotted)
}

func TestRefreshTaskReturnsTheJobError(t *testing.T) {
	store := &jobStore{instruments: twoInstruments(), recordErr: errors.New("db down")}

	assert.Error(t, RefreshTask(newJob(store, &jobProvider{}), testRunTimes).Run(context.Background()))
	assert.Empty(t, store.snapshotted)
}

func TestRefreshAllPassesTheInstrumentTypeToTheProvider(t *testing.T) {
	store := newFakeStore()
	store.add("VTI", bar(2))
	store.add("BTCUSD", bar(2))
	store.instruments[0].InstrumentType = domain.InstrumentETF
	store.instruments[1].InstrumentType = domain.InstrumentCrypto
	provider := &fakeProvider{history: map[string][]domain.PriceBar{"VTI": {bar(2)}, "BTCUSD": {bar(2)}}}

	_, err := newRefresher(store, provider).RefreshAll(context.Background(), nil)

	require.NoError(t, err)
	assert.Equal(t, []string{domain.InstrumentETF, domain.InstrumentCrypto}, provider.types)
}

func TestRegisterInstrumentFetchesCryptoHistoryByType(t *testing.T) {
	store := newFakeStore()
	provider := &fakeProvider{history: map[string][]domain.PriceBar{"BTCUSD": {bar(2)}}}

	_, err := newRefresher(store, provider).RegisterInstrument(context.Background(), domain.Instrument{
		Symbol: "BTCUSD", Exchange: domain.ExchangeCrypto, Name: "Bitcoin", Currency: "USD", InstrumentType: domain.InstrumentCrypto,
	})

	require.NoError(t, err)
	assert.Equal(t, []string{domain.InstrumentCrypto}, provider.types)
}

func closing(d int, price string) domain.PriceBar {
	b := bar(d)
	b.Close, b.AdjustedClose = domain.Decimal(price), domain.Decimal(price)

	return b
}

// cryptoWithGap is a crypto instrument stored for days 1, 2 and 6, so days 3 to 5 are missing.
func cryptoWithGap(store *fakeStore) domain.Instrument {
	instrument := store.add("BNBUSD", closing(1, "10"), closing(2, "10"), closing(6, "10"))
	instrument.InstrumentType = domain.InstrumentCrypto

	return instrument
}

func TestRefreshInstrumentFillsCryptoGaps(t *testing.T) {
	store := newFakeStore()
	instrument := cryptoWithGap(store)
	primary := &fakeProvider{history: map[string][]domain.PriceBar{"BNBUSD": {closing(6, "11")}}}
	filler := &fakeProvider{history: map[string][]domain.PriceBar{
		"BNBUSD": {closing(2, "99"), closing(3, "20"), closing(4, "20"), closing(6, "99"), closing(7, "99")},
	}}

	result := newRefresher(store, primary).WithGapFiller(filler).RefreshInstrument(t.Context(), instrument, nil)
	require.NoError(t, result.Err)
	assert.Equal(t, 1, result.Bars, "the result counts the primary's bars")

	require.Equal(t, []fetchCall{{"BNBUSD", &[]domain.Date{day(3)}[0]}}, filler.calls, "asks from the first missing day")
	assert.Equal(t, domain.Decimal("20"), store.prices[instrument.ID][day(3)].Close)
	assert.Equal(t, domain.Decimal("20"), store.prices[instrument.ID][day(4)].Close)
	assert.Equal(t, domain.Decimal("10"), store.prices[instrument.ID][day(2)].Close, "a stored day is not replaced")
	assert.Equal(t, domain.Decimal("11"), store.prices[instrument.ID][day(6)].Close, "the primary's day stands")
	assert.NotContains(t, store.prices[instrument.ID], day(5), "the filler had no price for it")
	assert.NotContains(t, store.prices[instrument.ID], day(7), "days after the latest stored are not gaps")
}

func TestRefreshInstrumentGapFillerNeverFailsTheRefresh(t *testing.T) {
	for name, filler := range map[string]*fakeProvider{
		"unlisted":     {errs: map[string]error{"BNBUSD": domain.ErrSymbolNotFound}},
		"rate limited": {errs: map[string]error{"BNBUSD": domain.ErrRateLimited}},
	} {
		store := newFakeStore()
		instrument := cryptoWithGap(store)
		primary := &fakeProvider{history: map[string][]domain.PriceBar{"BNBUSD": {closing(6, "11")}}}

		result := newRefresher(store, primary).WithGapFiller(filler).RefreshInstrument(t.Context(), instrument, nil)
		require.NoError(t, result.Err, name)
		assert.Len(t, store.prices[instrument.ID], 3, name)
	}

	store := newFakeStore()
	instrument := cryptoWithGap(store)
	store.missingErr = errors.New("db down")
	filler := &fakeProvider{}
	primary := &fakeProvider{history: map[string][]domain.PriceBar{"BNBUSD": {closing(6, "11")}}}

	result := newRefresher(store, primary).WithGapFiller(filler).RefreshInstrument(t.Context(), instrument, nil)
	require.NoError(t, result.Err)
	assert.Empty(t, filler.calls, "no filler request when the gaps are unknown")
}

func TestRefreshInstrumentGapFillOnlyForCryptoWithAFiller(t *testing.T) {
	store := newFakeStore()
	equity := store.add("VOO", bar(1), bar(2), bar(6))
	primary := &fakeProvider{history: map[string][]domain.PriceBar{"VOO": {bar(6)}, "BNBUSD": {closing(6, "11")}}}
	filler := &fakeProvider{history: map[string][]domain.PriceBar{"VOO": {bar(3)}}}

	result := newRefresher(store, primary).WithGapFiller(filler).RefreshInstrument(t.Context(), equity, nil)
	require.NoError(t, result.Err)
	assert.Empty(t, filler.calls, "equity gaps are market closures")

	crypto := cryptoWithGap(newFakeStore())
	result = newRefresher(store, primary).RefreshInstrument(t.Context(), crypto, nil)
	assert.NoError(t, result.Err, "no filler set")
}

func TestRegisterInstrumentFillsCryptoGaps(t *testing.T) {
	store := newFakeStore()
	primary := &fakeProvider{history: map[string][]domain.PriceBar{"BNBUSD": {closing(1, "10"), closing(4, "10")}}}
	filler := &fakeProvider{history: map[string][]domain.PriceBar{"BNBUSD": {closing(2, "20"), closing(3, "20")}}}

	instrument, err := newRefresher(store, primary).WithGapFiller(filler).RegisterInstrument(t.Context(), domain.Instrument{
		Symbol: "BNBUSD", Exchange: "crypto", Name: "BNB", Currency: "usd", InstrumentType: domain.InstrumentCrypto,
	})
	require.NoError(t, err)

	assert.Equal(t, []fetchCall{{"BNBUSD", &[]domain.Date{day(2)}[0]}}, filler.calls)
	assert.Equal(t, domain.Decimal("20"), store.prices[instrument.ID][day(2)].Close)
	assert.Equal(t, domain.Decimal("20"), store.prices[instrument.ID][day(3)].Close)
	assert.Len(t, store.prices[instrument.ID], 4)
}
