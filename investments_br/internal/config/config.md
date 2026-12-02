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
12. QueryTimeout Duration, the deadline of the tools that read or write the database only

Every tunable has a default, so only the DSN is required. The defaults live here and nowhere else; the packages that use a value take it as a parameter and hold no default. Later stages add their settings here.

# Functions

## Defaults() Config

Return the configuration with every default and no required value: MarketTimezone America/Sao_Paulo, RatesRunTimes 08:00, RatesHistoryStart 2018-01-01, PricesRunTimes 19:00, no BrapiToken, SnapshotRunTimes 20:00, SnapshotLookbackDays 7, no TaxRulesFile, StalePriceDays 5, StaleReportDays 10, QueryTimeout 30 seconds. Tests use it to get the same values the server runs with.

## Load() (\*Config, error)

1. Start from Defaults.
2. Read DSN.
3. Read MARKET_TIMEZONE, optional.
4. Check the timezone is known.
5. Read RATES_RUN_TIMES (HH:MM, comma separated) and RATES_HISTORY_START (YYYY-MM-DD), optional.
6. Read BRAPI_TOKEN and PRICES_RUN_TIMES (HH:MM, comma separated), optional.
7. Read SNAPSHOT_RUN_TIMES (HH:MM, comma separated) and TAX_RULES_FILE, optional.
8. Read STALE_PRICE_DAYS, STALE_REPORT_DAYS and SNAPSHOT_LOOKBACK_DAYS, optional, integers of at least 1.
9. Read QUERY_TIMEOUT (a Go duration such as 30s), optional, positive.

#### Errors

- **2.** if the DSN is empty, return an error naming the variable.
- **4.** if the timezone is unknown, return the wrapped error naming the variable.
- **5, 6, 7, 8, 9.** if a value does not parse, or a number is under 1 or a duration is not positive, return an error naming the variable.
