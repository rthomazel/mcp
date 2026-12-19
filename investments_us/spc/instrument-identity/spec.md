---
id: 2026-12-19-instrument-identity
type: spec
summary: Dated legal identities (name and security identifiers) for an instrument, so a merger or rename is recorded without splitting its history.
author: Thom
created: 2026-12-19
agents: claude
---

# Instrument identity

## Intent

A security can change its legal identity while the holding, its cost and its
price series carry on unchanged: an ETF merged one-for-one into a successor
fund under the same ticker, a fund renamed by its issuer, an identifier
reissued after a reorganization. Broker statements describe these by security
identifier and name, not by ticker. The registry should record such changes as
dated facts about one instrument, so history stays in one place and a statement
row can be matched to the instrument it concerns.

The motivating case is an ETF merged one-for-one into a successor fund on a
given date, with the ticker unchanged. The stored price series is continuous
across that date, and quantity and cost are unchanged, so the instrument is the
same holding with a new legal identity from that date. Registering a second
instrument for the successor would split one holding's history in two; renaming
the instrument in place would relabel the history before the merger.

## Scope

- An instrument has an ordered history of identities. Each identity has a
  legal name, one or more security identifiers (for example a CUSIP or an ISIN,
  each with its type), the date it took effect, and the date it stopped being
  current, if it has.
- The instrument's displayed name is always that of its current identity.
- A tool records an identity change for an instrument as of a date: it closes
  the current identity the day before, opens the new one, and updates the
  displayed name. A reason or source note can be attached.
- The first identity recorded for an instrument opens its history from the
  given date; registering an instrument does not take identifiers. Instruments
  with no identity history stay valid and simply have none until one is
  recorded.
- Listing instruments shows only the current name and identifiers. The full
  identity history is never part of the list; it is read deliberately, for one
  instrument at a time, through its own call.
- An identifier resolves to at most one instrument at any date, so a source
  row carrying a CUSIP can be mapped to its instrument for a given date. The
  same identifier cannot belong to two instruments in overlapping periods.

## Non-goals

- No effect on quantities, cost, prices, snapshots, positions or P&L. An
  identity change never creates a ledger event.
- Not a corporate-action ledger. Splits stay split events; a merger that
  changes quantity, a spin-off, or a basis transfer between two instruments is
  not modelled here and would be a separate piece of work.
- Changing the ticker or the exchange is out of scope. The price provider keys
  on the ticker, so a ticker change touches price fetching and needs its own
  decision.
- No automatic detection of changes at the provider or broker.

## Behavior

- Identity dates are effective dates, not execution times. A change cannot take
  effect before the previous identity's start, and identities of one
  instrument never overlap.
- Recording a change with the same name and identifiers as the current one is
  rejected as a no-op. A different date for an already recorded change is
  rejected; correcting a wrong entry is an administrative delete and re-record,
  as for ledger events.
- Identifier values are stored exactly as the source gives them, trimmed and
  upper-cased. A type is required; unknown types are rejected rather than
  guessed.
- The agent refers to the instrument by symbol, as elsewhere; internal ids are
  not exposed.

## Acceptance criteria

- Recording such a merger as of a date leaves the one instrument, its
  positions, prices and snapshots untouched, shows the successor's name as
  current, and keeps the predecessor's name and identifier in the history,
  ending the day before.
- Looking up the predecessor's identifier for a date before the merger and the
  successor's for a date after it both find the instrument; asking for either
  on the wrong side of the date finds nothing.
- Assigning an identifier already held by another instrument in an overlapping
  period is rejected.
- An instrument with no recorded identity lists as before.
