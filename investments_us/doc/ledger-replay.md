# Rebuilding the ledger from broker statements

How the ledger was rebuilt, in place, from detailed broker activity statements
while keeping the end state identical. Written as a reusable recipe. It
contains no real data.

## Why

The ledger had been built from summary data. Today's positions and cash were
right, but history was approximate: missing closed positions, no dividends or
withholding tax, no fees or interest, and a ticker that changed legal identity
was a single undifferentiated instrument. The goal was the same end state with
accurate history, so value-over-time and performance views become trustworthy.

The rule that made this safe: the rebuild is judged against the current state.
Final positions and the final cash balance must match exactly. History is
allowed to change, the present is not.

## Prerequisites shipped first

Two releases removed the places where history could not be expressed:

- Instrument identity (0.11.0): an instrument keeps one id, while dated legal
  identities (name, identifiers) hang off it. This covers a fund that merges
  into a successor under the same ticker, without a second instrument and
  without cluttering instrument listings. Identity history is read through its
  own tools.
- Cash adjustments and tax reversals (0.12.0): a signed `ADJUSTMENT` cash kind
  and TAX transactions that may be either sign. Statements contain refunds and
  reversals, and a ledger that rejects them cannot reproduce them.

Both were deployed and verified (table fingerprints identical before and
after) before any history was touched.

## Source data

The broker's Activity Statement CSV export, one file per year. Each file holds
many sections with differing column layouts. The parser keys on the section
name and the row discriminator, never on column position alone.

Rows used: trades, dividends, withholding tax, corporate actions, deposits and
withdrawals, forex legs, fees, interest, transaction fees.

## Mapping rules

| Statement row | Ledger entry |
| --- | --- |
| Stock or ETF trade | BUY or SELL. The cash amount already includes the fee. |
| Dividend | DIVIDEND |
| Withholding tax, transaction fee | TAX on the symbol, negative when paid, positive when reversed |
| Split | SPLIT carrying the net quantity change |
| Acquisition for cash | SELL |
| Identity-only merger | no event, the identity record covers it |
| Corrected corporate action pair (original plus reversal) | dropped |
| Forex leg in the account currency | DEPOSIT or WITHDRAWAL cash entry |
| Account fee, interest | FEE, INTEREST cash entries |
| Positive fee refund | ADJUSTMENT cash entry |

Crypto is out of scope: crypto trades never touch cash in this ledger, and the
replay leaves crypto transactions, prices and snapshots untouched.

Opening balance is zero at the first statement date, so cash is derived
entirely from entries and trades.

## Process

1. Parse and cross-check cash. Before generating anything, replay the
   statements in a script and check the running cash against each statement's
   ending cash. Year-end values can differ slightly because a statement may
   include corrections dated in an earlier year. The final balance must match
   exactly.
2. Generate one SQL file. Deterministic, idempotent for instrument creation
   (insert where not exists), wrapped in a transaction.
3. Rehearse on a scratch database. A throwaway PostgreSQL cluster restored
   from a backup of the live database, with the server's migrations applied.
   Run the script, then compare.
4. Register instruments for closed positions through the server's own
   `add_instrument` so they get price history from the provider. Trades for
   those names are then replayed like any other.
5. Back up the live database immediately before the run. Verify the dump
   (checksum, restore listing).
6. Run the live script as a single transaction (see below).
7. Rebuild snapshots for the whole range, then verify.

## The live script

One transaction, in this order:

1. Guards: abort unless the schema version and the identity data are what the
   script expects.
2. Delete non-crypto snapshots, all cash snapshots, all cash entries and all
   non-crypto transactions.
3. Insert the generated rows.
4. Assert, and abort the transaction on any mismatch:
   - cash balance equals the expected value
   - each held position equals its expected quantity
   - the crypto transactions fingerprint is unchanged
   - the running cash balance is never negative
5. Commit.

Assertions inside the transaction are the important part. A wrong rebuild
rolls back and leaves the original ledger untouched; there is no state where
the data is half replaced.

## Verification

- Positions: every held position matches the pre-run value. Closed names net
  to zero.
- Cash: exact match to the cent and beyond, with no integrity errors.
- Crypto: transaction fingerprint (an md5 over the ordered row text) identical
  before and after. Compare prices and snapshots the same way when scoped
  deletes might have touched them.
- Status: healthy, no price gaps for held instruments.
- The server reports cash only from the opening balance date onward, and
  excludes crypto from cash, so verification queries must apply the same two
  rules or they will disagree with the server.

## Gotchas

- golang-migrate only applies migrations numbered above the database's current
  version. Draft migrations written earlier have to be renumbered above it.
- Statement descriptions are not uniform: a symbol can be followed by a space
  before the parenthesis. Test the symbol regex on every description form.
- Check constraints encode sign rules. Widen them in a release first, rather
  than working around them in the script.
- Parallel `add_instrument` calls behind a proxy can fail in bursts, especially
  if the stack restarts. Register in small batches and verify by SQL which
  instruments exist before retrying.
- Keep the importer, statements and generated SQL out of the repository. They
  are the user's financial data. Only the method belongs here.
- A corporate action's effective date is the ex-date, not the statement date.
  The broker reports it the evening before (a Friday evening for a Monday
  ex-date), and the importer used that report date, so each split took effect
  a trading day early. See the correction below.

## Correction: split effective dates

Found after the rebuild. Every SPLIT entry carried the broker report date as its
effective date. Between that date and the real ex-date the ledger held the
post-split quantity while prices were still pre-split, so the snapshots
overvalued the position by the split factor. For the latest split that made a
one-day spike in the stocks value, which the portfolio monitors judge, and it
also fed the ATH and recovery notifications.

The ex-date is the first price date whose close drops by the split ratio. All
splits in the ledger were off by one trading day, a Friday report date for a
Monday ex-date included.

How it was fixed, in place:

1. `pg_dump -Fc` of the live database, verified with `pg_restore -l`.
2. One transaction that updates `effective_date` only, for exactly the SPLIT
   rows, and aborts unless it touched the expected number of rows.
   `executed_at` keeps the broker timestamp, which is what the entries were
   imported with.
3. `rebuild_snapshots` for each changed span (the report date through the
   ex-date), with the reason in the updates log.
4. Checked: the position on the day before the ex-date is the pre-split
   quantity, the stocks value no longer jumps on the split day, status healthy.

Later rebuilds should derive the date from prices, or from the next trading day
after the statement date, and check each split against the price series.
Notifications already sent were computed on the old series and are not
recomputed.
