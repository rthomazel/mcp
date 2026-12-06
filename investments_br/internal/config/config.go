package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/scheduler"
)

// Config is the server configuration. Every tunable has a default, so only the
// required values need to be provided.
type Config struct {
	DSN string
	// MarketTimezone is the IANA zone of the B3 trading day, used to name today's date.
	MarketTimezone string
	// RatesRunTimes are the times of day the rates job runs, ascending, in the market timezone.
	RatesRunTimes []scheduler.ClockTime
	// RatesHistoryStart is the first date of rate history loaded.
	RatesHistoryStart decimal.Date
	// PricesRunTimes are the times of day the price job runs, ascending, in the market timezone.
	PricesRunTimes []scheduler.ClockTime
	// BrapiToken is the key brapi reads as a bearer token; empty sends none.
	BrapiToken string
	// SnapshotRunTimes are the times of day the snapshot job runs, ascending, in the market timezone.
	SnapshotRunTimes []scheduler.ClockTime
	// SnapshotLookbackDays is how many calendar days before the newest snapshot each run values again.
	SnapshotLookbackDays int
	// TaxRulesFile is the path of a tax rules file replacing the default rules; empty keeps the defaults.
	TaxRulesFile string
	// StalePriceDays is the age in days of a price or quota past which a value is flagged.
	StalePriceDays int
	// StaleReportDays is the age in days of a reported value past which a value is flagged.
	StaleReportDays int
	// StaleRateDays is how many days old the latest rate of a daily index may be before the business days after it count
	// as missing rates.
	StaleRateDays int
	// QueryTimeout is the deadline of the tools that read or write the database only.
	QueryTimeout time.Duration

	// NotificationsConfigFile and MonitorsConfigFile are the paths of the notifications and monitors files; empty
	// leaves notifications unconfigured and runs no monitor.
	NotificationsConfigFile string
	MonitorsConfigFile      string
	// TelegramBotToken is the bot token of the Telegram channel.
	TelegramBotToken string
	// MonitorsRunTime is the time of day every monitor runs, in the market timezone.
	MonitorsRunTime scheduler.ClockTime
	// MonitorTimeout is the deadline of one monitor run.
	MonitorTimeout time.Duration
	// DisplayCurrency is the currency amounts in messages are also shown in: USD, EUR or NONE.
	DisplayCurrency string
	// TiingoAPIKey is the key of the foreign exchange rates; without it the display currency is not shown.
	TiingoAPIKey string

	// EventMaxFailures is the failed attempts after which an event is given up on.
	EventMaxFailures int
	// EventBackoffBase is the delay after the first failure; each further failure doubles it.
	EventBackoffBase time.Duration
	// EventMaxAge is how long after it was recorded an event is still considered for handling.
	EventMaxAge time.Duration
	// EventRetention is how long a fully handled event is kept.
	EventRetention time.Duration
	// WorkerPollInterval, WorkerPruneInterval, WorkerBatchLimit and WorkerHandlerTimeout tune the events worker.
	WorkerPollInterval   time.Duration
	WorkerPruneInterval  time.Duration
	WorkerBatchLimit     int
	WorkerHandlerTimeout time.Duration
}

// Defaults returns the configuration with every default and no required value.
func Defaults() Config {
	return Config{
		MarketTimezone:       "America/Sao_Paulo",
		RatesRunTimes:        []scheduler.ClockTime{{Hour: 8}},
		RatesHistoryStart:    time.Date(2018, time.January, 1, 0, 0, 0, 0, time.UTC),
		PricesRunTimes:       []scheduler.ClockTime{{Hour: 19}},
		SnapshotRunTimes:     []scheduler.ClockTime{{Hour: 20}},
		SnapshotLookbackDays: 7,
		StalePriceDays:       5,
		StaleReportDays:      10,
		StaleRateDays:        3,
		QueryTimeout:         30 * time.Second,
		MonitorsRunTime:      scheduler.ClockTime{Hour: 9},
		MonitorTimeout:       2 * time.Minute,
		DisplayCurrency:      domain.CurrencyUSD,
		EventMaxFailures:     10,
		EventBackoffBase:     30 * time.Second,
		EventMaxAge:          7 * 24 * time.Hour,
		EventRetention:       365 * 24 * time.Hour,
		WorkerPollInterval:   30 * time.Second,
		WorkerPruneInterval:  24 * time.Hour,
		WorkerBatchLimit:     100,
		WorkerHandlerTimeout: 30 * time.Second,
	}
}

// Load reads the configuration from * environment variables.
func Load() (*Config, error) {
	cfg := Defaults()
	cfg.DSN = os.Getenv("DSN")

	if cfg.DSN == "" {
		return nil, errors.New("DSN is required")
	}

	if v := os.Getenv("MARKET_TIMEZONE"); v != "" {
		cfg.MarketTimezone = v
	}

	if _, err := time.LoadLocation(cfg.MarketTimezone); err != nil {
		return nil, fmt.Errorf("loading MARKET_TIMEZONE %q: %w", cfg.MarketTimezone, err)
	}

	if err := readRates(&cfg); err != nil {
		return nil, err
	}

	if err := readPrices(&cfg); err != nil {
		return nil, err
	}

	if err := readSnapshots(&cfg); err != nil {
		return nil, err
	}

	for name, field := range map[string]*int{
		"STALE_PRICE_DAYS": &cfg.StalePriceDays, "STALE_REPORT_DAYS": &cfg.StaleReportDays, "STALE_RATE_DAYS": &cfg.StaleRateDays,
		"SNAPSHOT_LOOKBACK_DAYS": &cfg.SnapshotLookbackDays, "EVENT_MAX_FAILURES": &cfg.EventMaxFailures,
		"WORKER_BATCH_LIMIT": &cfg.WorkerBatchLimit,
	} {
		if err := readPositiveInt(name, field); err != nil {
			return nil, err
		}
	}

	for name, field := range map[string]*time.Duration{
		"QUERY_TIMEOUT": &cfg.QueryTimeout, "MONITOR_TIMEOUT": &cfg.MonitorTimeout,
		"EVENT_BACKOFF_BASE": &cfg.EventBackoffBase, "EVENT_MAX_AGE": &cfg.EventMaxAge,
		"EVENT_RETENTION": &cfg.EventRetention, "WORKER_POLL_INTERVAL": &cfg.WorkerPollInterval,
		"WORKER_PRUNE_INTERVAL": &cfg.WorkerPruneInterval, "WORKER_HANDLER_TIMEOUT": &cfg.WorkerHandlerTimeout,
	} {
		if err := readDuration(name, field); err != nil {
			return nil, err
		}
	}

	if err := readNotifications(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// readDuration overrides *field with the positive duration in the variable, when set.
func readDuration(name string, field *time.Duration) error {
	v := os.Getenv(name)
	if v == "" {
		return nil
	}

	value, err := time.ParseDuration(v)
	if err != nil {
		return fmt.Errorf("parsing %s: %w", name, err)
	}

	if value <= 0 {
		return fmt.Errorf("%s must be positive, got %s", name, v)
	}

	*field = value

	return nil
}

// readNotifications reads the files, the Telegram token, the monitors run time, the display currency and the key of
// its rate.
func readNotifications(cfg *Config) error {
	cfg.NotificationsConfigFile = os.Getenv("NOTIFICATIONS_CONFIG_FILE")
	cfg.MonitorsConfigFile = os.Getenv("MONITORS_CONFIG_FILE")
	cfg.TelegramBotToken = os.Getenv("TELEGRAM_BOT_TOKEN")
	cfg.TiingoAPIKey = os.Getenv("TIINGO_API_KEY")

	if v := os.Getenv("MONITORS_RUN_TIME"); v != "" {
		clock, err := scheduler.ParseClockTime(v)
		if err != nil {
			return fmt.Errorf("parsing MONITORS_RUN_TIME: %w", err)
		}

		cfg.MonitorsRunTime = clock
	}

	if v := strings.ToUpper(strings.TrimSpace(os.Getenv("DISPLAY_CURRENCY"))); v != "" {
		if !slices.Contains([]string{domain.CurrencyUSD, domain.CurrencyEUR, domain.CurrencyNone}, v) {
			return fmt.Errorf("DISPLAY_CURRENCY must be USD, EUR or NONE, got %q", os.Getenv("DISPLAY_CURRENCY"))
		}

		cfg.DisplayCurrency = v
	}

	return nil
}

// readRates overrides the rates run times and history start when their variables are set.
func readRates(cfg *Config) error {
	if v := os.Getenv("RATES_RUN_TIMES"); v != "" {
		times, err := scheduler.ParseClockTimes(v)
		if err != nil {
			return fmt.Errorf("parsing RATES_RUN_TIMES: %w", err)
		}

		cfg.RatesRunTimes = times
	}

	if v := os.Getenv("RATES_HISTORY_START"); v != "" {
		start, err := time.Parse(time.DateOnly, v)
		if err != nil {
			return fmt.Errorf("parsing RATES_HISTORY_START: %w", err)
		}

		cfg.RatesHistoryStart = start
	}

	return nil
}

// readPrices overrides the price run times and reads the brapi token when their variables are set.
func readPrices(cfg *Config) error {
	cfg.BrapiToken = os.Getenv("BRAPI_TOKEN")

	if v := os.Getenv("PRICES_RUN_TIMES"); v != "" {
		times, err := scheduler.ParseClockTimes(v)
		if err != nil {
			return fmt.Errorf("parsing PRICES_RUN_TIMES: %w", err)
		}

		cfg.PricesRunTimes = times
	}

	return nil
}

// readSnapshots overrides the snapshot run times and reads the tax rules file when their variables are set.
func readSnapshots(cfg *Config) error {
	cfg.TaxRulesFile = os.Getenv("TAX_RULES_FILE")

	if v := os.Getenv("SNAPSHOT_RUN_TIMES"); v != "" {
		times, err := scheduler.ParseClockTimes(v)
		if err != nil {
			return fmt.Errorf("parsing SNAPSHOT_RUN_TIMES: %w", err)
		}

		cfg.SnapshotRunTimes = times
	}

	return nil
}

// readPositiveInt overrides *field with the integer of at least 1 in the variable, when set.
func readPositiveInt(name string, field *int) error {
	v := os.Getenv(name)
	if v == "" {
		return nil
	}

	value, err := strconv.Atoi(v)
	if err != nil {
		return fmt.Errorf("parsing %s: %w", name, err)
	}

	if value < 1 {
		return fmt.Errorf("%s must be at least 1, got %s", name, v)
	}

	*field = value

	return nil
}
