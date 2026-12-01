package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	t.Run("requires the dsn", func(t *testing.T) {
		t.Setenv("INVESTMENTS_BR_MCP_DSN", "")

		_, err := Load()
		require.ErrorContains(t, err, "INVESTMENTS_BR_MCP_DSN is required")
	})

	t.Run("defaults", func(t *testing.T) {
		t.Setenv("INVESTMENTS_BR_MCP_DSN", "postgres://x")
		t.Setenv("INVESTMENTS_BR_MCP_MARKET_TIMEZONE", "")

		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, Config{DSN: "postgres://x", MarketTimezone: "America/Sao_Paulo"}, *cfg)
	})

	t.Run("overrides the timezone", func(t *testing.T) {
		t.Setenv("INVESTMENTS_BR_MCP_DSN", "postgres://x")
		t.Setenv("INVESTMENTS_BR_MCP_MARKET_TIMEZONE", "UTC")

		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, "UTC", cfg.MarketTimezone)
	})

	t.Run("rejects an unknown timezone", func(t *testing.T) {
		t.Setenv("INVESTMENTS_BR_MCP_DSN", "postgres://x")
		t.Setenv("INVESTMENTS_BR_MCP_MARKET_TIMEZONE", "Mars/Olympus")

		_, err := Load()
		require.ErrorContains(t, err, "INVESTMENTS_BR_MCP_MARKET_TIMEZONE")
	})
}
