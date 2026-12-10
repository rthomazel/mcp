package monitortool

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/mcptool"
	"github.com/rthomazel/mcp/pkg/monitors"
)

const toolName = "run_monitor"

// Runner runs a monitor on demand; given are the settings the caller gave, nil when it gave none.
type Runner interface {
	// Names are the monitors the server has, sorted.
	Names() []string
	Run(ctx context.Context, name string, given monitors.Params, dryRun bool) (monitors.RunResult, error)
}

// runEventView is an event of a run on demand.
type runEventView struct {
	Type    string          `json:"type"`
	Subject *string         `json:"subject"`
	Data    json.RawMessage `json:"data"`
	New     bool            `json:"new"`
	// Message is the plain text of the notification, omitted when there is none, and MessageError why when it failed.
	Message      *string `json:"message,omitempty"`
	MessageError *string `json:"message_error,omitempty"`
}

// monitorRunView is the result of run_monitor.
type monitorRunView struct {
	Monitor   string         `json:"monitor"`
	DryRun    bool           `json:"dry_run"`
	Settings  string         `json:"settings"`
	NewEvents int            `json:"new_events"`
	Events    []runEventView `json:"events"`
	Error     *string        `json:"error"`
}

// Tool is the definition of run_monitor, an enum of the monitors the server has.
func Tool(names []string) mcp.Tool {
	return mcp.NewTool(toolName,
		mcp.WithDescription("Run a monitor now instead of waiting for its daily run. By default it is a dry run: the monitor judges the current data and the result lists the events it would record, each with its type, subject, data, whether it is new and the text of the message it produces, without storing anything or sending any notification. With dry_run false it records the events for real and the outbox worker delivers them like any other; a subject is announced once, so running it again records nothing new. A real run is refused for a monitor that has no enabled entry in the monitors file, which can still be dry run. The settings are the params given, which replace the monitor's entry entirely, else its entry in the monitors file, else its defaults; the result says which. Returns the monitor, dry_run, settings, new_events and events; error is null unless the monitor itself failed, in which case the events listed until then are still returned. Unknown monitors and settings the monitor refuses record nothing."),
		mcp.WithString("monitor", mcp.Required(), mcp.Enum(names...), mcp.Description("The monitor, by the key of its entry in the monitors file.")),
		mcp.WithObject("params", mcp.Description("Optional. The monitor's settings, as in its entry in the monitors file without disabled. Replaces the entry entirely; absent uses the entry, or the defaults when it has none.")),
		mcp.WithBoolean("dry_run", mcp.DefaultBool(true), mcp.Description("Optional, default true. When true nothing is stored or sent; false records and delivers the events.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
	)
}

// Handler runs a monitor now, as a dry run unless the caller switches it off, with the deadline of timeout.
func Handler(runner Runner, timeout time.Duration) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		name := req.GetString("monitor", "")
		if name == "" {
			return mcptool.Failure(ctx, toolName, fmt.Errorf("%w: missing required parameter: monitor", apperr.ErrInvalidInput)), nil
		}

		var given monitors.Params

		if raw, present := req.GetArguments()["params"]; present && raw != nil {
			settings, isObject := raw.(map[string]any)
			if !isObject {
				return mcptool.Failure(ctx, toolName, fmt.Errorf("%w: params must be an object", apperr.ErrInvalidInput)), nil
			}

			given = settings
		}

		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		run, err := runner.Run(ctx, name, given, req.GetBool("dry_run", true))
		if err != nil {
			return mcptool.Failure(ctx, toolName, err), nil
		}

		return mcptool.JSONResult(viewOf(run))
	}
}

func viewOf(run monitors.RunResult) monitorRunView {
	view := monitorRunView{
		Monitor: run.Monitor, DryRun: run.DryRun, Settings: run.Settings, NewEvents: run.NewEvents(),
		Events: make([]runEventView, 0, len(run.Events)),
	}

	for _, event := range run.Events {
		view.Events = append(view.Events, runEventView{
			Type: event.Type, Subject: event.Subject, Data: event.Data, New: event.New,
			Message: nonEmpty(event.Message), MessageError: nonEmpty(event.MessageFailure),
		})
	}

	if run.Failure != "" {
		view.Error = &run.Failure
	}

	return view
}

// nonEmpty is nil for the empty text, so absent reads as null in the result.
func nonEmpty(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}
