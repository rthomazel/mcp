# Constants

The price refresh run times, 06:00 and 20:30 by default, are the server configuration's and passed in, in the market timezone, which is also the server configuration's, shared with the monitors and with today's date; it defaults to America/New_York. 06:00 picks up mutual funds, 20:30 follows the equity close and corrections.
runTimeout = 30 minutes, the deadline for one price refresh run.

# Types

## PriceRefresher

1. store domain.GenericStore, for registering instruments and reading positions
2. prices domain.PriceStore
3. provider domain.PriceProvider
4. filler domain.PriceProvider, nil unless set with WithGapFiller

Orchestrates the provider and the store. It holds no state of its own.

## RefreshResult

1. Instrument domain.Instrument
2. From *domain.Date, the date the fetch started from, nil for a full history
3. Bars int, the number of bars stored
4. Err error, nil on success

# Functions

## NewPriceRefresher(store domain.GenericStore, prices domain.PriceStore, provider domain.PriceProvider) *PriceRefresher

Build a PriceRefresher over the stores and the provider.

## PriceRefresher.WithGapFiller(filler domain.PriceProvider) \*PriceRefresher

Set the provider that fills the days a crypto instrument has no price for, and return the refresher. Nothing is filled without it.

## PriceRefresher.fillGaps(ctx Context, instrument domain.Instrument)

1. Do nothing without a filler or for an instrument that is not crypto.
2. Read the missing days through prices.MissingDates: the days with no price from the first holding or price through the latest price.
3. Fetch from the first missing day through filler.FetchPrices.
4. Keep only the bars of missing days and store them through prices.Upsert, so no stored price is replaced.
5. Log a warning naming the instrument, the provider and the dates that were filled, and another for the days that remain missing.

#### Errors

- **2, 3, 4.** log a warning and return: a gap that cannot be filled stays and the next refresh tries again. The caller never sees the error.

Called after RegisterInstrument stores the history and after RefreshInstrument stores the bars, so the gaps of the whole series are repaired, not only those since the latest bar, and the days between the first holding and the provider's first bar are filled.

## PriceRefresher.RegisterInstrument(ctx Context, draft domain.Instrument) (domain.Instrument, error)

1. Normalize and validate draft.
2. Fetch the full available history through provider.FetchPrices for draft with a nil from.
3. Register the instrument through store.RegisterInstrument.
4. Store the bars through prices.Upsert.
5. Fill the gaps of the stored history through fillGaps.
6. Return the instrument.

#### Errors

- **1.** if validation fails, return the domain.ErrInvalidInput error.

---

- **2.** if the provider does not cover the symbol, return domain.ErrInvalidInput wrapping domain.ErrSymbolNotFound and naming the symbol; nothing is registered.
- **2.1.** if the fetch fails otherwise, including rate limiting, return the wrapped error; nothing is registered.

---

- **3.** if registering fails, return the store's error unchanged, for example domain.ErrInstrumentExists.

---

- **4.** if storing fails, return the registered instrument together with an error naming the failed backfill. The instrument stays registered and the next refresh fetches its full history.

The history is fetched before registering so a mistyped symbol never creates an instrument that can never be priced. The provider needs only the symbol and type from the draft, so no instrument identity is needed for the fetch. A duplicate symbol and exchange costs one wasted provider request, which is acceptable.
Only the first two steps depend on the provider; the stage 6 registration capability calls this method.

## PriceRefresher.RefreshInstrument(ctx Context, instrument domain.Instrument, from *domain.Date) RefreshResult

1. Read the latest stored price date through store.Prices.LatestDate.
2. Choose the start: the earlier of from and the latest stored date, or the latest stored date when from is nil, or the full history when the instrument has no prices. Fetch bars through provider.FetchPrices for the instrument from that date inclusive.
3. Store them through prices.Upsert.
4. Fill the gaps of the stored series through fillGaps.
5. Return the result with the starting date and the number of bars the provider returned; filled days are not counted.

#### Errors

- **1.** if reading fails, return a result whose Err wraps the error and names the symbol.

---

- **2.** if fetching fails, return a result whose Err wraps the error and names the symbol, with zero bars.

---

- **3.** if storing fails, return a result whose Err wraps the error and names the symbol, with zero bars.

The fetch starts at the latest stored date, not the day after, because the provider revises a day's figures after first publishing it; the upsert replaces the stored record. An instrument with no prices therefore gets its full history, which is also how a failed backfill heals.
By default a refresh does not reach back past the latest stored date. A caller passes from to re-fetch older history, which is how older prices are deliberately corrected; the start is never later than the latest stored date, so a gap can never open. Snapshots already written are not recalculated by a correction; the caller rebuilds them.

## PriceRefresher.RefreshAll(ctx Context, from *domain.Date) ([]RefreshResult, error)

1. Read the held instruments through store.GetPositions with no date, one instrument per position carrying its id, symbol, exchange and type, ordered as returned.
2. For each instrument in order, run RefreshInstrument with from and collect its result.
3. Return the results and nil.

#### Errors

- **1.** if reading the positions fails, return nil and the wrapped error.

---

- **2.** if a result's error is domain.ErrRateLimited, stop and add a result with that error for every remaining instrument, so the caller sees which were not refreshed.
- **2.1.** if ctx is cancelled, stop and return the results so far with the context error.

Only instruments with a positive quantity are refreshed; a sold instrument costs no provider request and its prices stop where they were. RefreshInstrument itself ignores holdings, so a caller can still refresh any named instrument. An instrument that becomes held again catches up on the next refresh, because that fetches from its latest stored date through today.
One instrument failing for any other reason does not stop the others; the caller inspects each result. Recording the outcome in the updates log belongs to the snapshot stage.

## RunTimesDescription(runTimes []domain.ClockTime, timezone string) string

Render the run times for the startup log, for example the times as HH:MM followed by the market timezone name.

## RefreshTask(job *Job, runTimes []domain.ClockTime) domain.ScheduledTask

Return the task named price refresh, run at the given runTimes with runTimeout, whose run executes the job and logs its report, refreshed and failed counts, at info level, or returns its error.

Scheduling itself is domain.Scheduler's. A failed run never stops the schedule; the next slot retries. The job is the only caller, so runs do not overlap; the store lock also guards against an agent rebuild running at the same time. There is no run at startup: a restart does not spend provider requests, and the next slot is at most about fourteen hours away.
