package monitors

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/fileloader"
	"github.com/rthomazel/mcp/pkg/notify"
	"github.com/rthomazel/mcp/pkg/outbox"
)

// Trigger runs a monitor on demand, with the monitor list and the loader of the monitors file the scheduled tasks use.
type Trigger struct {
	monitors map[string]Monitor
	names    []string
	loader   *fileloader.Loader[Config]

	renderers map[string]map[string]notify.Renderer
}

// TriggerOption sets an optional part of a Trigger.
type TriggerOption func(*Trigger)

// WithRenderers gives the trigger the renderers of the server, built as the notification source's are, so the text of
// an event is the one the delivery worker would produce.
func WithRenderers(renderers map[string]map[string]notify.Renderer) TriggerOption {
	return func(t *Trigger) { t.renderers = renderers }
}

// NewTrigger indexes the monitors by name.
func NewTrigger(list []Monitor, loader *fileloader.Loader[Config], options ...TriggerOption) *Trigger {
	t := &Trigger{monitors: make(map[string]Monitor, len(list)), loader: loader}

	for _, option := range options {
		option(t)
	}

	for _, monitor := range list {
		t.monitors[monitor.Name()] = monitor
		t.names = append(t.names, monitor.Name())
	}

	slices.Sort(t.names)

	return t
}

// Names are the monitors the server has, sorted.
func (t *Trigger) Names() []string { return slices.Clone(t.names) }

// Run runs the named monitor now. The settings are the given ones when they are not nil, else the monitor's entry in
// the monitors file, else its defaults. A dry run records nothing, and a real run is refused for a monitor with no
// enabled entry. A failure of the monitor itself is in the result, with the events listed until then.
func (t *Trigger) Run(ctx context.Context, name string, given Params, dryRun bool) (RunResult, error) {
	monitor, ok := t.monitors[name]
	if !ok {
		return RunResult{}, fmt.Errorf("%w: unknown monitor %q, the monitors are %s", apperr.ErrInvalidInput, name, strings.Join(t.names, ", "))
	}

	cfg, err := t.loader.Current()
	if err != nil {
		return RunResult{}, fmt.Errorf("reading monitors configuration: %w", err)
	}

	entry, configured := cfg.Monitors[name]

	params, source := Params(nil), SettingsDefault

	switch {
	case given != nil:
		params, source = given, SettingsGiven
	case configured:
		params, source = entry.Params, SettingsConfigured
	}

	if err := monitor.ValidateParams(params); err != nil {
		return RunResult{}, fmt.Errorf("%w: %w", apperr.ErrInvalidInput, err)
	}

	if !dryRun && (!configured || entry.Disabled) {
		return RunResult{}, fmt.Errorf("%w: monitor %q is not enabled in the monitors file, so it can only be dry run", apperr.ErrInvalidInput, name)
	}

	ctx, captured := withCapture(ctx, dryRun)
	runErr := monitor.Run(ctx, params)

	if err := ctx.Err(); err != nil {
		return RunResult{}, err
	}

	for i := range captured.events {
		t.render(ctx, &captured.events[i])
	}

	run := RunResult{Monitor: name, DryRun: dryRun, Settings: source, Events: captured.events}
	if runErr != nil {
		run.Failure = runErr.Error()
	}

	return run, nil
}

// render gives the event the plain text of its notification. An event whose type has no renderer is left as it is, and
// a renderer that fails is reported on the event, never as a failure of the run.
func (t *Trigger) render(ctx context.Context, event *RunEvent) {
	renderer, ok := t.renderers[event.Type][notify.DefaultFormat]
	if !ok {
		return
	}

	// the renderers read the type, the subject and the data, which a run on demand has not stored
	text, err := renderer.RenderPlainText(ctx, outbox.Event{
		Type: event.Type, Subject: event.Subject, Data: event.Data, CreatedAt: time.Now(),
	})
	if err != nil {
		event.MessageFailure = err.Error()

		return
	}

	event.Message = text
}
