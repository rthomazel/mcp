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
	"github.com/rthomazel/mcp/investments_br/internal/fx"
	"github.com/rthomazel/mcp/investments_br/internal/handlers"
	"github.com/rthomazel/mcp/investments_br/internal/notification"
	"github.com/rthomazel/mcp/investments_br/internal/provider/bcb"
	"github.com/rthomazel/mcp/investments_br/internal/provider/brapi"
	"github.com/rthomazel/mcp/investments_br/internal/provider/cvm"
	"github.com/rthomazel/mcp/investments_br/internal/provider/tiingo"
	"github.com/rthomazel/mcp/investments_br/internal/storage/postgres"
	"github.com/rthomazel/mcp/investments_br/internal/worker/monitor"
	"github.com/rthomazel/mcp/investments_br/internal/worker/prices"
	"github.com/rthomazel/mcp/investments_br/internal/worker/rates"
	"github.com/rthomazel/mcp/investments_br/internal/worker/snapshots"
	"github.com/rthomazel/mcp/pkg/notify"
	"github.com/rthomazel/mcp/pkg/outbox"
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
		StalePriceDays: cfg.StalePriceDays, StaleReportDays: cfg.StaleReportDays, StaleRateDays: cfg.StaleRateDays, TaxRules: taxRules,
	}, domain.EventPolicy{
		MaxFailures: cfg.EventMaxFailures, BackoffBase: cfg.EventBackoffBase, MaxAge: cfg.EventMaxAge,
		Retention: cfg.EventRetention,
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

	// the foreign currency of the monitors' messages; without a key there is no rate and messages show BRL alone
	var fxProvider domain.FXProvider
	if cfg.TiingoAPIKey != "" {
		fxProvider = tiingo.NewClient(cfg.TiingoAPIKey, "")
	}

	fxSource := fx.NewSource(fxProvider, cfg.ForeignCurrency)

	today := monitor.NewToday(location)
	// the events the monitors record, which a run on demand can divert to a dry run; the worker reads the outbox itself
	events := monitor.NewCapturingEvents(store.Events())
	monitorList := []monitor.Monitor{
		monitor.NewSnapshotIncomplete(store, events, today),
		monitor.NewDataRunFailed(store.UpdateLog(), events, location),
		monitor.NewPriceTarget(store, store, events, fxSource),
		monitor.NewPriceVolatility(store, store, events, fxSource),
		monitor.NewInstrumentDrawdown(store, store, events, fxSource),
		monitor.NewInstrumentRecovery(store, store, events, fxSource),
		monitor.NewInstrumentATH(store, store, events, fxSource),
		monitor.NewPortfolioMovement(store, events, fxSource),
		monitor.NewPortfolioDrawdown(store, events, fxSource),
		monitor.NewPortfolioRecovery(store, events, fxSource),
		monitor.NewPortfolioATH(store, events, fxSource),
		monitor.NewAllocationDrift(store, events, fxSource),
		monitor.NewInstrumentPerformance(store, store, events, fxSource),
		monitor.NewHoldingMaturity(store, store, events, fxSource, today),
		monitor.NewHoldingCouponDue(store, store, store, events, fxSource, today),
		monitor.NewReportStale(store, store, store, events, fxSource, today),
		monitor.NewTaxBandStep(store, store, taxRules, events, fxSource, today),
	}
	monitorsConfig := monitor.NewConfigLoader(cfg.MonitorsConfigFile, monitorList)

	tasks := []scheduler.Task{
		rates.Task(job, cfg.RatesRunTimes), prices.Task(priceJob, cfg.PricesRunTimes),
		snapshots.Task(snapshotJob, cfg.SnapshotRunTimes),
	}

	for _, m := range monitorList {
		tasks = append(tasks, monitor.Task(m, cfg.MonitorsRunTime, cfg.MonitorTimeout, monitorsConfig))
	}

	runner, err := scheduler.New(tasks, cfg.MarketTimezone)
	if err != nil {
		return fmt.Errorf("building scheduler: %w", err)
	}

	ctx, stop := context.WithCancel(context.Background())

	var running sync.WaitGroup

	running.Go(func() { runner.Run(ctx) })

	renderers := notification.NewRenderers(store.UpdateLog())
	source := notify.NewSource(notify.NewConfigLoader(cfg.NotificationsConfigFile), renderers, cfg.TelegramBotToken)
	eventsWorker := outbox.NewWorker(store.Events(), source, outbox.WorkerSettings{
		TypePrefix: domain.NotificationPrefix, PollInterval: cfg.WorkerPollInterval, PruneInterval: cfg.WorkerPruneInterval,
		BatchLimit: cfg.WorkerBatchLimit, HandlerTimeout: cfg.WorkerHandlerTimeout,
	})

	running.Go(func() { eventsWorker.Run(ctx) })

	defer func() {
		stop()
		running.Wait()
	}()

	slog.Info("rates job enabled", "provider", provider.Name(), "run_times", cfg.RatesRunTimes)
	slog.Info("snapshot job enabled", "run_times", cfg.SnapshotRunTimes, "lookback_days", cfg.SnapshotLookbackDays)
	slog.Info("monitors scheduled", "run_time", cfg.MonitorsRunTime, "count", len(monitorList))
	slog.Info("foreign currency", "currency", cfg.ForeignCurrency, "enabled", fxSource.Enabled())
	slog.Info("price job enabled", "providers", []string{quotes.Name(), quotas.Name()}, "run_times", cfg.PricesRunTimes)

	tools := handlers.New(
		handlers.Stores{
			Instruments: store, Ledger: store, Valuations: store, Prices: store, Rates: store, Snapshots: store,
			Updates: store.UpdateLog(), Events: store.Events(),
		},
		handlers.Jobs{Rates: job, Prices: priceJob, Snapshots: snapshotJob, Monitors: monitor.NewTrigger(monitorList, monitorsConfig, monitor.WithRenderers(renderers))},
		location, cfg.QueryTimeout,
	)
	tools.SetForeignRates(fxSource)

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
