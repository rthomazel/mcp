package monitors

import (
	"context"
	"fmt"
	"slices"
)

// HeldKey is the setting that adds every held instrument to a selection.
const HeldKey = "held_instruments"

// Selection is the instruments a monitor watches: the listed items and, when Held, every held instrument. An item
// is a ticker or an instrument id, whichever the server names instruments by.
type Selection[T comparable] struct {
	Held  bool
	Items []T
}

// TickerSelection reads the held_instruments setting and the list of tickers under key. See selection.
func (p Params) TickerSelection(key string, heldByDefault bool) (Selection[string], error) {
	items, listed, err := p.Instruments(key)
	if err != nil {
		return Selection[string]{}, err
	}

	return selection(p, key, items, listed, heldByDefault)
}

// IDSelection reads the held_instruments setting and the list of instrument ids under key. See selection.
func (p Params) IDSelection(key string, heldByDefault bool) (Selection[int], error) {
	items, listed, err := p.InstrumentIDs(key)
	if err != nil {
		return Selection[int]{}, err
	}

	return selection(p, key, items, listed, heldByDefault)
}

// selection joins the two settings. A selection with neither is an error, unless the monitor watches the held
// instruments by default and sets neither setting.
func selection[T comparable](p Params, key string, items []T, listed, heldByDefault bool) (Selection[T], error) {
	held, heldSet, err := p.Boolean(HeldKey)
	if err != nil {
		return Selection[T]{}, err
	}

	if heldByDefault && !heldSet && !listed {
		held = true
	}

	if !held && !listed {
		return Selection[T]{}, fmt.Errorf("setting %q is required unless %q is true", key, HeldKey)
	}

	return Selection[T]{Held: held, Items: items}, nil
}

// Has is whether an item is in the selection; Held selects every item.
func (s Selection[T]) Has(item T) bool {
	return s.Held || slices.Contains(s.Items, item)
}

// Resolve returns the listed items, then the held ones not listed, so an instrument that is both is watched once.
// listHeld is read only when Held.
func (s Selection[T]) Resolve(ctx context.Context, listHeld func(context.Context) ([]T, error)) ([]T, error) {
	items := slices.Clone(s.Items)

	if !s.Held {
		return items, nil
	}

	held, err := listHeld(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing held instruments: %w", err)
	}

	for _, item := range held {
		if !slices.Contains(items, item) {
			items = append(items, item)
		}
	}

	return items, nil
}
