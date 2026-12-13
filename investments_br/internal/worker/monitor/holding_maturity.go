package monitor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

const daysKey = "days"

// defaultMaturitySteps are the days before maturity announced when none are configured.
var defaultMaturitySteps = []int{30, 7, 0}

// HoldingMaturity watches held holdings approaching their maturity dates.
type HoldingMaturity struct {
	valuations  domain.ValuationStore
	instruments domain.InstrumentStore
	events      domain.EventStore
	fx          FX
	today       Today
}

// NewHoldingMaturity builds the monitor.
func NewHoldingMaturity(valuations domain.ValuationStore, instruments domain.InstrumentStore, events domain.EventStore, fx FX, today Today) *HoldingMaturity {
	return &HoldingMaturity{valuations: valuations, instruments: instruments, events: events, fx: fx, today: today}
}

// Name is the event type the monitor records without its notification prefix.
func (m *HoldingMaturity) Name() string {
	return strings.TrimPrefix(domain.Events.HoldingMaturity, domain.NotificationPrefix)
}

// ValidateParams accepts the steps and the instruments, and rejects any other setting.
func (m *HoldingMaturity) ValidateParams(params Params) error {
	_, _, err := maturitySettings(params)

	return err
}

// Run records, for every held holding and every step it has reached, one event, once.
func (m *HoldingMaturity) Run(ctx context.Context, params Params) error {
	steps, selection, err := maturitySettings(params)
	if err != nil {
		return err
	}

	today := m.today()

	valuations, err := m.valuations.GetValuations(ctx, today, domain.ValuationFilter{})
	if err != nil {
		return fmt.Errorf("valuing the holdings: %w", err)
	}

	registered, err := termsByID(ctx, m.instruments)
	if err != nil {
		return err
	}

	rate := m.fx.Rate(ctx, today)

	var failures []error

	for _, valuation := range valuations {
		instrument := registered[valuation.InstrumentID]
		if !selection.Has(valuation.InstrumentID) || instrument.Terms == nil || instrument.Terms.MaturityDate.IsZero() {
			continue
		}

		if held, err := holds(valuation); err != nil {
			failures = append(failures, err)

			continue
		} else if !held {
			continue
		}

		remaining := daysBetween(today, instrument.Terms.MaturityDate)

		for _, step := range steps {
			if remaining > step {
				continue
			}

			data, err := json.Marshal(domain.HoldingMaturityData{
				InstrumentID: instrument.ID, Name: instrument.Name, Step: step, Date: today, MaturityDate: instrument.Terms.MaturityDate,
				DaysRemaining: remaining, GrossValue: valuation.GrossValue, NetValue: valuation.NetValue, FX: rate,
			})
			if err != nil {
				return fmt.Errorf("encoding event data: %w", err)
			}

			subject := strconv.Itoa(instrument.ID) + "@" + strconv.Itoa(step)

			if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.HoldingMaturity, Subject: &subject, Data: data}); err != nil {
				failures = append(failures, fmt.Errorf("instrument %d: recording event: %w", instrument.ID, err))
			}
		}
	}

	return errors.Join(failures...)
}

func maturitySettings(params Params) ([]int, Selection, error) {
	if err := params.Unknown(daysKey, heldInstrumentsKey, instrumentsKey); err != nil {
		return nil, Selection{}, err
	}

	steps, err := stepsFrom(params)
	if err != nil {
		return nil, Selection{}, err
	}

	selection, err := selectionOr(params)

	return steps, selection, err
}

// stepsFrom reads the days before maturity: a non-empty list of distinct whole numbers from zero.
func stepsFrom(params Params) ([]int, error) {
	value, present := params[daysKey]
	if !present {
		return defaultMaturitySteps, nil
	}

	items, isList := value.([]any)
	if !isList || len(items) == 0 {
		return nil, fmt.Errorf("setting %q must be a non-empty list of days", daysKey)
	}

	var steps []int

	for i := range items {
		step, _, err := Params{daysKey: items[i]}.Integer(daysKey)
		if err != nil || step < 0 {
			return nil, fmt.Errorf("setting %q must list whole numbers from zero", daysKey)
		}

		if slices.Contains(steps, step) {
			return nil, fmt.Errorf("setting %q lists %d more than once", daysKey, step)
		}

		steps = append(steps, step)
	}

	return steps, nil
}
