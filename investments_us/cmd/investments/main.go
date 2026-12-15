package main

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	_ "time/tzdata" // embed zone data so lookups do not depend on the host

	"github.com/rthomazel/mcp/investments_us/internal/config"
	"github.com/rthomazel/mcp/investments_us/internal/domain"
	"github.com/rthomazel/mcp/investments_us/internal/handlers"
	"github.com/rthomazel/mcp/investments_us/internal/notification"
	"github.com/rthomazel/mcp/investments_us/internal/provider/binance"
	"github.com/rthomazel/mcp/investments_us/internal/provider/tiingo"
	"github.com/rthomazel/mcp/investments_us/internal/storage/postgres"
	"github.com/rthomazel/mcp/investments_us/internal/worker/marketdata"
	"github.com/rthomazel/mcp/investments_us/internal/worker/monitor"
	"github.com/rthomazel/mcp/pkg/outbox"
	"github.com/rthomazel/mcp/pkg/serve"
)

// version is set at build time via -ldflags "-X main.version=..."
var version = "local"

func main() { serve.Main(run) }

func run() error {
	serve.SetupLogging("investments-mcp", version)

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	stores, cleanup, err := postgres.Open(cfg.DSN, postgres.Settings{
		StalePriceDays: cfg.StalePriceDays, MarketTimezone: cfg.MarketTimezone, MaxHistoryPoints: cfg.MaxHistoryPoints,
		Events: domain.EventPolicy{
			MaxFailures: cfg.EventMaxFailures, BackoffBase: cfg.EventBackoffBase,
			MaxAge: cfg.EventMaxAge, Retention: cfg.EventRetention,
		},
	})
	if err != nil {
		return fmt.Errorf("opening store: %w", err)
	}
	defer func() { _ = cleanup() }()

	if err := migrate(stores); err != nil {
		return fmt.Errorf("migrating: %w", err)
	}

	provider := tiingo.NewClient(cfg.TiingoAPIKey, "")
	refresher := marketdata.NewPriceRefresher(stores.Store, stores.Prices, provider).WithGapFiller(binance.NewClient(""))
	job := marketdata.NewJob(stores.Prices, stores.Snapshots, stores.Updates, refresher, provider.Name())

	tasks := []domain.ScheduledTask{marketdata.RefreshTask(job, cfg.PriceRefreshRunTimes)}

	// the events the monitors record, which a run on demand can divert to a dry run; the worker reads the outbox itself
	events := monitor.NewCapturingEvents(stores.Events)
	monitors := []monitor.Monitor{
		monitor.NewSnapshotIncomplete(stores.Store, events),
		monitor.NewPortfolioDrawdown(stores.Monitors, events),
		monitor.NewPortfolioRecovery(stores.Monitors, events),
		monitor.NewPortfolioATH(stores.Monitors, events),
		monitor.NewPortfolioMovement(stores.Monitors, events),
		monitor.NewAllocationDrift(stores.Monitors, events),
		monitor.NewPriceVolatility(stores.Monitors, events),
		monitor.NewPriceTarget(stores.Monitors, events),
		monitor.NewInstrumentDrawdown(stores.Monitors, events),
		monitor.NewInstrumentRecovery(stores.Monitors, events),
		monitor.NewInstrumentATH(stores.Monitors, events),
	}
	monitorsConfig := monitor.NewConfigLoader(cfg.MonitorsConfigFile, monitors)

	for _, m := range monitors {
		tasks = append(tasks, monitor.Task(m, cfg.MonitorsRunTime, cfg.MonitorTimeout, monitorsConfig))
	}

	scheduler, err := domain.NewScheduler(tasks, cfg.MarketTimezone)
	if err != nil {
		return fmt.Errorf("building scheduler: %w", err)
	}

	slog.Info("price refresh job enabled", "provider", provider.Name(), "run_times", marketdata.RunTimesDescription(cfg.PriceRefreshRunTimes, cfg.MarketTimezone))

	ctx, stop := context.WithCancel(context.Background())

	var running sync.WaitGroup

	running.Go(func() { scheduler.Run(ctx) })

	source := notification.NewSource(notification.NewConfigLoader(cfg.NotificationsConfigFile), stores.Updates, cfg.TelegramBotToken)
	eventsWorker := outbox.NewWorker(stores.Events, source, outbox.WorkerSettings{
		TypePrefix:   domain.NotificationPrefix,
		PollInterval: cfg.WorkerPollInterval, PruneInterval: cfg.WorkerPruneInterval,
		BatchLimit: cfg.WorkerBatchLimit, HandlerTimeout: cfg.WorkerHandlerTimeout,
	})

	running.Go(func() { eventsWorker.Run(ctx) })

	defer func() {
		stop()
		running.Wait()
	}()

	tools := handlers.New(stores.Domain(), refresher, cfg.QueryTimeout)
	tools.SetMonitorRunner(monitor.NewTrigger(monitors, monitorsConfig, monitor.WithRenderers(notification.NewRenderers(stores.Updates))))

	return serve.Stdio("investments-mcp", version, tools.Register)
}
