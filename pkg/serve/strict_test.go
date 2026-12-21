package serve

import (
	"context"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func strictTool() *server.ServerTool {
	return &server.ServerTool{Tool: mcp.NewTool("list_things",
		mcp.WithString("event_type"), mcp.WithString("symbol"))}
}

func call(t *testing.T, tool *server.ServerTool, args map[string]any) (*mcp.CallToolResult, bool) {
	t.Helper()

	ran := false
	next := func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ran = true

		return mcp.NewToolResultText("ok"), nil
	}

	handler := rejectUnknownArguments(func(string) *server.ServerTool { return tool })(next)

	var req mcp.CallToolRequest
	req.Params.Name = "list_things"
	req.Params.Arguments = args

	result, err := handler(context.Background(), req)
	if err != nil {
		t.Fatalf("handler: %v", err)
	}

	return result, ran
}

func TestRejectsAnUnknownArgumentWithoutRunningTheTool(t *testing.T) {
	result, ran := call(t, strictTool(), map[string]any{"type": "SPLIT"})

	if ran || !result.IsError {
		t.Fatalf("ran=%v isError=%v, want the call rejected", ran, result.IsError)
	}

	text := result.Content[0].(mcp.TextContent).Text
	if want := "unknown parameter type; list_things takes: event_type, symbol"; text != want {
		t.Fatalf("message = %q, want %q", text, want)
	}
}

func TestPassesDeclaredAndNoArguments(t *testing.T) {
	for _, args := range []map[string]any{nil, {"event_type": "SPLIT", "symbol": "X"}} {
		if result, ran := call(t, strictTool(), args); !ran || result.IsError {
			t.Fatalf("args %v: ran=%v isError=%v, want the call to run", args, ran, result.IsError)
		}
	}
}

func TestNamesEveryUnknownArgumentAndAToolWithoutParameters(t *testing.T) {
	bare := &server.ServerTool{Tool: mcp.NewTool("get_status")}

	result, ran := call(t, bare, map[string]any{"b": 1, "a": 2})
	if ran || !result.IsError {
		t.Fatalf("ran=%v isError=%v, want rejected", ran, result.IsError)
	}

	text := result.Content[0].(mcp.TextContent).Text
	if want := "unknown parameter a, b; list_things takes no parameters"; text != want {
		t.Fatalf("message = %q, want %q", text, want)
	}
}

func TestUnknownToolGoesOn(t *testing.T) {
	handler := rejectUnknownArguments(func(string) *server.ServerTool { return nil })(
		func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText("next"), nil
		})

	var req mcp.CallToolRequest
	req.Params.Arguments = map[string]any{"x": 1}

	result, _ := handler(context.Background(), req)
	if result.IsError {
		t.Fatal("an unknown tool must reach the server's own handling")
	}
}
