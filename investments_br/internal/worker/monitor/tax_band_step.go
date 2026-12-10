package monitor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	minSavingKey      = "min_saving"
	taxStepDefaultDay = 7
)

// TaxBandStep watches lots close to a lower tax rate.
type TaxBandStep struct {
	valuations  domain.ValuationStore
	instruments domain.InstrumentStore
	rules       domain.TaxRules
	events      domain.EventStore
	fx          FX
	today       Today
}

// NewTaxBandStep builds the monitor over the rules the valuation works out the tax with.
func NewTaxBandStep(valuations domain.ValuationStore, instruments domain.InstrumentStore, rules domain.TaxRules, events domain.EventStore, fx FX, today Today) *TaxBandStep {
	return &TaxBandStep{valuations: valuations, instruments: instruments, rules: rules, events: events, fx: fx, today: today}
}

// Name is the event type the monitor records without its notification prefix.
func (m *TaxBandStep) Name() string {
	return strings.TrimPrefix(domain.Events.TaxBandStep, domain.NotificationPrefix)
}

// ValidateParams accepts the days, the least saving and the instruments, and rejects any other setting.
func (m *TaxBandStep) ValidateParams(params Params) error {
	_, _, _, err := taxBandStepSettings(params)

	return err
}

// Run records, for every lot whose next step is near and worth waiting for, one event, once for each step.
func (m *TaxBandStep) Run(ctx context.Context, params Params) error {
	days, minSaving, selection, err := taxBandStepSettings(params)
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
		if !selected(selection, valuation.InstrumentID) || valuation.NetWithheld != "" || len(valuation.Lots) == 0 {
			continue
		}

		if held, err := holds(valuation); err != nil {
			failures = append(failures, err)

			continue
		} else if !held {
			continue
		}

		rule, ok := m.rules.Rule(instrument.TaxCategory)
		if !ok {
			continue
		}

		for _, lot := range valuation.Lots {
			data, ok, err := taxBandStepOf(rule, lot, today, days, minSaving)
			if err != nil {
				failures = append(failures, fmt.Errorf("instrument %d lot %d: %w", instrument.ID, lot.LotID, err))

				continue
			}

			if !ok {
				continue
			}

			data.InstrumentID, data.Name, data.FX = instrument.ID, instrument.Name, rate

			payload, err := json.Marshal(data)
			if err != nil {
				return fmt.Errorf("encoding event data: %w", err)
			}

			subject := strconv.FormatInt(lot.LotID, 10) + "@" + data.StepDate.Format(time.DateOnly)

			if _, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.TaxBandStep, Subject: &subject, Data: payload}); err != nil {
				failures = append(failures, fmt.Errorf("instrument %d lot %d: recording event: %w", instrument.ID, lot.LotID, err))
			}
		}
	}

	return errors.Join(failures...)
}

// taxBandStepOf works out the step of one lot, false when there is none to announce: the lot has no gain, no step ahead
// within days, or the saving is under the least wanted. The gain is held constant, so the saving is the rule's alone.
func taxBandStepOf(rule domain.TaxRule, lot domain.LotTax, today decimal.Date, days int, minSaving domain.Amount) (domain.TaxBandStepData, bool, error) {
	gain, err := domain.NewAmount(lot.Gain)
	if err != nil {
		return domain.TaxBandStepData{}, false, err
	}

	if gain.Sign() <= 0 {
		return domain.TaxBandStepData{}, false, nil
	}

	step, ok := rule.NextStep(lot.DaysHeld)
	if !ok || step-lot.DaysHeld > days {
		return domain.TaxBandStepData{}, false, nil
	}

	stepDate := lot.OpenedOn.AddDate(0, 0, step)
	facts := domain.LotFacts{LotID: lot.LotID, OpenedOn: lot.OpenedOn, Cost: "0", Value: lot.Gain, Paid: lot.Credit}

	now, err := rule.Tax(facts, today)
	if err != nil {
		return domain.TaxBandStepData{}, false, err
	}

	after, err := rule.Tax(facts, stepDate)
	if err != nil {
		return domain.TaxBandStepData{}, false, err
	}

	nowTax, err := domain.NewAmount(now.EstimatedTax)
	if err != nil {
		return domain.TaxBandStepData{}, false, err
	}

	afterTax, err := domain.NewAmount(after.EstimatedTax)
	if err != nil {
		return domain.TaxBandStepData{}, false, err
	}

	saving := nowTax.Minus(afterTax)
	if saving.Sign() <= 0 || saving.Minus(minSaving).Sign() < 0 {
		return domain.TaxBandStepData{}, false, nil
	}

	rateNow, iofNow := rule.Rates(now.DaysHeld)
	rateAfter, iofAfter := rule.Rates(after.DaysHeld)

	return domain.TaxBandStepData{
		LotID: lot.LotID, OpenedOn: lot.OpenedOn, Date: today, StepDate: stepDate, DaysAway: step - lot.DaysHeld, Gain: lot.Gain,
		RateNow: rateNow, RateAfter: rateAfter, IOFNow: iofNow, IOFAfter: iofAfter,
		TaxNow: now.EstimatedTax, TaxAfter: after.EstimatedTax, Saving: saving.Text(),
	}, true, nil
}

func taxBandStepSettings(params Params) (int, domain.Amount, IDSelection, error) {
	if err := params.Unknown(daysKey, minSavingKey, instrumentsKey); err != nil {
		return 0, domain.Amount{}, IDSelection{}, err
	}

	days := taxStepDefaultDay

	if value, ok, err := params.Integer(daysKey); err != nil {
		return 0, domain.Amount{}, IDSelection{}, err
	} else if ok {
		days = value
	}

	if days < 1 {
		return 0, domain.Amount{}, IDSelection{}, fmt.Errorf("setting %q must be at least 1, got %d", daysKey, days)
	}

	text, ok, err := params.Decimal(minSavingKey)
	if err != nil {
		return 0, domain.Amount{}, IDSelection{}, err
	}

	if !ok {
		text = "0"
	}

	minSaving, err := domain.NewAmount(text)
	if err != nil {
		return 0, domain.Amount{}, IDSelection{}, fmt.Errorf("setting %q: %w", minSavingKey, err)
	}

	if minSaving.Sign() < 0 {
		return 0, domain.Amount{}, IDSelection{}, fmt.Errorf("setting %q must not be negative, got %q", minSavingKey, text)
	}

	selection, err := selectionOr(params)

	return days, minSaving, selection, err
}
