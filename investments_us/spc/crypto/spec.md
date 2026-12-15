---
id: 2026-12-06-crypto
type: spec
summary: Hold major cryptocurrencies as USD-quoted instruments, priced daily from Tiingo and reported in the same portfolio.
author: Thom
created: 2026-12-06
agents: claude
---

# Crypto

## Intent

Track cryptocurrency holdings, today Bitcoin and Ethereum, as quantity owned and current
USD market value, reported in the same portfolio as the securities. Only the major coins
the existing provider covers are in scope; the design is generic, so no coin is special-cased.

## Concepts

A **crypto instrument** is a registered instrument of type CRYPTO. Its symbol is the
provider's USD pair, such as BTCUSD or ETHUSD, so the whole server stays USD with no
conversion. Its exchange is the fixed label CRYPTO, since the provider has no exchange.
Quantities are fractional and held in the same ledger as every other instrument: buys,
sells, fees and average cost behave as for securities.

## Behavior

### Prices

Prices come from Tiingo's crypto daily data, with the same credential and plan as
securities, behind the same provider boundary. The provider used for an instrument follows
its type. Registration backfills the full available history, not only the period of the
portfolio, because the instrument all-time-high and drawdown monitors judge against every
stored price and would otherwise see the wrong high. It rejects an unknown pair, and refresh
fetches from the latest stored date, exactly as for securities. The provider cuts a long
response off without an error, so history is requested in windows.

Days Tiingo has no bar for are filled from Binance, see the crypto price fallback spec.

A crypto day is the UTC day. Only completed UTC days are stored, so the in-progress bar of
the current day is never used. The bar's adjusted close equals its close, crypto having no
splits or dividends. Volume is not used for valuation and is stored as zero.

### Snapshots

Snapshots stay on market session days. The latest session date is taken from the prices of
non-crypto instruments only. Crypto trades every day, so it has a price for any session
date and never makes a snapshot incomplete; weekend crypto bars create no snapshot and
no incomplete run. Weekend movement appears in the next session day's snapshot.
This also holds if exchanges extend trading hours on weekdays, as long as weekends stay closed.

A crypto holding is valued at the close of the UTC day with the snapshot's date, which
ends several hours before the US close. This skew is accepted.

A portfolio holding only crypto has no session date and so produces no snapshots until a
non-crypto price exists. Accepted for now.

### Ledger

A crypto trade's effective date is the UTC date of its execution; the next-session rule for
after-hours trades does not apply, since crypto trades around the clock.

### Reporting

Crypto is part of the same portfolio. Totals, positions, P&L and per-holding allocation include it.

The portfolio overview is split so the stocks, which the operator watches closely, are
visible apart from crypto, which is only held. Beside the total securities value it reports
the stocks value, which is everything that is not crypto, including ETFs and funds, and the
crypto value, and they add up to the total. Beside the account equity it reports the stocks
equity, the stocks value plus cash. The value history reports the same split, with stocks
summaries, when its range holds crypto. A holding's allocation stays its share of the total
securities value, so the shares of all holdings add up to one.

### Cash

Crypto is bought outside the portfolio's cash, so a crypto trade never moves the cash balance,
buying power or cash snapshots. Its cash impact is still recorded on the entry and is the cost
basis of the position. The account equity therefore adds the crypto value to cash that was not
spent on it.

### Monitors

The monitors that judge the portfolio as a whole, drawdown, all-time high, movement and
allocation drift, measure the stocks value and leave crypto out, so crypto's swings neither
count in them nor trigger them. A crypto ticker in an allocation group is not a member. The
per-instrument monitors, price target, volatility, drawdown and high, work on crypto like any
other instrument, since they are configured by ticker.

### Status

A crypto instrument's price is flagged stale by the same rule as other instruments, five
or more days older than the run date.

## Non-goals

- Wallets, exchanges, on-chain balances or automatic ledger entry; holdings are recorded
  manually as transactions. See the AMS wallet idea for automation.
- Non-USD pairs and FX.
- Intraday prices and weekend snapshots.
- Staking rewards or airdrops beyond manual adjustment transactions.

## Open questions

- A per-monitor setting to include crypto, off by default. Adding it later changes nothing for
  the default, so it is deferred until wanted.
- Whether to add weekend snapshots later; it needs a carry-forward rule for securities.

## Refs

- 2026-12-15-crypto-binance-fallback
- 2026-11-13-investments-mcp
- 2026-11-13-ams-wallet
