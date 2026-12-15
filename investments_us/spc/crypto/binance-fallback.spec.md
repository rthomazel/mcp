---
id: 2026-12-15-crypto-binance-fallback
type: spec
summary: Fill days Tiingo has no crypto bar for, back to the first holding, from Binance's public daily candles, so a crypto holding has a continuous price history.
author: Thom
created: 2026-12-15
agents: claude
---

# Crypto price fallback

## Intent

Tiingo's crypto data has holes. BNB (BNBUSD) has no bars from 2023-05-08 to 2025-03-17 and for
2021-11-23 and 2021-11-24, while the position was held throughout. The holes silently break the
value history, snapshots and the instrument all-time-high and drawdown monitors. A second source
fills the days the primary one lacks, so the stored history of a crypto instrument has no gaps
that the market did not have.

## Concepts

The **primary provider** is Tiingo, unchanged: it stays the source of every day it has a bar for.
The **fallback provider** is Binance, which serves daily candles for its spot pairs through a public
endpoint that needs no key and reaches back years before the oldest gap. CoinGecko was considered
and rejected: its free tier only serves the last 365 days, so it cannot fill an old gap.

A **gap** is a UTC day of a crypto instrument with no stored price, from the first holding through
the latest stored day. This includes the days between the first holding and the first bar Tiingo has,
history the primary never had. The first holding is the date of the instrument's first transaction;
an instrument with none has its first stored price instead. Days before the first holding are not
gaps, and neither are days after the latest stored day, which are the primary's to publish.

Binance quotes in USDT. USDT is treated as USD: the project is USD-only and the difference is
accepted, as it is for the stablecoin-quoted holdings themselves.

## Behavior

### Pair mapping

An instrument whose symbol ends in USD, such as BNBUSD, is looked up on Binance as the same coin
against USDT, BNBUSDT. A symbol Binance does not list has no fallback: the gap stays and is logged.

### Filling

Only days the primary left out are filled, from Binance's candle of that UTC day. When both
sources have a day, Tiingo's bar is the one stored and Binance's is ignored. As for Tiingo, only
completed UTC days are stored, the adjusted close equals the close, and volume is stored as zero.

A refresh of a crypto instrument first reads Tiingo as today, then finds the gaps in the stored
series and asks Binance for them. Because the search covers the whole stored series and not only
the days since the latest bar, the existing gaps are repaired by the first refresh after release
with no separate backfill. A filled day is never replaced by a later fetch of Tiingo, which starts
at the latest stored day. Registering a crypto instrument fills the gaps of its freshly fetched history the same
way.

### Failure

The fallback never fails a refresh. If Binance cannot be reached, throttles, or does not list the
pair, the gap stays, the refresh completes with the primary's result, and a warning names the
instrument and the dates still missing. Gaps that remain are tried again on the next refresh.
A warning also names the instrument and range whenever days were filled, since the fill is the only
trace that a stored price did not come from Tiingo. Stored prices do not record their source.

### Reporting

Nothing changes for the tools: a filled day is an ordinary stored price.

## Non-goals

- Replacing Tiingo for crypto, or for any other instrument type.
- Quote currencies other than USD, USDT counting as USD.
- Intraday prices.
- Recording which source a price came from.
- Equities and funds, whose gaps are market holidays and not data holes.

## Decisions

- The history is filled back to the first holding, not only across the holes inside Tiingo's series.
  BNB is held since 2020-04-04 and Tiingo starts at 2021-08-03, so the value history, snapshots and
  the per-instrument all-time-high and drawdown monitors see the prices of that year too. Days
  before the first holding are not filled, and holes there are not reported: they do not matter to
  the portfolio, and Tiingo's early history of BTC and ETH, before Binance lists them, would warn on
  every refresh.
- A holding older than the pair's listing on Binance keeps its earliest days unfilled, and the
  warning that gaps remain repeats on each refresh.
- The whole series is searched for gaps on every refresh. It is one query per held crypto
  instrument and one Binance request per refresh that has a gap, twice a day.

## Refs

- 2026-12-06-crypto
