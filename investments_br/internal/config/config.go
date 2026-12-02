package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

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
	// QueryTimeout is the deadline of the tools that read or write the database only.
	QueryTimeout time.Duration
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
		QueryTimeout:         30 * time.Second,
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
		"STALE_PRICE_DAYS": &cfg.StalePriceDays, "STALE_REPORT_DAYS": &cfg.StaleReportDays,
		"SNAPSHOT_LOOKBACK_DAYS": &cfg.SnapshotLookbackDays,
	} {
		if err := readPositiveInt(name, field); err != nil {
			return nil, err
		}
	}

	if err := readQueryTimeout(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// readQueryTimeout overrides the query timeout when its variable is set.
func readQueryTimeout(cfg *Config) error {
	v := os.Getenv("QUERY_TIMEOUT")
	if v == "" {
		return nil
	}

	timeout, err := time.ParseDuration(v)
	if err != nil {
		return fmt.Errorf("parsing QUERY_TIMEOUT: %w", err)
	}

	if timeout <= 0 {
		return fmt.Errorf("QUERY_TIMEOUT must be positive, got %s", v)
	}

	cfg.QueryTimeout = timeout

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
