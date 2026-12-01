package config

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// Config is the server configuration. Every tunable has a default, so only the
// required values need to be provided.
type Config struct {
	DSN string
	// MarketTimezone is the IANA zone of the B3 trading day, used to name today's date.
	MarketTimezone string
}

// Defaults returns the configuration with every default and no required value.
func Defaults() Config {
	return Config{MarketTimezone: "America/Sao_Paulo"}
}

// Load reads the configuration from INVESTMENTS_BR_MCP_* environment variables.
func Load() (*Config, error) {
	cfg := Defaults()
	cfg.DSN = os.Getenv("INVESTMENTS_BR_MCP_DSN")

	if cfg.DSN == "" {
		return nil, errors.New("INVESTMENTS_BR_MCP_DSN is required")
	}

	if v := os.Getenv("INVESTMENTS_BR_MCP_MARKET_TIMEZONE"); v != "" {
		cfg.MarketTimezone = v
	}

	if _, err := time.LoadLocation(cfg.MarketTimezone); err != nil {
		return nil, fmt.Errorf("loading INVESTMENTS_BR_MCP_MARKET_TIMEZONE %q: %w", cfg.MarketTimezone, err)
	}

	return &cfg, nil
}
