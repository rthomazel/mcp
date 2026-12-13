package monitor

import (
	"context"
	"fmt"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

// daysBetween is the whole days from one date to a later one, negative when it is earlier.
func daysBetween(from, to decimal.Date) int { return int(to.Sub(from).Hours() / 24) }

// selectionOr reads the optional instruments settings, held by default.
func selectionOr(params Params) (Selection, error) {
	return params.IDSelection(instrumentsKey, true)
}

// minHeldValue is the gross value in BRL under which a holding is dust, such as a cent left on a redeemed investment, and
// is not held.
const minHeldValue = "0.10"

// holds is whether a valuation is of a holding that is held: it has a gross value of at least minHeldValue. A liability
// is not.
func holds(valuation domain.Valuation) (bool, error) {
	if valuation.Class == domain.ClassLiability || valuation.GrossValue == "" {
		return false, nil
	}

	gross, err := domain.NewAmount(valuation.GrossValue)
	if err != nil {
		return false, fmt.Errorf("instrument %d: %w", valuation.InstrumentID, err)
	}

	minimum, err := domain.NewAmount(minHeldValue)
	if err != nil {
		return false, err
	}

	return gross.Minus(minimum).Sign() >= 0, nil
}

// terms of the registered instruments by id, only those that have them.
func termsByID(ctx context.Context, instruments domain.InstrumentStore) (map[int]domain.Instrument, error) {
	list, err := instruments.ListInstruments(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing instruments: %w", err)
	}

	byID := make(map[int]domain.Instrument, len(list))
	for _, instrument := range list {
		byID[instrument.ID] = instrument
	}

	return byID, nil
}
