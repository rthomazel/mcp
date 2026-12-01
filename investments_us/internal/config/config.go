package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

// Config is the server configuration. Every tunable has a default, so only the
// required values need to be provided.
type Config struct {
	DSN            string
	QueryTimeout   time.Duration
	StalePriceDays int
	TiingoAPIKey   string // server-side secret, never logged or returned

	// NotificationsConfigFile is the path of the notifications YAML file; empty means unconfigured.
	NotificationsConfigFile string
	// MonitorsConfigFile is the path of the monitors YAML file; empty means no file, so no monitor runs.
	MonitorsConfigFile string
	// TelegramBotToken is a server-side secret, never logged or returned; empty means Telegram is unconfigured.
	TelegramBotToken string

	// MarketTimezone is the IANA zone of the market day, shared by the price refresh job, the monitors and today's date.
	MarketTimezone string
	// PriceRefreshRunTimes are the times of day the price refresh job runs, ascending, in the market timezone.
	PriceRefreshRunTimes []domain.ClockTime
	// MonitorsRunTime is the time of day every monitor runs, in the market timezone.
	MonitorsRunTime domain.ClockTime
	// MaxHistoryPoints is the most points one value history query returns.
	MaxHistoryPoints int

	// EventMaxFailures is the failed attempts after which an event is given up on.
	EventMaxFailures int
	// EventBackoffBase is the delay after the first failure; each further failure doubles it.
	EventBackoffBase time.Duration
	// EventMaxAge is how long after it was recorded an event is still considered for handling.
	EventMaxAge time.Duration
	// EventRetention is how long after it was fully handled an event is kept.
	EventRetention time.Duration

	// WorkerPollInterval is how often the events worker looks for due events.
	WorkerPollInterval time.Duration
	// WorkerPruneInterval is how often the events worker prunes handled events.
	WorkerPruneInterval time.Duration
	// WorkerBatchLimit is the events taken per pass.
	WorkerBatchLimit int
	// WorkerHandlerTimeout is the deadline for one handler call.
	WorkerHandlerTimeout time.Duration
	// MonitorTimeout is the deadline for one monitor run.
	MonitorTimeout time.Duration
}

// Defaults returns the configuration with every default and no required value.
func Defaults() Config {
	return Config{
		QueryTimeout:         30 * time.Second,
		StalePriceDays:       5,
		MarketTimezone:       "America/New_York",
		PriceRefreshRunTimes: []domain.ClockTime{{Hour: 6}, {Hour: 20, Minute: 30}},
		MonitorsRunTime:      domain.ClockTime{Hour: 7},
		MaxHistoryPoints:     1000,
		EventMaxFailures:     10,
		EventBackoffBase:     30 * time.Second,
		EventMaxAge:          7 * 24 * time.Hour,
		EventRetention:       365 * 24 * time.Hour,
		WorkerPollInterval:   30 * time.Second,
		WorkerPruneInterval:  24 * time.Hour,
		WorkerBatchLimit:     100,
		WorkerHandlerTimeout: 30 * time.Second,
		MonitorTimeout:       2 * time.Minute,
	}
}

// Load reads the configuration from INVESTMENTS_MCP_* environment variables.
func Load() (*Config, error) {
	cfg := Defaults()
	cfg.DSN = os.Getenv("INVESTMENTS_MCP_DSN")
	cfg.TiingoAPIKey = os.Getenv("INVESTMENTS_MCP_TIINGO_API_KEY")
	cfg.NotificationsConfigFile = os.Getenv("INVESTMENTS_MCP_NOTIFICATIONS_CONFIG_FILE")
	cfg.MonitorsConfigFile = os.Getenv("INVESTMENTS_MCP_MONITORS_CONFIG_FILE")
	cfg.TelegramBotToken = os.Getenv("INVESTMENTS_MCP_TELEGRAM_BOT_TOKEN")

	if cfg.DSN == "" {
		return nil, errors.New("INVESTMENTS_MCP_DSN is required")
	}

	if cfg.TiingoAPIKey == "" {
		return nil, errors.New("INVESTMENTS_MCP_TIINGO_API_KEY is required")
	}

	if v := os.Getenv("INVESTMENTS_MCP_MARKET_TIMEZONE"); v != "" {
		cfg.MarketTimezone = v
	}

	if err := readRunTimes(&cfg); err != nil {
		return nil, err
	}

	durations := []struct {
		name  string
		field *time.Duration
	}{
		{"INVESTMENTS_MCP_QUERY_TIMEOUT", &cfg.QueryTimeout},
		{"INVESTMENTS_MCP_EVENT_BACKOFF_BASE", &cfg.EventBackoffBase},
		{"INVESTMENTS_MCP_EVENT_MAX_AGE", &cfg.EventMaxAge},
		{"INVESTMENTS_MCP_EVENT_RETENTION", &cfg.EventRetention},
		{"INVESTMENTS_MCP_WORKER_POLL_INTERVAL", &cfg.WorkerPollInterval},
		{"INVESTMENTS_MCP_WORKER_PRUNE_INTERVAL", &cfg.WorkerPruneInterval},
		{"INVESTMENTS_MCP_WORKER_HANDLER_TIMEOUT", &cfg.WorkerHandlerTimeout},
		{"INVESTMENTS_MCP_MONITOR_TIMEOUT", &cfg.MonitorTimeout},
	}

	for _, d := range durations {
		if err := readDuration(d.name, d.field); err != nil {
			return nil, err
		}
	}

	integers := []struct {
		name  string
		field *int
	}{
		{"INVESTMENTS_MCP_STALE_PRICE_DAYS", &cfg.StalePriceDays},
		{"INVESTMENTS_MCP_MAX_HISTORY_POINTS", &cfg.MaxHistoryPoints},
		{"INVESTMENTS_MCP_EVENT_MAX_FAILURES", &cfg.EventMaxFailures},
		{"INVESTMENTS_MCP_WORKER_BATCH_LIMIT", &cfg.WorkerBatchLimit},
	}

	for _, i := range integers {
		if err := readPositiveInt(i.name, i.field); err != nil {
			return nil, err
		}
	}

	return &cfg, nil
}

// readRunTimes overrides the price refresh and monitor run times with the
// HH:MM values of their variables, when set.
func readRunTimes(cfg *Config) error {
	if v := os.Getenv("INVESTMENTS_MCP_PRICE_REFRESH_RUN_TIMES"); v != "" {
		times, err := domain.ParseClockTimes(v)
		if err != nil {
			return fmt.Errorf("parsing INVESTMENTS_MCP_PRICE_REFRESH_RUN_TIMES: %w", err)
		}

		cfg.PriceRefreshRunTimes = times
	}

	if v := os.Getenv("INVESTMENTS_MCP_MONITORS_RUN_TIME"); v != "" {
		clock, err := domain.ParseClockTime(v)
		if err != nil {
			return fmt.Errorf("parsing INVESTMENTS_MCP_MONITORS_RUN_TIME: %w", err)
		}

		cfg.MonitorsRunTime = clock
	}

	return nil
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
