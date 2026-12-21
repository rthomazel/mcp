# CHANGELOG

## [0.8.3](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.8.3) fix: reject unknown tool arguments

### fix

- **(tools)** a tool call that passes an argument the tool does not declare fails with an error naming it and listing the parameters the tool takes, instead of ignoring it. A misspelled filter, such as `type` for `event_type`, used to return everything unfiltered.

## [0.8.2](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.8.2) fix: retry rates the Central Bank fails to serve

### fix

- **(rates)** a rates request that fails transiently is made again up to 5 times, waiting 2, 4, 8, 16 and 32 minutes, an hour in all: a transport error, a status 429 or 5xx, or a 200 answer that is not JSON. The Central Bank's outage of 2026-12-14 failed the whole daily run with HTML answers. Other failures are not retried. The rates task timeout is 4 hours, up from 10 minutes, so every index can wait out its retries; the manual `refresh_rates` tool keeps its 3 minute limit and gives up sooner.

## [0.8.1](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.8.1) fix: held instruments are a setting, not a word

### fix

- **(monitors)** the instrument drawdown, instrument all-time high and instrument recovery monitors, and the holding maturity, holding coupon due, report stale and tax band step monitors, take `held_instruments: true` to watch every held instrument, false by default, beside an `instruments` list of ids, as the US server does. Both can be given and an instrument that is listed and held is watched once. A monitor that watches the held instruments by default still does when it has neither setting. Breaking: the former `instruments: held` is no longer accepted and makes the monitors file invalid; write `held_instruments: true` instead. The `instruments` list of the allocation drift groups is unchanged.

### refactor

- **(monitors)** the selection, its resolution to instrument ids and the `held_instruments` setting are in `pkg/monitors`, shared with `investments_us`.

## [0.8.0](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.8.0) feat: recovery monitors, shared extremes monitors with the US server, gain in BRL on the portfolio all-time high message

### feat

- **(monitors)** the `portfolio.recovery` and `instrument.recovery` monitors announce the shallowest drawdown level the value has climbed back above, once for each recovery of it, as `Fund recovered to R$ 1,98, 3.9% below high R$ 2,06 26-10-09. -7.0% low on 26-10-26.` Settings are those of the drawdown monitors. A new high announces nothing, it is the all-time high monitor's.
- **(notifications)** the portfolio all-time high message gives the gain over the previous high in BRL beside the percent: `Assets at all-time high R$ 1.100.000,00 26-12-01, +R$ 100.000,00 (+10.0%) over R$ 1.000.000,00 26-06-01.` The event carries it as `increase`; events recorded earlier have none and read as before.
- **(notifications)** the drawdown and all-time high messages are written by `pkg/notify`, shared with the US server. The note of the portfolio messages is on its own line instead of after the text.

### refactor

- **(monitors)** the drawdown and all-time high state, its SQL, settings and event recording are in the new `pkg/extremes`, shared with `investments_us`, which now has the same file layout. No change to events, subjects or settings, except the field below.

## [0.7.3](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.7.3) fix: shorter instrument performance message, rounded allocation percents

### fix

- **(notifications)** the allocation drift message rounds the group's allocation, the bound and each member's allocation to one decimal, two when the allocation and the bound would read equal, as the US server does. They were written with every decimal the database computed.

### feat

- **(notifications)** the instrument performance message is shorter: the window dates and the threshold are gone, the spread is rounded to one decimal, as in `Guepardo underperformed over 30d: -2.2%. CDI +1.1%. Spread -3.3. Last: R$ 56,45. Excludes payouts.`

## [0.7.2](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.7.2) fix: shorter portfolio movement message, price volatility minimum move

### fix

- **(monitors)** the price volatility monitor records nothing for a move of less than 0.2 percent, up or down, however many standard deviations it is. A move of +0.1% in a fund of tiny volatility read as 5.77σ.

### feat

- **(notifications)** the portfolio movement message has the shape of the US one, `Portfolio rose 2.5% over 1d.`, then the assets values with the split into market and trades and the largest gains and losses. It shares its code and the standard deviation rounding with the US server in `pkg/notify`.
- **(notifications)** the price volatility message shows the standard deviations to two decimal places, as `BOVA11 +2.4% over 1d, 2.40σ. Usual move +1.0%, 3mo. Close: R$ 125,00.`

## [0.7.1](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.7.1) fix: announce the deepest drawdown level only, shorter messages

### fix

- **(monitors)** instrument drawdown and portfolio drawdown record one event for the deepest level the drawdown is at or below, and no longer one for each level. A large fall, or a monitor added to an instrument already below several levels, announced every level with the same message. The subject is unchanged, so a deeper level is announced when it is crossed.

### feat

- **(notifications)** every date in a message is written `yy-mm-dd`. The price volatility, price target, allocation drift and tax band step messages are shorter: `BOVA11 +2.4% over 1d, 2.4σ. Usual move +1.0%, 3mo. Close: R$ 125,00.`, `BOVA11 hit target R$ 125,50, close: R$ 125,00.`, `equity allocation 17.5%, above its max of 15% since 26-11-17. Members: BOVA11 10% R$ 1.000,00. Trades and accrual also move it.`, and the tax band step on two lines.
- **(notifications)** the instrument drawdown, instrument all-time high, portfolio drawdown and portfolio all-time high messages are shorter: dates are `yy-mm-dd`, amounts are in BRL alone, without the conversion, and the wording is terse, as in `Fund closed at R$ 1,91 26-12-07, -7.0% drawdown from R$ 2,06 26-10-09. Below -4% since 26-10-26.`
- **(notifications)** no message shows the foreign currency conversion any more: every amount is BRL alone, as `R$ 12.345,67`. The events still carry the rate.

- **(tools)** each event `run_monitor` lists carries its `message`, the plain text of the notification as the delivery worker builds it, in a dry run, which still stores and sends nothing, and in a real run. An event with no text omits `message`, and a text that cannot be built omits it and carries `message_error` with the reason, without failing the run.

### refactor

- **(monitors)** the run-on-demand machinery of `run_monitor` (the event capture, the trigger, the result types and the tool definition, handler and view) moves to the shared `pkg` module, so the US server can offer the same tool. No behaviour change.

## [0.7.0](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.7.0) feat: portfolio extremes and tax band step monitors

### feat

- **(monitors)** `portfolio.drawdown` and `portfolio.ath` watch the gross value of the assets, liabilities left out, on each snapshot day. The drawdown records one event per level, a multiple of `increment_pct` below the all-time high, once for each stay at it; the all-time high records one event for a new high not announced within `interval` (15 days by default). A day on which an asset has no gross value is absent from the series. Deposits, redemptions and accrual move the series like the market does, and the messages say so. Both are off until the monitors file has an entry, and need a route in the notifications file for `notification.portfolio.drawdown` and `notification.portfolio.ath`.
- **(monitors)** `tax.band_step` tells the operator when a lot is within `days` (7 by default) of a lower tax rate, the thirtieth day for the transaction tax or the start of the next band, and what waiting is worth: the estimated tax of the lot's gain held constant today and on the step date, announced once for each lot and step when the saving is at least `min_saving` (BRL, 0 by default). Lots with no gain are skipped. The monitor is `tax.band_step`, not `tax.band-step`, since an event type allows underscores and not hyphens, and records `notification.tax.band_step`.

## [0.6.0](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.6.0) feat: run a monitor on demand

### feat

- **(tools)** `run_monitor` runs any monitor now instead of at its daily time. By default it is a dry run: the monitor judges the current data and the result lists the events it would record, each with its type, subject, data and whether it is new, without storing or delivering anything. With `dry_run` false it records the events and the outbox worker delivers them like any other; a subject is still announced once. The settings are the `params` given, which replace the monitor's entry, else its entry in the monitors file, else its defaults. A real run is refused for a monitor with no enabled entry in the monitors file, which can still be dry run. A monitor that fails returns its message beside the events it had listed.
- **(outbox)** `PGStore.Recorded` reports whether an event of a type and subject exists, the identity `Record` deduplicates on.

## [0.5.0](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.5.0) fix: dust holdings are not held

### fix

- **(monitors)** a holding with a gross value under 0.10 BRL, such as a cent left on a redeemed investment, is no longer held: the holding maturity, holding coupon due and report stale monitors skip it, so it stops raising notifications.

## [0.4.0](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.4.0) feat: figures in the foreign currency

### feat

- **(tools)** `get_portfolio` and `get_snapshots` show each holding, snapshot and totals object also in the foreign currency (`FOREIGN_CURRENCY`: USD by default, EUR or NONE), under its lower case code (`usd`, `eur`), with `fx` giving the currency, the rate in BRL per unit and the date of the close used. `get_snapshots` carries one per day, at that day's close. The totals are converted from the BRL totals. With the currency off, or no rate, BRL is unchanged.
- **(fx)** the Tiingo client gives the rates of a range of days in one request per pair, and the rate source keeps them in memory: settled days for good, the last two days for an hour, only the stretch not yet held is fetched, and a failure serves what is held.

### changed

- **(tools)** every BRL amount in `get_portfolio` and `get_snapshots` is rounded to cents, the figures of a lot and of the curve check included. Units and stored figures keep their precision.

## [0.3.1](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.3.1) fix: rates not yet published are not missing

### fix

- **(valuation)** the business days after the latest rate of a daily index (CDI, SELIC) no longer make an accrual holding incomplete while that rate is at most 3 days old, so the newest day waiting to be published does not raise "rates are missing". A day missing before the latest rate, a window with no rate and a latest rate older than the limit still do. The limit is `STALE_RATE_DAYS`, default 3.

## [0.3.0](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.3.0) feat: assets and net worth totals, tax on manual holdings and partly redeemed accrual lots

### feat

- **(totals)** the totals of `get_portfolio` and `get_snapshots` now carry `assets_gross` (assets only, a credit security at its market value, so it compares with a broker app), `liabilities` and `net_worth`, beside the existing `gross_value`.
- **(tax)** a manual holding with lots, such as a structured note, is taxed on its reported value against the cost of its lots, under its tax category.
- **(tax)** an accrual lot that paid out an amortization, redemption or coupon is taxed on what it still holds, with its cost reduced in proportion, instead of having its net withheld.

## [0.2.0](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.2.0) feat: past come-cotas as a tax credit

### feat

- **(tax)** a TAX entry that names a lot of a marked fund whose tax rule credits come-cotas now counts as come-cotas already withheld from that lot: its amount is added to the lot's credit and taken off the income tax, with no units cut and no cost moved, so the gross value is unchanged. It lets the estimated tax match the app when the units of earlier come-cotas are not on record; a come-cotas that is on record is still a QUOTA_CUT. The `add_transaction` description says so.

## [0.1.1](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.1.1) fix: skip zero quotas from CVM

### fix

- **(prices)** a fund quota that is not over zero is no price and is skipped, as a blank one already was. CVM published a zero for a fund on one day, and the price job rejected the whole fund over it, so the fund got no prices and every refresh failed.

## [0.1.0](https://github.com/rthomazel/mcp/releases/tag/investments_br/v0.1.0) feat: first release

### feat

- **(monitors)** the holding monitors: `holding.maturity` (days before maturity, default 30, 7 and 0), `holding.coupon_due` (a scheduled coupon with no coupon entry near it, with the expected amount for fixed rates) and `report.stale` (a manual holding whose latest report is old). `tax.band-step` is specified only.
- **(monitors)** the market monitors, run daily with the others: `price.target`, `price.volatility`, `instrument.drawdown`, `instrument.ath`, `instrument.performance` (an instrument against CDI, SELIC, IPCA or another instrument), `portfolio.movement` and `allocation.drift`, each naming instruments by id, with messages in BRL and the display currency. Prices are unadjusted, so a split looks like a move; a tool to handle one by hand is a later piece.
- **(monitors)** notification infrastructure: events kept in the shared outbox and delivered by a worker over Telegram, monitors run daily at 09:00 São Paulo, a display currency (USD or EUR from Tiingo) shown beside BRL in messages, the `snapshot.incomplete` and `data.run_failed` monitors, and `get_status` listing events given up on with a `remove_event` tool.
- **(tools)** the MCP tools: add and list instruments, add and list ledger entries and lots, the valuation of the portfolio on a date with totals per class that are withheld rather than partial, reported values, stored snapshots with daily totals and a rebuild, prices and rates read and recorded by hand, the rates and price jobs run on demand, the updates log and a status check. Instruments are named by id; `QUERY_TIMEOUT` sets the deadline of the tools that only use the database.
- **(server)** skeleton of the server on the shared `pkg` module: configuration from the environment, the migrations of the draft schema and an instrument registry that holds every class of holding (listed, bank fixed income, credit security, fund, pension plan, structured note, liability) with its valuation method, tax category and, for accrual holdings, its contract terms. No MCP tools yet.
- **(ledger)** events (purchase, sale, redemption, amortization, quota cut, coupon, tax, borrowing and repayment) recorded against instruments, each purchase or borrowing opening a tax lot that later events name. Events are checked against the class, valuation method and terms of the instrument, units are zero unless the instrument is marked, no lot can hold fewer than zero units, and writers of an instrument are serialized. Events and lots are listed.
- **(rates)** CDI, SELIC and IPCA history from the Central Bank's open time series, kept current by a daily job and logged in the updates log, with the business calendar of the national fixed income market and a gap check of the stored series against it.
- **(prices)** daily prices of the held marked instruments: closes of listed instruments from brapi and fund quotas, by CNPJ and subclass, from the CVM daily files, loaded by a daily job from each instrument's first lot and logged in the updates log, with repeated quotas flagged as carried forward.
- **(tax)** estimated income tax and transaction tax of each lot from rules held as configuration (regressive bank table, funds with come-cotas credit, equity funds, listed fixed income ETF, pension plan, exempt categories; replaceable with a YAML file named by `TAX_RULES_FILE`), so a valuation has a net value beside its gross, or the reason the net is withheld.
- **(snapshots)** daily snapshots of every holding's value, gross and net, saved idempotently by a scheduled job after the prices, with the reasons a value cannot be trusted kept with each row, and rebuildable for any range.
- **(valuation)** gross value of every holding on a date: marked (units times the latest price or quota), accrual against CDI, SELIC, IPCA or a fixed rate over business days, with coupons, amortizations, redemptions and the yield at purchase, and manual from reported values, with a curve check and market value beside a reported pair. A value that is stale, carried forward or missing a rate says so.
