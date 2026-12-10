package handlers

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/rthomazel/mcp/pkg/monitortool"
)

// HandleRunMonitor runs a monitor now, as a dry run unless the caller switches it off.
func (h *Handler) HandleRunMonitor(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return monitortool.Handler(h.jobs.Monitors, longTimeout)(ctx, req)
}
