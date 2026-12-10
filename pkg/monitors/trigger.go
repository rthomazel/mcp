package monitors

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/fileloader"
)

// Trigger runs a monitor on demand, with the monitor list and the loader of the monitors file the scheduled tasks use.
type Trigger struct {
	monitors map[string]Monitor
	names    []string
	loader   *fileloader.Loader[Config]
}

// NewTrigger indexes the monitors by name.
func NewTrigger(list []Monitor, loader *fileloader.Loader[Config]) *Trigger {
	t := &Trigger{monitors: make(map[string]Monitor, len(list)), loader: loader}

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

	run := RunResult{Monitor: name, DryRun: dryRun, Settings: source, Events: captured.events}
	if runErr != nil {
		run.Failure = runErr.Error()
	}

	return run, nil
}
