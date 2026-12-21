# CHANGELOG

## [0.13.1](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.13.1) fix: reject unknown tool arguments

### fix

- **(tools)** a tool call that passes an argument the tool does not declare fails with an error naming it and listing the parameters the tool takes, instead of ignoring it. A misspelled filter, such as `type` for `event_type`, used to return everything unfiltered.

## [0.13.0](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.13.0) feat: status checks recorded splits against the price series

### feat

- **(status)** `get_status` checks every split in the ledger, sold instruments included, against the price series, and a split whose price change falls on another date than the one recorded, or that fits no price change, makes the verdict need attention with one reason that counts them and points to `list_transactions`. The check reads the step in the adjusted close factor, which the provider restates by the split factor, so a day's market move does not hide the split: it looks for the date within five price dates of the recorded one whose step fits the ratio, within ten percent. The ledger rebuild had dated splits by the broker's report date, one trading day early, which valued a position at the split factor times its worth for a day. See `spc/split-check/spec.md`.
- **(transactions)** a SPLIT entry in `list_transactions` carries a `price_check`: confirmed, misdated with the date the prices change, no match, or unverified when there are no prices on one side of its date yet.

## [0.12.0](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.12.0) feat: cash adjustments and tax reversals

### feat

- **(cash)** a new cash kind, `ADJUSTMENT`, takes any sign, for a signed correction that is none of the other kinds, such as a fee refund. A migration widens the cash sign constraint.
- **(transactions)** a `TAX` entry takes any non-zero cash, so a withholding that the broker later refunds is recorded as a positive tax instead of being netted away. A migration replaces the event sign constraint; existing rows are unaffected.

## [0.11.0](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.11.0) feat: dated legal identities for instruments

### feat

- **(instruments)** an instrument keeps a history of legal identities: a name and security identifiers (CUSIP, ISIN, FIGI, SEDOL), each valid from a date. A merger or rename is recorded on the one instrument, so its position, cost, prices and snapshots stay in one place and no ledger entry is created. `record_instrument_identity` closes the current identity the day before the new one and sets the instrument's name, `get_instrument_identities` reads the history of one instrument, and `find_instrument_by_identifier` resolves an identifier and a date to the instrument that held it. `list_instruments` shows the current identifiers only. An identifier cannot belong to two instruments in overlapping periods. Ticker and exchange changes are not covered. See `spc/instrument-identity/spec.md`. A migration adds the `instrument_identities` and `instrument_identifiers` tables.

## [0.10.1](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.10.1) fix: crypto gaps before the first holding are not reported

### fix

- **(prices)** the days with no price that the Binance fill looks for start at the instrument's first transaction, or its first price when it has none, not at the first price. Holes in Tiingo's early history of BTC and ETH, before Binance lists them and before the holdings, are no longer a gap and no longer log `price gaps remain` on every refresh.

## [0.10.0](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.10.0) feat: Binance fills the days Tiingo has no crypto price for

### feat

- **(prices)** a crypto instrument's days with no price, from its first transaction, or its first price if that is earlier, through its latest price, are filled from Binance's public daily candles, the pair of the coin against USDT, which stands for USD, as BNBUSD is BNBUSDT. Tiingo stays the source of every day it has, a stored day is never replaced, and a failure of Binance only logs a warning and leaves the gap for the next refresh. The first refresh after release repairs the gaps already stored: for BNB, 2020-04-04 to 2021-08-02, 2021-11-23 and 2021-11-24, and 2023-05-08 to 2025-03-17. The server needs to reach api.binance.com.
- **(store)** `PriceStore.MissingDates` lists the days with no price from the first transaction, or the first price without one, through the latest price.

## [0.9.1](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.9.1) fix: held instruments are a setting, not a word

### fix

- **(monitors)** the instrument drawdown, instrument all-time high and instrument recovery monitors take `held_instruments: true` to watch every held instrument, false by default, beside an `instruments` list of tickers. Both can be given, an instrument that is listed and held is watched once, and `instruments` is optional when `held_instruments` is true. This lets a market ETF such as SPY be watched with the holdings. Breaking: the former `instruments: held` is no longer accepted and makes the monitors file invalid; write `held_instruments: true` instead. The `instruments` list of the allocation drift groups is unchanged.

### refactor

- **(monitors)** the selection, its resolution to tickers and the `held_instruments` setting are in `pkg/monitors`, shared with `investments_br`.

## [0.9.0](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.9.0) feat: recovery monitors, shared extremes monitors with the Brazil server

### feat

- **(monitors)** the `portfolio.recovery` and `instrument.recovery` monitors announce the shallowest drawdown level the value has climbed back above, once for each recovery of it, as `SOXX recovered to $190.00, 4.9% below high $200.00 26-06-22. -11.2% low on 26-11-20.` They take the `increment_pct` setting of the drawdown monitors, and `instruments` for the instrument one. A new high announces nothing, it is the all-time high monitor's. See `spc/monitors/portfolio-recovery.spec.md`.
- **(notifications)** the drawdown messages name the close and its date, the level and the date the stay at it began, as `SOXX closed at $135.55 26-12-07, -37.9% drawdown from $218.19 26-06-22. Below -36% since 26-11-02.`, and the all-time high messages say `closed at all-time high` and put the date after the value: `SOXX closed at all-time high $230.10 26-12-07, +5.4% over $218.19 26-06-22.` The portfolio messages say `Securities` and keep the note on sales and withdrawals, now on its own line. They share their text with the Brazil server in `pkg/notify`.

### refactor

- **(monitors)** the drawdown and all-time high monitors are in `portfolio_extremes.go` and `instrument_extremes.go`, as in `investments_br`, and share their state, SQL, settings and event recording with it in the new `pkg/extremes`. No change to events, subjects or settings. The drawdown, all-time high and recovery monitors read one state of the series, so they agree on where the value stands.

### fix

- **(monitors)** the log lines of the portfolio drawdown and all-time high monitors name the monitor, and the comments no longer say that one event is recorded for each level: only the deepest is.

## [0.8.2](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.8.2) fix: shorter portfolio movement message, price volatility minimum move

### fix

- **(monitors)** the price volatility monitor records nothing for a move of less than 0.2 percent, up or down, however many standard deviations it is. A tenth of a percent in a quiet instrument read as several standard deviations.

### feat

- **(notifications)** the portfolio movement message is shorter and no longer repeats the dates or the market amount in its first line: `Portfolio fell 3.4% over 1d.`, then the securities values with the split into market and trades, the largest gains and losses, and the note on sales and withdrawals.
- **(notifications)** the price volatility message shows the standard deviations to two decimal places, as `QQQ -4.3% over 5d, 2.45σ. Usual move +1.8%, 3mo.`

## [0.8.1](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.8.1) fix: announce the deepest drawdown level only, shorter messages

### fix

- **(monitors)** instrument drawdown and portfolio drawdown record one event for the deepest level the drawdown is at or below, and no longer one for each level. A large fall, or a monitor added to an instrument already below several levels, announced every level with the same message. The subject is unchanged, so a deeper level is announced when it is crossed.

### feat

- **(notifications)** every date in a message is written `yy-mm-dd`. The price volatility, price target and allocation drift messages are shorter: `QQQ -4.3% over 5d, 2.4σ. Usual move +1.8%, 3mo.`, `QQQ hit target $232.00, close: $234.50.` and `us-core allocation 17.5%, above its max of 15.0% since 26-11-17. Members: VOO 10.0%, VTI 7.4%. Trades also move it.`
- **(notifications)** the instrument drawdown, instrument all-time high, portfolio drawdown and portfolio all-time high messages are shorter: dates are `yy-mm-dd` and the wording is terse, as in `SOXX drawdown 37.9% from $218.19, 26-06-22. Close: $135.55.`

## [0.8.0](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.8.0) feat: run a monitor on demand

### feat

- **(tools)** `run_monitor` runs any monitor now instead of at its daily time. By default it is a dry run: the monitor judges the current data and the result lists the events it would record, each with its type, subject, data and whether it is new, without storing or delivering anything. With `dry_run` false it records the events and the outbox worker delivers them like any other; a subject is still announced once. The settings are the `params` given, which replace the monitor's entry, else its entry in the monitors file, else its defaults. A real run is refused for a monitor with no enabled entry in the monitors file, which can still be dry run. A monitor that fails returns its message beside the events it had listed. Each listed event carries its `message`, the plain text of the notification as the delivery worker builds it, even in a dry run, which still stores and sends nothing; an event with no text omits it, and a text that cannot be built omits it and carries `message_error` instead. It is the same tool as the one of `investments_br`, and the implementation is shared in `pkg`.

## [0.7.0](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.7.0) feat: crypto support

### feat

- **(crypto)** major cryptocurrencies are tracked next to stocks. Register one with `add_instrument` as `instrument_type` `CRYPTO`, the symbol being the Tiingo pair (for example `BTCUSD`) and the exchange `CRYPTO`. Quotes come from the Tiingo crypto endpoint, and adding purchases backfills the full price history in 4000-day windows. Crypto trades never move the portfolio cash, and a crypto trade's effective date is its UTC execution date. **Upgrade note:** a migration widens the `instruments` type check.
- **(portfolio)** `get_portfolio` adds `stocks_value_usd`, `crypto_value_usd` and `stocks_equity_usd` next to the total securities value and account equity. `get_value_history` adds the `stocks` and `stocks_equity` series when the range holds crypto.
- **(monitors)** portfolio-level monitors and allocation judge the stocks only. Per-instrument monitors (price target, volatility, instrument drawdown and high) work on crypto. A crypto ticker in an allocation group is reported as unregistered.
- **(snapshots)** the session date is the latest price date of the non-crypto instruments, so weekend crypto bars neither complete nor break a snapshot.

## [0.6.3](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.6.3) build: shared pkg module

### build

- **(pkg)** decimal numbers, the invalid-input error, durations, the scheduler, the file loader, the Postgres connection and migration runner, the events outbox with its worker and store, the notification channels, configuration and handler source, the monitor framework and settings, the updates log, list limits, tool helpers and the server skeleton move to the shared module `pkg`, which the new `investments_br` server also uses. The image is built from the repository root (`context: .`, `file: investments_us/Dockerfile`) with only this server and `pkg` in the context. No behaviour change.

## [0.6.2](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.6.2) fix: log the version at startup

### fix

- **(logging)** the server logs `investments-mcp starting` with its `version` as the first line, before the configuration is loaded, as the `bench`, `keys` and `postgres` servers do. The version was only reported to MCP clients.

## [0.6.1](https://github.com/rthomazel/mcp/releases/tag/investments_us/v0.6.1) misc: rename to investments_us

### misc

- **(release)** the project is now `investments_us`: the directory, the Go module `github.com/rthomazel/mcp/investments_us`, the release tags `investments_us/vX.Y.Z` and the image `ghcr.io/rthomazel/mcp/investments_us`. **Upgrade note:** pull `ghcr.io/rthomazel/mcp/investments_us` instead of `ghcr.io/rthomazel/mcp/investments`, which stops receiving releases. The binary, environment variables, database and MCP tools are unchanged.

## [0.6.0](https://github.com/rthomazel/mcp/releases/tag/investments/v0.6.0) feat: note on price targets

### feat

- **(monitors)** each target of `price.target` takes an optional `note`, the reason the target exists. It is sent as the last line of the `notification.price.target` message and documents the monitors file. Targets without a note are announced as before.

## [0.5.0](https://github.com/rthomazel/mcp/releases/tag/investments/v0.5.0) feat: eight new monitors, durations and configurable run times

### feat

- **(monitors)** `portfolio.ath` announces a new all-time high of the securities value, at most once per `interval` (15 days by default), as `notification.portfolio.ath`.
- **(monitors)** `portfolio.movement` announces a move of the securities value over a `window` (1 day by default) that prices alone explain, apart from trades, when it reaches `variation_pct`, in `direction` up, down or both, as `notification.portfolio.movement`. The message names the largest gainers and losers.
- **(monitors)** `allocation.drift` announces each time a group of instruments (`groups` with `instruments`, `min_pct`, `max_pct`) leaves its allocation band, once per stay outside it, as `notification.allocation.drift`.
- **(monitors)** `price.volatility` announces an instrument's price move over a `window` that is at least `variation_std_dev` standard deviations of its usual moves over a `lookback` (3 months by default), spaced by `interval`, as `notification.price.volatility`. Adjusted closes, and at least 20 moves in the look-back.
- **(monitors)** `price.target` announces a target `price` of an `instrument` when the latest daily unadjusted low to high range holds it, once, and again after a year if the price is in range then, as `notification.price.target`.
- **(monitors)** `instrument.drawdown` and `instrument.ath` do for an instrument's adjusted closes what `portfolio.drawdown` and `portfolio.ath` do for the securities value, as `notification.instrument.drawdown` and `notification.instrument.ath`. `instruments` is a list of tickers or `held`, every instrument held on the latest snapshot date.
- **(config)** durations in monitor settings are written with a unit, `h`, `d`, `w`, `mo` or `y`, for example `15d` or `1mo`. A bare number is rejected, and so is a span shorter than a day. Settings may also be lists and mappings.
- **(config)** the times of the daily jobs are server configuration: `INVESTMENTS_MCP_PRICE_REFRESH_RUN_TIMES` (a comma separated list, `06:00,20:30` by default) and `INVESTMENTS_MCP_MONITORS_RUN_TIME` (one time shared by every monitor, `07:00` by default), in the market timezone. The defaults are the previous fixed times.
- **(docs)** sample routing for every event type in the notifications spec and a sample monitors file with every monitor in the monitors configuration spec.

### fix

- **(notifications)** percentages in messages are rounded to one decimal and dollar amounts to cents in the renderers, never before, so the stored event keeps the exact figure. The portfolio drawdown message previously printed the raw percentage and shortens its note.
- **(notifications)** the portfolio drawdown message rounds its two securities values to the whole dollar.

### misc

- **(deps)** update `go.yaml.in/yaml/v3` to v3.0.6 and drop the unused `github.com/stretchr/objx` requirement.
- **(store)** the read models the monitors use move out of the generic store into a `MonitorStore`. Mocks are generated, so run `./run mocks` after pulling.

## [0.4.0](https://github.com/rthomazel/mcp/releases/tag/investments/v0.4.0) feat: monitors configuration and portfolio drawdown monitor

### feat

- **(monitors)** a separate monitors YAML file (`INVESTMENTS_MCP_MONITORS_CONFIG_FILE`) turns each monitor on or off with `disabled` and carries its settings; a monitor with no entry does not run. **Upgrade note:** the snapshot-incomplete monitor is now `snapshot.incomplete` and stops announcing until the file has an entry for it. The notifications and monitors files are loaded by a shared file loader and validated independently.
- **(monitors)** `portfolio.drawdown` announces, once per stay, each multiple of `increment_pct` the securities value falls below its all-time high, as `notification.portfolio.drawdown` with the peak and current values. Recovering above a level and falling back announces it again. Changes in value, not returns.

## [0.3.0](https://github.com/rthomazel/mcp/releases/tag/investments/v0.3.0) feat: notification outbox, monitors and Telegram channel

### feat

- **(notifications)** outbox of events with per-handler retries, exponential backoff and give-up after 10 failures; notifications routed through a versioned YAML file (`INVESTMENTS_MCP_NOTIFICATIONS_CONFIG_FILE`) to Telegram or a stub channel, by category. A 07:00 New York monitor announces a latest price date without a completed snapshot once per date. `get_status` lists events given up on and expired ones; `remove_event` clears them. Adds the `events` table and promotes `go.yaml.in/yaml/v3` to a direct dependency.

### build

- **(container)** add OCI image labels (`org.opencontainers.image.title`, `source`, `version`, `revision`) to the runtime image. The release workflow passes `VERSION` and `REVISION` (commit SHA) as build args, so `docker image inspect` shows which release is running; local builds report `local` / `unknown`.

## [0.2.1](https://github.com/rthomazel/mcp/releases/tag/investments/v0.2.1) build: tidy go.mod; remove local lint

### build

- [`0e9e933`](https://github.com/rthomazel/mcp/commit/0e9e933) **(go.mod)** drop the unused indirect requirement `github.com/stretchr/objx` v0.5.3 (`go mod tidy`). Already on Go 1.27.4, so the weekly update changed nothing else.

### misc

- **(dev)** remove `./run lint`; golangci-lint runs in CI only, pinned in the PR workflow and bumped by the weekly Go update.

## [0.2.0](https://github.com/rthomazel/mcp/releases/tag/investments/v0.2.0) feat: cash, position P&L, status and value history

### feat

- **(cash)** explicit cash: `add_cash_transaction`, `list_cash_transactions` and `get_cash`, daily cash snapshots written with the securities snapshot, and account equity and buying power in `get_portfolio`. Record an opening balance first; cash is reported only from its date. Migration `cash`.
- **(pnl)** average-cost position P&L in `get_portfolio`: cost, unrealized and realized P&L, dividends, tax and fees, closed positions and totals. `add_transaction` takes an optional `fee`. Migration `trade_fee`.
- **(status)** `get_status` aggregates price freshness of held instruments, snapshot coverage and unresolved failed runs into one verdict.
- **(history)** `get_value_history` returns the securities value and account equity over a date range with `window_days` spacing, all-time high, drawdown, change over the range and net contributions. Changes in value, not returns.

### fix

- **(container)** pin `mcp-proxy` to 0.15.0 and allow the `mcpinvestments` Host header in mcp-proxy (`INVESTMENTS_MCP_ALLOWED_HOST` to override), so LiteLLM health checks stop failing with "Invalid Host header".

## [0.1.0](https://github.com/rthomazel/mcp/releases/tag/investments/v0.1.0) feat: first release

### ci

- **(release)** pushing a tag `investments/vX.Y.Z` builds and publishes `ghcr.io/rthomazel/mcp/investments:X.Y.Z` and `:latest` for linux/amd64 and linux/arm64.

### feat

- **(mcp)** eleven agent tools: add and list instruments, add and list transactions, positions, portfolio valuation, stored prices, price refresh, snapshots, snapshot rebuild and the updates log (stage 6). The refresh and the daily job now cover only held instruments, and opening a position fetches its prices right away.
- **(snapshots)** daily job inside the server (06:00 and 20:30 Eastern) that refreshes prices and writes idempotent, all-or-nothing daily snapshots, the updates log, and atomic snapshot rebuilds (stage 5). No agent tools yet.
- **(market data)** Tiingo price provider behind the provider-independent boundary, price storage with revised-day upserts, and a refresher with full-history backfill on registration (stage 4). Requires `INVESTMENTS_MCP_TIINGO_API_KEY`.
- **(foundations)** project structure, configuration, Postgres store and embedded migrations (stage 1).
- **(ledger)** instrument registry and transaction ledger with long-only validation and per-instrument write serialization (stage 2).
- **(valuation)** position reconstruction, securities valuation and allocation, with missing and stale price handling (stage 3).
