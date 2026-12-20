# Constants

heldFreshnessSQL = for each active position as of today (positionsSQL with no date), join instruments for symbol and exchange and take the maximum prices date and the days between today and it, null when it has none, ordered by symbol then exchange.
latestCompletedSnapshotSQL = select the maximum distinct prices date for which a completed snapshots run has date_from and date_to equal to it, or a completed snapshot_rebuild run has a range containing it; null when none.
attentionSQL = select every updates column for rows with status failed or incomplete that no later run supersedes, newest first by started_at then id, limited. A snapshots row is superseded when completedDateSQL is true for its date; a prices row when a later started prices run completed; a snapshot_rebuild row when a later started snapshot_rebuild run completed over a range containing its range.
splitMatchTolerance = "0.10", the allowed distance of a price step times the split ratio from one.
splitMatchWindow = 5, the price dates either side of the effective date that are searched.
splitCheckSQL = for every SPLIT ledger entry, take the ratio as the running quantity after it over the running quantity before it, ordered by effective date, execution time and id, and null when nothing was held. Rank each such instrument's prices by date. The step of a price date is the adjusted close over the close of the previous price date divided by the same on that date: the provider restates earlier adjusted closes by the split factor, so on the day a split takes effect the step is the inverse of the ratio whatever the close did. Anchor the split at the first price date on or after its effective date, and take the date within the window whose step times the ratio is closest to one and within the tolerance, the earliest on a tie. The outcome is unverified when the ratio is null or there is no price on or after the effective date or none before it, no_match when no date matched, confirmed when the matched date is the anchor, otherwise misdated. Return every split, or only the ones that are not confirmed unless the caller wants them all, restricted to one instrument when asked, with its instrument id, symbol, exchange, effective date, the ratio rounded to six decimals, the outcome and, for a misdated one, the matched date, ordered by symbol, exchange and date.

The given-up and expired event queries, givenUpEventsSQL and expiredEventsSQL, are defined with the event queries in event.go.

# Functions

## Store.GetStatus(ctx Context) (domain.Status, error)

1. Derive today in Store.marketLocation.
2. Select the held instruments with their latest price date via heldFreshnessSQL.
3. Mark each instrument "missing" when it has no price date, or "stale" when its price is Store.stalePriceDays or more older than today.
4. Read the latest price date across all instruments with latestSessionDateSQL.
5. Read the latest completed snapshot date via latestCompletedSnapshotSQL.
6. if there is a latest price date, set SnapshotMissing when completedDateSQL is false for it.
7. Select the attention rows via attentionSQL.
8. Select the given-up events via givenUpEventsSQL and the expired events via expiredEventsSQL, with the store's clock as now.
9. Select the splits that need attention via splitCheckSQL with the tolerance and the window.
10. Build the Status and call Status.Summarize.
11. Return it.

#### Errors

- **2.** if the query fails, return the wrapped error.

---

- **4.** if the query fails, return the wrapped error.

---

- **5.** if the query fails, return the wrapped error.

---

- **6.** if the query fails, return the wrapped error.

---

- **7.** if the query fails, return the wrapped error.

---

- **8.** if either query fails, return the wrapped error.

---

- **9.** if the query fails, return the wrapped error.

Only held instruments are checked for prices, matching the refresh, which stops refreshing a sold instrument; a sold instrument's old prices are not a fault.
The five-day threshold already tolerates mutual funds, which publish a day later and so show a latest price a day behind.
A null error message, reason, provider or date in the attention rows becomes the empty value or nil, as in Updates.List.
Given-up events are told apart from expired ones by the event's ExpiredAt, not by when it was given up on; an event is given up on within hours of being recorded, so the two agree in practice. A given-up event therefore needs attention until its ExpiredAt and then moves, unchanged, to the expired list.
All reads are independent selects on one handle; no transaction, since each is a point-in-time fact and a concurrent run changing between them only makes the next call correct.
Splits are checked for every instrument in the ledger, sold ones included, because a closed position's history feeds the value series and the all-time high.
