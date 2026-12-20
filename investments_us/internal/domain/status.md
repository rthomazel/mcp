# Constants

SplitMisdated = "misdated", the price series changes on a different date than the recorded one.
SplitNoMatch = "no_match", no date near the recorded one fits the split ratio.
SplitUnverified = "unverified", there are no prices on one side of the recorded date, so the split cannot be judged.

# Types

## SplitCheck

1. Symbol string
2. Exchange string
3. EffectiveDate Date, the date the ledger records the split on
4. Ratio Decimal, shares after the split over shares before it, empty when there were no shares before
5. Outcome string, one of the split constants
6. MatchedDate *Date, the date the price series changes, set only for a misdated split

A recorded split that the price series does not confirm. A confirmed split is not a SplitCheck. The store judges it, as in 2026-12-20-split-date-check.

## InstrumentStatus

1. InstrumentID int
2. Symbol string
3. Exchange string
4. Prices.LatestDate *Date, nil when the instrument has no stored price
5. PriceIssue string, empty when fresh, otherwise "missing" or "stale"

Price freshness of one held instrument. Stale uses the same threshold as the portfolio: the latest price is the configured number of days or more older than the reference date.

## Status

1. Date Date, the reference date, today in the market timezone
2. Healthy bool
3. Reasons []string, one line for each thing that makes it unhealthy, empty when healthy
4. Instruments []InstrumentStatus, held instruments only, ordered by symbol then exchange
5. Prices.LatestDate *Date, the most recent price date across all instruments, the date the price refresh job snapshots; nil when no prices exist
6. LatestSnapshotDate *Date, the latest price date covered by a completed snapshot run or rebuild; nil when none
7. SnapshotMissing bool, true when Prices.LatestDate has no completed snapshot
8. NeedsAttention []Update, failed or incomplete runs not yet superseded, newest first, limited to defaultListLimit
9. GivenUpEvents []Event, outbox events given up on and not yet expired, newest first, limited to defaultListLimit
10. ExpiredEvents []Event, outbox events not fully handled and expired, including ones given up on earlier, newest first, limited to defaultListLimit
11. Splits []SplitCheck, recorded splits the price series does not confirm, ordered by symbol, exchange and date, for held and sold instruments alike

The health view. The raw updates log stays available through Updates.List. A snapshot missing for a price date that was just fetched is reported as a fact, not hidden: it is expected until the next price refresh run or a rebuild.

# Functions

## Status.Summarize()

1. Add a reason for each instrument with a price issue, naming the symbol, the issue and the latest price date when there is one.
2. if SnapshotMissing, add a reason naming Prices.LatestDate.
3. for each Splits entry that is misdated, add a reason naming the symbol, the recorded date, the date the prices change and the ratio, and saying the ledger needs correcting and snapshots rebuilding.
4. for each Splits entry with no match, add a reason naming the symbol, the recorded date and the ratio.
5. if NeedsAttention is not empty, add a reason with the number of unresolved runs.
6. if GivenUpEvents is not empty, add a reason with the number of events given up on.
7. Set Healthy when there are no reasons.

Pure and deterministic; the store fills the facts and calls it last. ExpiredEvents add no reason: they are listed for visibility and never change the verdict. Neither do unverified splits.
