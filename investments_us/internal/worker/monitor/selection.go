package monitor

import (
	"context"
	"fmt"
	"slices"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

const heldInstrumentsKey = "held_instruments"

// Selection is the instruments a monitor watches: the listed tickers and, when Held, every held instrument.
type Selection struct {
	Held    bool
	Tickers []string
}

// tickersOf resolves a selection to tickers: the listed ones, then the symbols held on the latest snapshot date that are not listed.
func tickersOf(ctx context.Context, store domain.MonitorStore, selection Selection) ([]string, error) {
	tickers := slices.Clone(selection.Tickers)

	if !selection.Held {
		return tickers, nil
	}

	held, err := store.ListHeldTickers(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing held tickers: %w", err)
	}

	for _, ticker := range held {
		if !slices.Contains(tickers, ticker) {
			tickers = append(tickers, ticker)
		}
	}

	return tickers, nil
}

// selectionFrom reads the held_instruments and instruments settings, at least one of which must select something.
func selectionFrom(params Params) (Selection, error) {
	held, _, err := params.Boolean(heldInstrumentsKey)
	if err != nil {
		return Selection{}, err
	}

	tickers, ok, err := params.Instruments(instrumentsKey)
	if err != nil {
		return Selection{}, err
	}

	if !held && !ok {
		return Selection{}, fmt.Errorf("setting %q is required unless %q is true", instrumentsKey, heldInstrumentsKey)
	}

	return Selection{Held: held, Tickers: tickers}, nil
}
