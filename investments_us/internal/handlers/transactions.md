# Functions

## Handler.HandleAddTransaction(ctx Context, req CallToolRequest) (*CallToolResult, error)

Tool add_transaction. Appends one ledger entry through store.RecordTransaction. There is no tool to change or delete one.

Description shown to the agent: Append one ledger entry for a registered instrument. Signs are enforced per event type, and only BUY and SELL may carry a fee: BUY has positive quantity_change and negative cash_amount, SELL negative quantity and positive cash, DIVIDEND zero quantity and positive cash, TAX zero quantity and non-zero cash (negative for a withholding, positive for a reversal), SPLIT a nonzero quantity and no cash, ADJUSTMENT a nonzero quantity with optional cash. Holdings are long-only: an entry that would make ownership negative at any point in the timeline, backdated ones included, fails and writes nothing, and the error names the instrument, date and running quantity. Entries cannot be edited or deleted. Returns the stored entry. A buy or other entry that adds quantity to an instrument that was not held also fetches that instrument's prices from its latest stored date through today, so a new or re-opened position is valued right away; the result reports how many bars were stored, or the error text when that fetch failed, in which case the entry is still recorded and refresh_prices retries. When the entry changes history that snapshots already cover, the result includes rebuild_from, the date to pass to rebuild_snapshots; recording never rebuilds on its own. A crypto entry's cash_amount counts toward its cost basis but never moves the cash balance, since crypto is bought outside the portfolio's cash.

- cash_amount string, optional decimal, signed per the event type, zero when absent
- effective_date string, required YYYY-MM-DD, the date the event economically applies to; after-hours events carry the next session's date; crypto carries the UTC date of execution
- event_type string, required, one of BUY, SELL, DIVIDEND, TAX, SPLIT, ADJUSTMENT
- exchange string, optional when the symbol is unique
- executed_at string, required RFC 3339
- fee string, optional non-negative decimal, BUY and SELL only; the part of cash_amount that was a trade fee, never in addition to it, zero when absent
- notes string, optional
- quantity_change string, required decimal, signed per the event type, zero for DIVIDEND and TAX
- symbol string, required

1. Read and parse the parameters.
2. Resolve the instrument.
3. if quantity_change is positive, read through store.GetPositions whether the instrument is held, with no date.
4. Record the draft through store.RecordTransaction.
5. if step 3 found the instrument not held, run refresher.RefreshInstrument for it with no from date, on a long-timeout context.
6. Return the transaction, the refresh outcome when step 5 ran and, when set, rebuild_from with a note that snapshots from that date are stale until rebuild_snapshots runs.

#### Errors

- **1.** return the failure result for ErrInvalidInput.

---

- **2.** return the failure result.

---

- **3.** if reading fails, return the failure result before anything is written.

---

- **4.** return the failure result; a negative balance names the instrument, the date and the quantity.

---

- **5.** if the fetch fails, log at warn level and report the error text in the result; the recorded entry stands and the tool call still succeeds.

Recording never rebuilds snapshots; telling the agent when a rebuild is needed is the whole job of rebuild_from.

## Handler.HandleListTransactions(ctx Context, req CallToolRequest) (*CallToolResult, error)

Tool list_transactions. Lists ledger entries, newest first by ledger order.

Description shown to the agent: List ledger entries newest first by ledger order, optionally for one instrument, one event type such as DIVIDEND, and an inclusive effective-date range. Returns each entry with its symbol and exchange. A SPLIT entry also carries a price_check: whether the price series changes on its effective date (confirmed), on another date (misdated, with matched_date), or not at a size that fits its ratio (no_match), or cannot be judged yet because prices are missing on one side of the date (unverified).

- exchange string, optional
- event_type string, optional, one of BUY, SELL, DIVIDEND, TAX, SPLIT, ADJUSTMENT
- from string, optional YYYY-MM-DD, inclusive effective date
- limit int, optional, default 100, maximum 500
- symbol string, optional, filters to one instrument
- to string, optional YYYY-MM-DD, inclusive effective date

1. Parse the parameters and resolve the optional instrument.
2. List through store.ListTransactions.
3. Return the entries with the symbol and exchange of each.

#### Errors

- **1.** return the failure result.

---

- **2.** return the failure result.
