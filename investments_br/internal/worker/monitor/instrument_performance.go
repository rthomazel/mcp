package monitor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
)

const (
	benchmarkKey          = "benchmark"
	spreadKey             = "spread_pct"
	performanceDefaultWin = "30d"
	performanceDefaultInt = "7d"
)

// InstrumentPerformance watches instruments under- and outperforming a benchmark over a window.
type InstrumentPerformance struct {
	store       domain.MonitorStore
	instruments domain.InstrumentStore
	events      domain.EventStore
	fx          FX
}

type performanceEntry struct {
	instrument int
	benchmark  domain.Benchmark
	threshold  decimal.Decimal
	direction  direction
}

type performanceSettings struct {
	window, interval duration.Duration
	entries          []performanceEntry
}

// NewInstrumentPerformance builds the monitor.
func NewInstrumentPerformance(store domain.MonitorStore, instruments domain.InstrumentStore, events domain.EventStore, fx FX) *InstrumentPerformance {
	return &InstrumentPerformance{store: store, instruments: instruments, events: events, fx: fx}
}

// Name is the event type the monitor records without its notification prefix.
func (m *InstrumentPerformance) Name() string {
	return strings.TrimPrefix(domain.Events.InstrumentPerf, domain.NotificationPrefix)
}

// ValidateParams requires a valid list of instruments and accepts a window and an interval.
func (m *InstrumentPerformance) ValidateParams(params Params) error {
	_, err := performanceSettingsFrom(params)

	return err
}

// Run records one event for each instrument whose spread over its benchmark reaches its threshold in a watched
// direction.
func (m *InstrumentPerformance) Run(ctx context.Context, params Params) error {
	settings, err := performanceSettingsFrom(params)
	if err != nil {
		return err
	}

	var failures []error

	for _, entry := range settings.entries {
		if err := m.judge(ctx, settings, entry); err != nil {
			failures = append(failures, fmt.Errorf("instrument %d: %w", entry.instrument, err))
		}
	}

	return errors.Join(failures...)
}

// judge records the event of one instrument. An instrument or a benchmark that cannot be judged is logged and skipped.
func (m *InstrumentPerformance) judge(ctx context.Context, settings performanceSettings, entry performanceEntry) error {
	name, ok, err := instrumentName(ctx, m.instruments, "performance", entry.instrument)
	if err != nil || !ok {
		return err
	}

	result, err := m.store.GetPerformance(ctx, entry.instrument, entry.benchmark, settings.window, entry.threshold)

	switch {
	case errors.Is(err, domain.ErrMissingRates):
		slog.InfoContext(ctx, "performance monitor: rates are missing for the window", "instrument", entry.instrument, "error", err)

		return nil
	case errors.Is(err, domain.ErrInstrumentNotFound):
		slog.WarnContext(ctx, "performance monitor: the benchmark is not a registered instrument", "instrument", entry.instrument)

		return nil
	case err != nil:
		return fmt.Errorf("reading performance: %w", err)
	case result == nil:
		slog.InfoContext(ctx, "performance monitor: no price to judge", "instrument", entry.instrument)

		return nil
	}

	side := entry.sideReached(result)
	if side == "" {
		return nil
	}

	id := strconv.Itoa(entry.instrument)

	last, err := lastEventDate(ctx, m.events, domain.Events.InstrumentPerf, id+"@")
	if err != nil {
		return err
	}

	if withinInterval(last, settings.interval, result.Date) {
		slog.InfoContext(ctx, "performance monitor: gap within the interval", "instrument", entry.instrument)

		return nil
	}

	benchmark, err := m.benchmarkName(ctx, entry.benchmark)
	if err != nil {
		return err
	}

	data, err := json.Marshal(domain.InstrumentPerformanceData{
		InstrumentID: entry.instrument, Name: name, Benchmark: benchmark, Date: result.Date, Direction: string(side),
		Window: settings.window.String(), StartDate: result.StartDate, Return: result.Return,
		BenchmarkReturn: result.BenchmarkReturn, Spread: result.Spread, Threshold: entry.threshold,
		Close: result.Close, FX: m.fx.Rate(ctx, result.Date),
	})
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	subject := strings.Join([]string{id, result.Date.Format(time.DateOnly), string(side)}, "@")

	if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.InstrumentPerf, Subject: &subject, Data: data}); err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	return nil
}

// benchmarkName is the index, or the name of the benchmark instrument.
func (m *InstrumentPerformance) benchmarkName(ctx context.Context, benchmark domain.Benchmark) (string, error) {
	if benchmark.Index != "" {
		return benchmark.Index, nil
	}

	instrument, err := m.instruments.GetInstrument(ctx, benchmark.InstrumentID)
	if err != nil {
		return "", fmt.Errorf("reading benchmark instrument: %w", err)
	}

	return instrument.Name, nil
}

// sideReached is the watched side the spread reached, empty when none.
func (e performanceEntry) sideReached(result *domain.Performance) direction {
	switch {
	case result.AtLeastUp && e.direction.Watches(directionUp):
		return directionUp
	case result.AtLeastDown && e.direction.Watches(directionDown):
		return directionDown
	default:
		return ""
	}
}

func performanceSettingsFrom(params Params) (performanceSettings, error) {
	var settings performanceSettings

	if err := params.Unknown(windowKey, intervalKey, instrumentsKey); err != nil {
		return settings, err
	}

	var err error

	if settings.window, err = params.DurationOr(windowKey, performanceDefaultWin); err != nil {
		return settings, err
	}

	if settings.interval, err = params.DurationOr(intervalKey, performanceDefaultInt); err != nil {
		return settings, err
	}

	items, ok, err := params.Mappings(instrumentsKey)
	if err != nil {
		return settings, err
	}

	if !ok {
		return settings, fmt.Errorf("setting %q is required", instrumentsKey)
	}

	seen := map[int]bool{}

	for i, item := range items {
		entry, err := performanceEntryFrom(item)
		if err != nil {
			return settings, fmt.Errorf("instrument %d: %w", i+1, err)
		}

		if seen[entry.instrument] {
			return settings, fmt.Errorf("instrument %d: id %d is listed more than once", i+1, entry.instrument)
		}

		seen[entry.instrument] = true
		settings.entries = append(settings.entries, entry)
	}

	return settings, nil
}

func performanceEntryFrom(item Params) (performanceEntry, error) {
	var entry performanceEntry

	if err := item.Unknown(instrumentKey, benchmarkKey, spreadKey, directionKey); err != nil {
		return entry, err
	}

	id, ok, err := item.Integer(instrumentKey)
	if err != nil {
		return entry, err
	}

	if !ok || id <= 0 {
		return entry, fmt.Errorf("setting %q is required and must be an instrument id", instrumentKey)
	}

	entry.instrument = id

	if entry.benchmark, err = benchmarkFrom(item); err != nil {
		return entry, err
	}

	if entry.benchmark.InstrumentID == id {
		return entry, fmt.Errorf("setting %q may not be the instrument itself", benchmarkKey)
	}

	threshold, ok, err := item.Decimal(spreadKey)
	if err != nil {
		return entry, err
	}

	if !ok {
		return entry, fmt.Errorf("setting %q is required", spreadKey)
	}

	if threshold.Sign() <= 0 {
		return entry, fmt.Errorf("setting %q must be greater than zero, got %q", spreadKey, threshold)
	}

	entry.threshold = threshold
	entry.direction, err = directionFrom(item)

	return entry, err
}

// benchmarkFrom reads the benchmark: the name of an index, or the id of another instrument.
func benchmarkFrom(item Params) (domain.Benchmark, error) {
	value, ok := item[benchmarkKey]
	if !ok {
		return domain.Benchmark{}, fmt.Errorf("setting %q is required", benchmarkKey)
	}

	if name, isText := value.(string); isText {
		index := strings.ToUpper(strings.TrimSpace(name))
		if !slices.Contains(domain.RateIndexes, index) {
			return domain.Benchmark{}, fmt.Errorf("setting %q must be one of %s or an instrument id, got %q",
				benchmarkKey, strings.Join(domain.RateIndexes, ", "), name)
		}

		return domain.Benchmark{Index: index}, nil
	}

	id, _, err := item.Integer(benchmarkKey)
	if err != nil || id <= 0 {
		return domain.Benchmark{}, fmt.Errorf("setting %q must be an index name or an instrument id", benchmarkKey)
	}

	return domain.Benchmark{InstrumentID: id}, nil
}
