package serve

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/mark3labs/mcp-go/server"
)

// SetupLogging sends info level text logs to stderr, which stdio servers keep
// free of protocol output, and logs that the named server starts with its
// version, before anything else is read.
func SetupLogging(name, version string) {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))
	slog.Info(name+" starting", "version", version)
}

// Stdio builds the MCP server of the name and version, lets register add its
// tools and serves over stdio until the client goes away. A tool call with an
// argument the tool does not declare fails instead of ignoring it.
func Stdio(name, version string, register func(*server.MCPServer)) error {
	var mcpServer *server.MCPServer

	mcpServer = server.NewMCPServer(name, version,
		server.WithToolHandlerMiddleware(rejectUnknownArguments(func(tool string) *server.ServerTool {
			return mcpServer.GetTool(tool)
		})))
	register(mcpServer)

	if err := server.ServeStdio(mcpServer); err != nil {
		return fmt.Errorf("serving stdio: %w", err)
	}

	return nil
}

// Main runs run and, when it fails, prints the error to stderr and exits with status 1.
func Main(run func() error) {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}
