package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/scheduler"
)

func TestLoad(t *testing.T) {
	t.Run("requires the dsn", func(t *testing.T) {
		t.Setenv("DSN", "")

		_, err := Load()
		require.ErrorContains(t, err, "DSN is required")
	})

	t.Run("defaults", func(t *testing.T) {
		t.Setenv("DSN", "postgres://x")
		t.Setenv("MARKET_TIMEZONE", "")

		cfg, err := Load()
		require.NoError(t, err)
		want := Defaults()
		want.DSN = "postgres://x"
		require.Equal(t, want, *cfg)
		require.Equal(t, []scheduler.ClockTime{{Hour: 8}}, cfg.RatesRunTimes)
		require.Equal(t, "2018-01-01", cfg.RatesHistoryStart.Format("2006-01-02"))
		require.Equal(t, []scheduler.ClockTime{{Hour: 19}}, cfg.PricesRunTimes)
		require.Empty(t, cfg.BrapiToken)
		require.Equal(t, []scheduler.ClockTime{{Hour: 20}}, cfg.SnapshotRunTimes)
		require.Equal(t, 7, cfg.SnapshotLookbackDays)
		require.Empty(t, cfg.TaxRulesFile)
		require.Equal(t, 5, cfg.StalePriceDays)
		require.Equal(t, 3, cfg.StaleRateDays)
		require.Equal(t, 10, cfg.StaleReportDays)
		require.Equal(t, 30*time.Second, cfg.QueryTimeout)
		require.Equal(t, scheduler.ClockTime{Hour: 9}, cfg.MonitorsRunTime)
		require.Equal(t, "USD", cfg.ForeignCurrency)
		require.Equal(t, 10, cfg.EventMaxFailures)
		require.Equal(t, 365*24*time.Hour, cfg.EventRetention)
		require.Empty(t, cfg.MonitorsConfigFile)
	})

	t.Run("overrides the timezone", func(t *testing.T) {
		t.Setenv("DSN", "postgres://x")
		t.Setenv("MARKET_TIMEZONE", "UTC")

		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, "UTC", cfg.MarketTimezone)
	})

	t.Run("reads the price settings", func(t *testing.T) {
		t.Setenv("DSN", "postgres://x")
		t.Setenv("BRAPI_TOKEN", "secret")
		t.Setenv("PRICES_RUN_TIMES", "18:30,20:00")

		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, "secret", cfg.BrapiToken)
		require.Equal(t, []scheduler.ClockTime{{Hour: 18, Minute: 30}, {Hour: 20}}, cfg.PricesRunTimes)
	})

	t.Run("reads the snapshot settings", func(t *testing.T) {
		t.Setenv("DSN", "postgres://x")
		t.Setenv("SNAPSHOT_RUN_TIMES", "21:15")
		t.Setenv("SNAPSHOT_LOOKBACK_DAYS", "3")
		t.Setenv("TAX_RULES_FILE", "/etc/rules.json")

		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, []scheduler.ClockTime{{Hour: 21, Minute: 15}}, cfg.SnapshotRunTimes)
		require.Equal(t, 3, cfg.SnapshotLookbackDays)
		require.Equal(t, "/etc/rules.json", cfg.TaxRulesFile)
	})

	t.Run("rejects bad snapshot settings", func(t *testing.T) {
		t.Setenv("DSN", "postgres://x")
		t.Setenv("SNAPSHOT_RUN_TIMES", "late")

		_, err := Load()
		require.ErrorContains(t, err, "SNAPSHOT_RUN_TIMES")

		t.Setenv("SNAPSHOT_RUN_TIMES", "")
		t.Setenv("SNAPSHOT_LOOKBACK_DAYS", "0")

		_, err = Load()
		require.ErrorContains(t, err, "SNAPSHOT_LOOKBACK_DAYS")
	})

	t.Run("rejects bad price run times", func(t *testing.T) {
		t.Setenv("DSN", "postgres://x")
		t.Setenv("PRICES_RUN_TIMES", "late")

		_, err := Load()
		require.ErrorContains(t, err, "PRICES_RUN_TIMES")
	})

	t.Run("rejects an unknown timezone", func(t *testing.T) {
		t.Setenv("DSN", "postgres://x")
		t.Setenv("MARKET_TIMEZONE", "Mars/Olympus")

		_, err := Load()
		require.ErrorContains(t, err, "MARKET_TIMEZONE")
	})
}

func TestLoadRates(t *testing.T) {
	t.Setenv("DSN", "postgres://x")
	t.Setenv("MARKET_TIMEZONE", "")

	t.Run("overrides", func(t *testing.T) {
		t.Setenv("RATES_RUN_TIMES", "07:30,19:00")
		t.Setenv("RATES_HISTORY_START", "2022-05-01")
		t.Setenv("STALE_PRICE_DAYS", "3")
		t.Setenv("STALE_REPORT_DAYS", "14")
		t.Setenv("QUERY_TIMEOUT", "5s")

		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, []scheduler.ClockTime{{Hour: 7, Minute: 30}, {Hour: 19}}, cfg.RatesRunTimes)
		require.Equal(t, "2022-05-01", cfg.RatesHistoryStart.Format("2006-01-02"))
		require.Equal(t, 3, cfg.StalePriceDays)
		require.Equal(t, 14, cfg.StaleReportDays)
		require.Equal(t, 5*time.Second, cfg.QueryTimeout)
	})

	for name, env := range map[string][2]string{
		"bad run times":     {"RATES_RUN_TIMES", "8am"},
		"bad history start": {"RATES_HISTORY_START", "01/05/2022"},
		"bad stale days":    {"STALE_PRICE_DAYS", "x"},
		"zero stale days":   {"STALE_REPORT_DAYS", "0"},
		"bad timeout":       {"QUERY_TIMEOUT", "soon"},
		"zero timeout":      {"QUERY_TIMEOUT", "0s"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(env[0], env[1])

			_, err := Load()
			require.ErrorContains(t, err, env[0])
		})
	}
}

func TestLoadNotifications(t *testing.T) {
	t.Setenv("DSN", "postgres://x")
	t.Setenv("MARKET_TIMEZONE", "")

	t.Run("overrides", func(t *testing.T) {
		t.Setenv("NOTIFICATIONS_CONFIG_FILE", "/etc/notifications.yml")
		t.Setenv("MONITORS_CONFIG_FILE", "/etc/monitors.yml")
		t.Setenv("TELEGRAM_BOT_TOKEN", "token")
		t.Setenv("TIINGO_API_KEY", "key")
		t.Setenv("MONITORS_RUN_TIME", "21:30")
		t.Setenv("FOREIGN_CURRENCY", " eur ")
		t.Setenv("MONITOR_TIMEOUT", "5m")
		t.Setenv("EVENT_MAX_AGE", "48h")
		t.Setenv("EVENT_MAX_FAILURES", "3")
		t.Setenv("WORKER_BATCH_LIMIT", "10")

		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, "/etc/notifications.yml", cfg.NotificationsConfigFile)
		require.Equal(t, "/etc/monitors.yml", cfg.MonitorsConfigFile)
		require.Equal(t, "token", cfg.TelegramBotToken)
		require.Equal(t, "key", cfg.TiingoAPIKey)
		require.Equal(t, scheduler.ClockTime{Hour: 21, Minute: 30}, cfg.MonitorsRunTime)
		require.Equal(t, "EUR", cfg.ForeignCurrency)
		require.Equal(t, 5*time.Minute, cfg.MonitorTimeout)
		require.Equal(t, 48*time.Hour, cfg.EventMaxAge)
		require.Equal(t, 3, cfg.EventMaxFailures)
		require.Equal(t, 10, cfg.WorkerBatchLimit)
	})

	t.Run("none turns the foreign currency off", func(t *testing.T) {
		t.Setenv("FOREIGN_CURRENCY", "none")

		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, "NONE", cfg.ForeignCurrency)
	})

	for name, env := range map[string][2]string{
		"bad currency":    {"FOREIGN_CURRENCY", "GBP"},
		"bad run time":    {"MONITORS_RUN_TIME", "9am"},
		"bad max age":     {"EVENT_MAX_AGE", "soon"},
		"zero poll":       {"WORKER_POLL_INTERVAL", "0s"},
		"zero failures":   {"EVENT_MAX_FAILURES", "0"},
		"negative budget": {"WORKER_BATCH_LIMIT", "-1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(env[0], env[1])

			_, err := Load()
			require.ErrorContains(t, err, env[0])
		})
	}
}
