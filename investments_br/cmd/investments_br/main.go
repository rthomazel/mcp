package main

import (
	"fmt"
	"log/slog"
	_ "time/tzdata" // embed zone data so lookups do not depend on the host

	"github.com/mark3labs/mcp-go/server"

	"github.com/rthomazel/mcp/investments_br/internal/config"
	"github.com/rthomazel/mcp/investments_br/internal/storage/postgres"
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

	store, cleanup, err := postgres.Open(cfg.DSN)
	if err != nil {
		return fmt.Errorf("opening store: %w", err)
	}
	defer func() { _ = cleanup() }()

	if err := migrate(store); err != nil {
		return fmt.Errorf("migrating: %w", err)
	}

	// the tools arrive with the MCP surface stage
	return serve.Stdio("investments-br-mcp", version, func(*server.MCPServer) {
		slog.Info("no tools registered yet")
	})
}
