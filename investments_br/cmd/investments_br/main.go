package main

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
	_ "time/tzdata" // embed zone data so lookups do not depend on the host

	"github.com/mark3labs/mcp-go/server"

	"github.com/rthomazel/mcp/investments_br/internal/config"
	"github.com/rthomazel/mcp/investments_br/internal/provider/bcb"
	"github.com/rthomazel/mcp/investments_br/internal/provider/brapi"
	"github.com/rthomazel/mcp/investments_br/internal/provider/cvm"
	"github.com/rthomazel/mcp/investments_br/internal/storage/postgres"
	"github.com/rthomazel/mcp/investments_br/internal/worker/prices"
	"github.com/rthomazel/mcp/investments_br/internal/worker/rates"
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

	store, cleanup, err := postgres.Open(cfg.DSN, postgres.Settings{
		StalePriceDays: cfg.StalePriceDays, StaleReportDays: cfg.StaleReportDays,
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

	runner, err := scheduler.New([]scheduler.Task{
		rates.Task(job, cfg.RatesRunTimes), prices.Task(priceJob, cfg.PricesRunTimes),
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
	slog.Info("price job enabled", "providers", []string{quotes.Name(), quotas.Name()}, "run_times", cfg.PricesRunTimes)

	// the tools arrive with the MCP surface stage
	return serve.Stdio("investments-br-mcp", version, func(*server.MCPServer) {
		slog.Info("no tools registered yet")
	})
}
