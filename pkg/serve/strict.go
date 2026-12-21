package serve

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// rejectUnknownArguments fails a tool call that passes an argument the tool does
// not declare, so a misspelled filter is an error and not a silent no-op.
func rejectUnknownArguments(lookup func(name string) *server.ServerTool) server.ToolHandlerMiddleware {
	return func(next server.ToolHandlerFunc) server.ToolHandlerFunc {
		return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			tool := lookup(req.Params.Name)
			if tool == nil {
				return next(ctx, req)
			}

			var unknown []string

			for name := range req.GetArguments() {
				if _, declared := tool.Tool.InputSchema.Properties[name]; !declared {
					unknown = append(unknown, name)
				}
			}

			if len(unknown) == 0 {
				return next(ctx, req)
			}

			slices.Sort(unknown)

			declared := make([]string, 0, len(tool.Tool.InputSchema.Properties))
			for name := range tool.Tool.InputSchema.Properties {
				declared = append(declared, name)
			}

			slices.Sort(declared)

			msg := fmt.Sprintf("unknown parameter %s; %s takes", strings.Join(unknown, ", "), req.Params.Name)
			if len(declared) == 0 {
				msg += " no parameters"
			} else {
				msg += ": " + strings.Join(declared, ", ")
			}

			return mcp.NewToolResultError(msg), nil
		}
	}
}
