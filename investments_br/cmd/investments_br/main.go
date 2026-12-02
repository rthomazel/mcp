package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"
	_ "time/tzdata" // embed zone data so lookups do not depend on the host

	"github.com/mark3labs/mcp-go/server"

	"github.com/rthomazel/mcp/investments_br/internal/config"
	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/investments_br/internal/handlers"
	"github.com/rthomazel/mcp/investments_br/internal/provider/bcb"
	"github.com/rthomazel/mcp/investments_br/internal/provider/brapi"
	"github.com/rthomazel/mcp/investments_br/internal/provider/cvm"
	"github.com/rthomazel/mcp/investments_br/internal/storage/postgres"
	"github.com/rthomazel/mcp/investments_br/internal/worker/prices"
	"github.com/rthomazel/mcp/investments_br/internal/worker/rates"
	"github.com/rthomazel/mcp/investments_br/internal/worker/snapshots"
	"github.com/rthomazel/mcp/pkg/scheduler"
	"github.com/rthomazel/mcp/pkg/serve"
)

// version is set at build time via -ldflags "-X main.version=..."
var version = "local"

func main() { serve.Main(run) }

func run() error {
	serve.SetupLogging("investments-br-mcp", version)

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	taxRules, err := loadTaxRules(cfg.TaxRulesFile)
	if err != nil {
		return fmt.Errorf("loading tax rules: %w", err)
	}

	store, cleanup, err := postgres.Open(cfg.DSN, postgres.Settings{
		StalePriceDays: cfg.StalePriceDays, StaleReportDays: cfg.StaleReportDays, TaxRules: taxRules,
	})
	if err != nil {
		return fmt.Errorf("opening store: %w", err)
	}
	defer func() { _ = cleanup() }()

	if err := migrate(store); err != nil {
		return fmt.Errorf("migrating: %w", err)
	}

	location, err := time.LoadLocation(cfg.MarketTimezone)
	if err != nil {
		return fmt.Errorf("loading timezone: %w", err)
	}

	provider := bcb.NewClient("")
	job := rates.NewJob(store, store.UpdateLog(), provider, cfg.RatesHistoryStart, location)

	quotes, err := brapi.NewClient("", cfg.BrapiToken)
	if err != nil {
		return fmt.Errorf("building brapi client: %w", err)
	}

	quotas := cvm.NewClient("")
	priceJob := prices.NewJob(store, store.UpdateLog(), quotes, quotas, location)

	snapshotJob := snapshots.NewJob(store, store, store.UpdateLog(), cfg.SnapshotLookbackDays, location)

	runner, err := scheduler.New([]scheduler.Task{
		rates.Task(job, cfg.RatesRunTimes), prices.Task(priceJob, cfg.PricesRunTimes),
		snapshots.Task(snapshotJob, cfg.SnapshotRunTimes),
	}, cfg.MarketTimezone)
	if err != nil {
		return fmt.Errorf("building scheduler: %w", err)
	}

	ctx, stop := context.WithCancel(context.Background())

	var running sync.WaitGroup

	running.Go(func() { runner.Run(ctx) })

	defer func() {
		stop()
		running.Wait()
	}()

	slog.Info("rates job enabled", "provider", provider.Name(), "run_times", cfg.RatesRunTimes)
	slog.Info("snapshot job enabled", "run_times", cfg.SnapshotRunTimes, "lookback_days", cfg.SnapshotLookbackDays)
	slog.Info("price job enabled", "providers", []string{quotes.Name(), quotas.Name()}, "run_times", cfg.PricesRunTimes)

	tools := handlers.New(
		handlers.Stores{
			Instruments: store, Ledger: store, Valuations: store, Prices: store, Rates: store, Snapshots: store,
			Updates: store.UpdateLog(),
		},
		handlers.Jobs{Rates: job, Prices: priceJob, Snapshots: snapshotJob},
		location, cfg.QueryTimeout,
	)

	return serve.Stdio("investments-br-mcp", version, func(s *server.MCPServer) { tools.Register(s) })
}

// loadTaxRules reads the tax rules file, or returns the default rules when no file is named.
func loadTaxRules(path string) (domain.TaxRules, error) {
	if path == "" {
		return domain.DefaultTaxRules(), nil
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()

	return domain.ParseTaxRules(file)
}
