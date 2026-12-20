---
id: 2026-12-20-split-date-check
type: spec
summary: A status check that a recorded split takes effect on the day the price series shows the split, so a split dated a day off is reported instead of silently misvaluing the position.
author: Thom
created: 2026-12-20
updated: 2026-12-20
agents: claude
---

# Split date check

## Status

Agreed. The decision marked open below is a recommendation.

## Intent

A split changes the share count and the price on the same day. If the ledger applies the new share count a day before
the price series drops, every snapshot in between values the position at the split factor times its real worth. The
stocks value then spikes for a day, and the portfolio monitors that judge it announce a high or a recovery that never
happened. This happened when the ledger was rebuilt from broker statements: the broker reports a split the evening before
it takes effect, and the report date was recorded instead of the next session. Nothing in the server noticed, because the
server stores the date it is given and has no way to know it is wrong.

The price series does know. This feature compares each recorded split with it and reports a split whose date disagrees,
so the mistake is visible the day it is made and not when a notification looks odd.

## Concepts

**Split ratio.** The share count after the split divided by the share count before it, taken from the ledger: three for a
three-for-one split, one fifth for a one-for-five reverse split. The count before is the position on the day before the
split's effective date, so a split recorded as a bare quantity change still has a ratio.

**Price step.** For two consecutive price dates, how much the adjusted close moved relative to the close: the earlier
day's adjusted close over its close, divided by the later day's. The provider restates past adjusted closes after a split
by exactly the split factor, so the step is the inverse of the split ratio on the day the split takes effect, whatever the
market did that day. On any other day it is close to one, moved a few percent at most by a dividend.

**Window.** The price dates from a few trading days before the effective date to a few after it. A broker report date and
the real effective date are never far apart, so the search stays near the recorded date.

**Matching date.** The date in the window whose price step, multiplied by the split ratio, is closest to one, when it is
within the tolerance of one.

The step uses the factor between the adjusted close and the close, not the move of the close itself. The close on a split
day also carries that day's market move, which for a split in the ledger was large enough to put the raw step fourteen and
nineteen percent from the ratio. The factor does not, so a tolerance of ten percent holds for every split in the ledger.
The factor does move for dividends, by a few percent for a high-yield name, which stays inside the tolerance and far from
the step of any split, which is at least half again.

## Behavior

Each split is judged one of four ways:

- **Confirmed.** The matching date is the effective date.
- **Misdated.** There is a matching date and it is not the effective date. This needs attention.
- **No match.** There are prices on both sides of the effective date, and no date in the window has a step within the
  tolerance of the inverse ratio. This needs attention: the ratio, the date or the prices are wrong, and the check cannot
  say which.
- **Unverified.** There is no price on or after the effective date, or none before it, so the step cannot be computed. A
  split recorded the evening before its effective date is in this state until the next price refresh, which is expected,
  and it never affects the verdict. Missing prices for a held instrument are already status's to report.

The check covers every split in the ledger, not only those of held instruments, because a closed position's history feeds
the value series and the all-time high.

### Where it is reported

Status carries no list of splits, because on a healthy ledger it would be an empty list on every call. It carries one
reason when any split is misdated or unmatched, which also makes the verdict need attention: how many splits need
attention, and that the price check on each split in the ledger listing says which and why. An unverified split is not
counted. The correction itself is a ledger change followed by a snapshot rebuild from the earlier of the two dates, since
entries cannot be edited through the tools; the ledger replay document records a past correction. The reason clears when
the ledger is corrected: the next status call judges the entries as they now stand.

Listing the ledger entries of an instrument returns its splits with the outcome. Each SPLIT entry carries a price check
holding the outcome of the four above, the ratio, and the matching date for a misdated one; other entries carry none. This
is where an unverified split is visible, and where a confirmed one can be seen to be confirmed.

### Where it is judged

Recording a split cannot check it, because the usual moment to record one is when the broker reports it,
before the first price on or after the effective date exists, so the outcome would be unverified almost every time. The
ledger rebuild also wrote its entries with a script, bypassing the recording tool, so a check there would not have run.
A check on the stored ledger, whenever status is read, sees both.

### What it does not change

Nothing is blocked, corrected or rebuilt. A misdated split is reported, not moved: the price series can mislead, for
example around a halted or delisted name, and the choice of date is the operator's.

## Configuration

None. The window and the tolerance are fixed.

## Non-goals

- Automatic correction of the date.
- A notification when a split is reported. Status is read on demand; a separate alert can be added if the status item
  goes unnoticed.
- Checking a split's ratio against the broker's description, or any other corporate action. Mergers and identity changes
  have no quantity change and no price step.
- Checking at record time, for the reasons above.
- The Brazil server. This is scoped to this server first; whether the Brazil ledger needs the same check is open.

## Decisions

- The window is five trading days either side of the effective date. The observed error was one day; five leaves room
  for a late report and keeps a coincidental large move from matching.
- The tolerance is ten percent of the ratio. The match must be the closest step in the window, so a dividend step cannot
  win over the split step.
- The check uses the adjusted close factor and not the raw move of the close. A raw step needed a tolerance of about a
  fifth to confirm correctly dated splits, which would also accept a large ordinary move, and ten percent would have
  reported two correct splits in the ledger as no match.
- Open: an unverified split never affects the verdict. The alternative is to flag one that stays unverified longer than a
  week, which would catch a split recorded for a name whose prices stopped.

## Acceptance criteria

- A split recorded on the day before the price series changes is reported as misdated, with both dates, and is not reported
  once its effective date is corrected.
- A split whose effective date is the first price date at the new level is confirmed and not reported, including when
  the close moved against the ratio that day.
- A reverse split is judged the same way, with a ratio below one.
- A split with prices only before its effective date is unverified and does not change the verdict.
- A split whose window has no step near its ratio is reported as no match.
- A split of an instrument that is no longer held is checked.

## Refs

- Related: 2026-11-15-status, whose verdict and reasons this extends.
- Related: doc/ledger-replay.md, where the date mistake and its correction are written up.
- Related: 2026-11-13-investments-mcp, the base spec, which records splits as manual quantity adjustments.
