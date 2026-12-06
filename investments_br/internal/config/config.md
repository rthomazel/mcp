# Types

## Config

1. DSN string
2. MarketTimezone string, the IANA zone of the B3 trading day, used to name today's date and to schedule the rates job
3. RatesRunTimes []ClockTime, the times of day the rates job runs, ascending, in the market timezone
4. RatesHistoryStart Date, the first date of rate history loaded
5. PricesRunTimes []ClockTime, the times of day the price job runs, ascending, in the market timezone
6. BrapiToken string, the key brapi reads as a bearer token, empty to send none
7. SnapshotRunTimes []ClockTime, the times of day the snapshot job runs, ascending, in the market timezone
8. SnapshotLookbackDays int, the calendar days before the newest snapshot each run values again
9. TaxRulesFile string, the path of a file replacing the default tax rules, empty for the defaults
10. StalePriceDays int, the age in days of a price or quota past which a value is flagged
11. StaleReportDays int, the age in days of a reported value past which a value is flagged
12. StaleRateDays int, how many days old the latest rate of a daily index may be before the business days after it count as missing rates
12. QueryTimeout Duration, the deadline of the tools that read or write the database only
13. NotificationsConfigFile string and MonitorsConfigFile string, the paths of the notifications and monitors files, empty for notifications unconfigured and no monitor
14. TelegramBotToken string, the bot token of the Telegram channel
15. MonitorsRunTime ClockTime, the time of day every monitor runs, in the market timezone
16. MonitorTimeout Duration, the deadline of one monitor run
17. ForeignCurrency string, USD, EUR or NONE: the currency amounts in messages are also shown in
18. TiingoAPIKey string, the key of the rate of the foreign currency; without it none is shown
19. EventMaxFailures int, EventBackoffBase Duration, EventMaxAge Duration and EventRetention Duration, the outbox policy
20. WorkerPollInterval Duration, WorkerPruneInterval Duration, WorkerBatchLimit int and WorkerHandlerTimeout Duration, the events worker's tunables

Every tunable has a default, so only the DSN is required. The defaults live here and nowhere else; the packages that use a value take it as a parameter and hold no default. Later stages add their settings here.

# Functions

## Defaults() Config

Return the configuration with every default and no required value: MarketTimezone America/Sao_Paulo, RatesRunTimes 08:00, RatesHistoryStart 2018-01-01, PricesRunTimes 19:00, no BrapiToken, SnapshotRunTimes 20:00, SnapshotLookbackDays 7, no TaxRulesFile, StalePriceDays 5, StaleReportDays 10, StaleRateDays 3, QueryTimeout 30 seconds, MonitorsRunTime 09:00, MonitorTimeout 2 minutes, ForeignCurrency USD, 10 event failures, a 30 second backoff base, 7 days of event age, a year of retention, a 30 second poll, a 24 hour prune, a batch of 100 and a 30 second handler timeout. Tests use it to get the same values the server runs with.

## Load() (\*Config, error)

1. Start from Defaults.
2. Read DSN.
3. Read MARKET_TIMEZONE, optional.
4. Check the timezone is known.
5. Read RATES_RUN_TIMES (HH:MM, comma separated) and RATES_HISTORY_START (YYYY-MM-DD), optional.
6. Read BRAPI_TOKEN and PRICES_RUN_TIMES (HH:MM, comma separated), optional.
7. Read SNAPSHOT_RUN_TIMES (HH:MM, comma separated) and TAX_RULES_FILE, optional.
8. Read STALE_PRICE_DAYS, STALE_REPORT_DAYS, STALE_RATE_DAYS and SNAPSHOT_LOOKBACK_DAYS, optional, integers of at least 1.
9. Read QUERY_TIMEOUT, MONITOR_TIMEOUT, EVENT_BACKOFF_BASE, EVENT_MAX_AGE, EVENT_RETENTION, WORKER_POLL_INTERVAL, WORKER_PRUNE_INTERVAL and WORKER_HANDLER_TIMEOUT (Go durations such as 30s or 168h), optional, positive; and EVENT_MAX_FAILURES and WORKER_BATCH_LIMIT with the integers of step 8.
10. Read NOTIFICATIONS_CONFIG_FILE, MONITORS_CONFIG_FILE, TELEGRAM_BOT_TOKEN and TIINGO_API_KEY, optional, as they are; MONITORS_RUN_TIME (HH:MM), optional; and FOREIGN_CURRENCY, optional, USD, EUR or NONE in any case.

#### Errors

- **2.** if the DSN is empty, return an error naming the variable.
- **4.** if the timezone is unknown, return the wrapped error naming the variable.
- **5, 6, 7, 8, 9, 10.** if a value does not parse, or a number is under 1, a duration is not positive or the currency is another, return an error naming the variable.
