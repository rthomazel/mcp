package monitor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	instrumentKey = "instrument"
	targetsKey    = "targets"
	priceKey      = "price"
	noteKey       = "note"
)

// FX gives the display currency rate kept in an event, nil when there is none.
type FX interface {
	Rate(ctx context.Context, date decimal.Date) *domain.FXRate
}

// PriceTarget watches instrument daily price ranges reaching target prices.
type PriceTarget struct {
	store       domain.MonitorStore
	instruments domain.InstrumentStore
	events      domain.EventStore
	fx          FX
}

type priceTargetEntry struct {
	instrument int
	price      decimal.Decimal // normalized, so the same number is the same subject
	note       string
}

// NewPriceTarget builds the monitor.
func NewPriceTarget(store domain.MonitorStore, instruments domain.InstrumentStore, events domain.EventStore, fx FX) *PriceTarget {
	return &PriceTarget{store: store, instruments: instruments, events: events, fx: fx}
}

// Name is the event type the monitor records without its notification prefix.
func (m *PriceTarget) Name() string {
	return strings.TrimPrefix(domain.Events.PriceTarget, domain.NotificationPrefix)
}

// ValidateParams requires a non-empty list of distinct targets and rejects any other setting.
func (m *PriceTarget) ValidateParams(params Params) error {
	_, err := priceTargetsFrom(params)

	return err
}

// Run records one event for each target within the day's range, once for each year.
func (m *PriceTarget) Run(ctx context.Context, params Params) error {
	targets, err := priceTargetsFrom(params)
	if err != nil {
		return err
	}

	var failures []error

	for _, target := range targets {
		if err := m.judge(ctx, target); err != nil {
			failures = append(failures, fmt.Errorf("instrument %d at %s: %w", target.instrument, target.price, err))
		}
	}

	return errors.Join(failures...)
}

// judge records the event of one target. An instrument that is not registered is logged and skipped.
func (m *PriceTarget) judge(ctx context.Context, target priceTargetEntry) error {
	instrument, err := m.instruments.GetInstrument(ctx, target.instrument)
	if errors.Is(err, domain.ErrInstrumentNotFound) {
		slog.WarnContext(ctx, "price target monitor: not a registered instrument", "instrument", target.instrument)

		return nil
	}

	if err != nil {
		return fmt.Errorf("reading instrument: %w", err)
	}

	result, err := m.store.GetPriceTarget(ctx, target.instrument, target.price)
	if err != nil {
		return fmt.Errorf("reading price range: %w", err)
	}

	if result == nil || !result.Reached {
		return nil
	}

	data, err := json.Marshal(domain.PriceTargetData{
		InstrumentID: target.instrument, Name: instrument.Name, Price: target.price, Date: result.Date,
		Low: result.Low, High: result.High, Close: result.Close, Note: target.note, FX: m.fx.Rate(ctx, result.Date),
	})
	if err != nil {
		return fmt.Errorf("encoding event data: %w", err)
	}

	subject := strconv.Itoa(target.instrument) + "@" + string(target.price)

	if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.PriceTarget, Subject: &subject, Data: data}); err != nil {
		return fmt.Errorf("recording event: %w", err)
	}

	return nil
}

func priceTargetsFrom(params Params) ([]priceTargetEntry, error) {
	if err := params.Unknown(targetsKey); err != nil {
		return nil, err
	}

	items, ok, err := params.Mappings(targetsKey)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, fmt.Errorf("setting %q is required", targetsKey)
	}

	var (
		targets []priceTargetEntry
		seen    = map[string]bool{}
	)

	for i, item := range items {
		target, err := priceTargetFrom(item)
		if err != nil {
			return nil, fmt.Errorf("target %d: %w", i+1, err)
		}

		key := strconv.Itoa(target.instrument) + "@" + string(target.price)
		if seen[key] {
			return nil, fmt.Errorf("target %d: instrument %d at %s is listed more than once", i+1, target.instrument, target.price)
		}

		seen[key] = true
		targets = append(targets, target)
	}

	return targets, nil
}

func priceTargetFrom(item Params) (priceTargetEntry, error) {
	var target priceTargetEntry

	if err := item.Unknown(instrumentKey, priceKey, noteKey); err != nil {
		return target, err
	}

	id, ok, err := item.Integer(instrumentKey)
	if err != nil {
		return target, err
	}

	if !ok || id <= 0 {
		return target, fmt.Errorf("setting %q is required and must be an instrument id", instrumentKey)
	}

	target.instrument = id

	price, ok, err := item.Decimal(priceKey)
	if err != nil {
		return target, err
	}

	if !ok {
		return target, fmt.Errorf("setting %q is required", priceKey)
	}

	if price.Sign() <= 0 {
		return target, fmt.Errorf("setting %q must be greater than zero, got %q", priceKey, price)
	}

	target.price = price.Normalized()

	note, _, err := item.Text(noteKey)
	if err != nil {
		return target, err
	}

	target.note = strings.TrimSpace(note)

	return target, nil
}
