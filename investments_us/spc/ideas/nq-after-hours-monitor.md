---
id: 2026-12-30-nq-after-hours-monitor
type: idea
summary: Monitor that watches Nasdaq-100 futures outside regular US trading hours and notifies the operator when they move unusually far, since the futures trade almost around the clock.
author: Thom
created: 2026-12-30
agents: claude
---

# NQ after-hours monitor

## Status

Idea only. The idea is settled enough to try; what it needs next is a spike to prove it is useful before any design.
Everything else below is to be decided.

## Idea

The stock market is closed most of the day, but Nasdaq-100 futures keep trading.
A monitor that watches them only while the stock market is closed, and notifies the operator when they move by an unusual amount, would say that something happened overnight or before the open without waiting for the next daily snapshot.

## Intention

The purpose is to predict what the market does next, not to report what already happened: the overnight move is meant to be an early signal of the coming session.
That is a claim to test, not assume, and it splits into three different claims of very different strength:

- **The open.** The cash market opens near where the futures trade, because the two are tied together by arbitrage, so a large overnight move is expected to show up as a gap at the open.
  This is close to mechanical, and so it is the least informative: it says the move will not be undone by 9:30 AM, which tells the operator early but forecasts little.
- **Direction after the open.** Whether the overnight move continues or reverses during the session and the next days.
  This is the real prediction, and the one most likely to be weak, because the overnight price already contains what the market knew; large gaps often partly reverse and often continue, depending on the cause.
- **Size of moves.** Volatility tends to cluster, so an unusually large overnight move may predict an unusually large day, in either direction.
  This is the best-established of the three and may be where the alert is most useful, as a warning rather than a forecast of direction.

The monitor is worth building to the extent that it says something about the second and third claims; the first is already known the moment the market opens.

## What NQ is

NQ is the CME E-mini Nasdaq-100 futures contract: a futures contract on the Nasdaq-100 index, not an index and not a stock.
MNQ is the micro version, a tenth of the size, which prices the same way and matters only to someone trading it.
For a monitor only the price matters, so either contract serves.
Futures trade nearly around the clock on the CME's electronic market from Sunday evening to Friday evening Eastern time, with a short daily break, so there is a price during the US evening, the night and the pre-market.
Exact hours, the break and holiday schedules are to be verified.

## What already exists

- The price volatility monitor judges a move against how far the same instrument usually moves over the same window, in standard deviations, and ignores tiny moves.
  The same measure fits here, with a baseline taken from the futures' own after-hours moves.
- The notification outbox, scheduled monitors and Telegram channel deliver the message.
- Daily prices only.
  Nothing stores or reads intraday prices, and the monitor scheduler runs once a day at one clock time.

## How it would judge

- The reference is the futures price at the stock market's close, 4:00 PM Eastern, so a move reads as the change since the close.
  The current price comes from the latest quote when the monitor runs.
- Judge the move against the usual after-hours moves of the futures over the same stretch of time, not against their moves during the session.
  Overnight trading is quieter, so a session baseline would make routine moves look small and real ones hard to separate.
- Fire only outside the regular session, including weekends, when the reopening on Sunday evening is judged against Friday's close.
  During the session the stocks themselves are the signal, and the daily monitors already cover them.
- Space announcements with an interval, as the other monitors do, so a move that stays large is announced once and again only if it grows.
- A quarterly contract expires and the next one takes over, with a price gap between them.
  The monitor has to compare prices of the same contract, never across the changeover, or the changeover looks like a move.

## Why it may be worth having

- It tells the operator before the open that a large move is coming, which the daily snapshots cannot.
- Nasdaq-100 futures are a proxy for large technology stocks, which dominate many portfolios.
- The same shape could later watch other index futures, such as the S&P 500, and a global event would show up in more than one.

## Spike

A throwaway experiment, outside the servers and with no production code, to answer one question: would this alert have been worth receiving?

- Take a few months of historical after-hours futures prices, bars of a minute or five minutes.
- For each night, compute the move since the 4:00 PM close and judge it as the monitor would, in standard deviations of the usual after-hours move.
- Count the alerts at a few thresholds: how many a month, how many in the middle of the night, how many on Sunday evenings.
- Compare each alert with what followed, in three separate measures: the move from the close to the next open, the move from the open to the next close, and the size of the next day's range or move against its usual size.
  Compare each against the nights with no alert, and against simple baselines such as always guessing a continuation, so a result is not just the market's average drift.
- Check the operator's holdings too: whether they moved with the index after an alert, which is what matters for a personal alert.
- Repeat the run with the cheaper stand-in, the extended-hours price of a Nasdaq-100 ETF, to see whether it is good enough and the futures feed is not needed.

It shows value if there are only a few alerts a month and the alert nights differ measurably from the others in the open-to-close direction or, more likely, in the size of the next day's move.
A move at the open that merely matches the overnight move is expected and is not evidence of prediction.
It is not worth building if the alert nights look like all other nights after the open, if alerts are mostly noise, or if the move is already clear from the pre-market by the time the operator is awake.
If it works mainly as a volatility warning, the alert should say so and not imply a direction.
Honest testing matters more than a good-looking result: with a few dozen alert nights a month's worth of rules can fit by luck, so fix the thresholds and the measures before looking at outcomes, try a handful of thresholds, not many, and keep a period of history unseen until the end.
The stand-in counts as good enough if it finds nearly the same nights as the futures.
History for the spike should be a one-off download or a provider's free credits, not a subscription; whether a provider offers trial credit is to be checked.
The result decides whether this becomes a spec and which data source it uses.

## Gaps to resolve

- **Data source.** The current price provider is for stocks and funds; a search did not turn up that it covers futures.
  Providers that list CME futures include Databento, which has real-time and recent intraday data for CME with a monthly price in the low hundreds of dollars reported by comparison sites, and Massive, formerly Polygon, whose futures coverage of NQ was not confirmed.
  Others, such as FirstRate Data, Kibot and Portara, sell historical bars.
  Everything here is from vendor and comparison pages, so coverage, price, delay and licence terms have to be checked with each provider.
- **Cost against value.** A paid CME feed for one personal alert may cost more than it is worth.
  Cheaper stand-ins: a delayed quote, which CME generally allows more freely, accepting a delay of some minutes for an alert that does not need to be instant, or the extended-hours price of an ETF that tracks the Nasdaq-100, which exists only in the thinner extended session and covers fewer hours.
  Terms for delayed data and for personal, non-professional use are to be checked.
- **Real time or delayed.** For an overnight alert a delay of several minutes is likely acceptable; the cost of real time is not.
- **Intraday data and scheduling.** This is the first monitor that needs intraday prices and a schedule of many times a day, which is what the intraday data idea asks.
  Whether to store bars for the baseline or keep only a rolling history of the after-hours moves is to be decided.
- **Building the baseline.** The usual after-hours move needs history of after-hours moves, which needs intraday bars from the start, either from the provider's history or accumulated over weeks before the monitor is trusted.
- **Holidays and half days.** The stock market and the futures market have different holiday calendars: the futures trade a shortened day when the stock market is closed, and close early on some other days.
- **When to notify.** The after-hours window in the operator's time zone includes the night.
  A quiet-hours setting may be needed so an alert at 3 AM is sent only if it is large enough to deserve waking up for, or held until morning.
- **Where it lives.** It judges the market, not a holding, so it could be a monitor of the portfolio servers or part of the market discovery server and its digest.
  Not decided.

## To be decided

- Whether to do this at all given the data cost, and which source if so.
- NQ only, or a small set of index futures.
- The move measure: change since the close, change over a recent number of hours, or both.
- The threshold, the baseline length and the interval between announcements.
- Whether the message includes the operator's exposure, for example how much of the portfolio sits in Nasdaq-100 names, or only the futures move.
- Whether a pre-market digest at a fixed time, such as shortly before the open, is better than alerts at any hour, or an addition to them.

## Related

- 2026-11-23-monitor-price-volatility
- 2026-11-23-idea-intraday-data
- 2026-11-21-notifications
- 2026-11-22-monitors-configuration
- 2026-12-30-stock-discovery-monitor
