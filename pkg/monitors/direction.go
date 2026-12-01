package monitors

import (
	"fmt"
	"strings"
)

// The setting and its values.
const (
	DirectionKey  = "direction"
	DirectionUp   = "up"
	DirectionDown = "down"
	DirectionBoth = "both"
)

// Direction is the side of a move a monitor watches.
type Direction string

// DirectionFrom reads the optional direction setting, both when omitted.
func DirectionFrom(params Params) (Direction, error) {
	text, ok, err := params.Text(DirectionKey)
	if err != nil {
		return "", err
	}

	if !ok {
		return DirectionBoth, nil
	}

	switch value := Direction(strings.ToLower(strings.TrimSpace(text))); value {
	case DirectionUp, DirectionDown, DirectionBoth:
		return value, nil
	default:
		return "", fmt.Errorf("setting %q must be up, down or both, got %q", DirectionKey, text)
	}
}

// Watches reports whether the monitor Watches a move up or down.
func (d Direction) Watches(side Direction) bool { return d == DirectionBoth || d == side }
