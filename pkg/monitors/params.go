package monitors

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
)

const heldWord = "held"

// Params are the settings of one monitor as decoded from YAML: text, numbers,
// booleans, lists and nested mappings. The accessors check the shape a monitor
// needs and name the setting in every error.
type Params map[string]any

// Selection is the instruments a monitor watches: every held instrument, or
// the listed tickers.
type Selection struct {
	Held    bool
	Tickers []string
}

// IDSelection is the instruments a monitor of a server that names them by id watches: every held
// instrument, or the listed ids.
type IDSelection struct {
	Held bool
	IDs  []int
}

// Unknown returns an error naming the first setting, in name order, that is
// not allowed.
func (p Params) Unknown(allowed ...string) error {
	for _, key := range slices.Sorted(maps.Keys(p)) {
		if !slices.Contains(allowed, key) {
			return fmt.Errorf("unknown setting %q", key)
		}
	}

	return nil
}

// Text reads a setting that must be text.
func (p Params) Text(key string) (text string, ok bool, err error) {
	value, ok := p[key]
	if !ok {
		return "", false, nil
	}

	text, isText := value.(string)
	if !isText {
		return "", true, fmt.Errorf("setting %q must be text, got %v", key, value)
	}

	return text, true, nil
}

// Decimal reads a setting written as quoted text and parses it as a decimal.
func (p Params) Decimal(key string) (decimal.Decimal, bool, error) {
	text, ok, err := p.Text(key)
	if err != nil || !ok {
		return "", ok, err
	}

	parsed, err := decimal.Parse(text)
	if err != nil {
		return "", true, fmt.Errorf("setting %q: %w", key, err)
	}

	return parsed, true, nil
}

// Duration reads a setting written as a duration with a unit. A YAML number is
// rejected as having no unit.
func (p Params) Duration(key string) (duration.Duration, bool, error) {
	value, ok := p[key]
	if !ok {
		return duration.Duration{}, false, nil
	}

	text, isText := value.(string)
	if !isText {
		return duration.Duration{}, true, fmt.Errorf("setting %q: duration %v is invalid: the unit is missing", key, value)
	}

	parsed, err := duration.Parse(key, text)

	return parsed, true, err
}

// DurationOr reads a duration setting, the fallback text when it is missing.
func (p Params) DurationOr(key, fallback string) (duration.Duration, error) {
	parsed, ok, err := p.Duration(key)
	if err != nil || ok {
		return parsed, err
	}

	return duration.Parse(key, fallback)
}

// Mappings reads a setting that must be a non-empty list of mappings.
func (p Params) Mappings(key string) ([]Params, bool, error) {
	items, ok, err := p.list(key)
	if err != nil || !ok {
		return nil, ok, err
	}

	mappings := make([]Params, len(items))

	for i, item := range items {
		switch mapping := item.(type) {
		case map[string]any:
			mappings[i] = mapping
		case Params:
			mappings[i] = mapping
		default:
			return nil, true, fmt.Errorf("setting %q item %d must be a mapping", key, i+1)
		}
	}

	return mappings, true, nil
}

// Instruments reads the word held or a non-empty list of distinct tickers,
// normalised to upper case. A single ticker is a list of one.
func (p Params) Instruments(key string) (Selection, bool, error) {
	if word, isText := p[key].(string); isText {
		if strings.ToLower(strings.TrimSpace(word)) == heldWord {
			return Selection{Held: true}, true, nil
		}

		return Selection{}, true, fmt.Errorf("setting %q must be %q or a list of tickers, got %q", key, heldWord, word)
	}

	items, ok, err := p.list(key)
	if err != nil || !ok {
		return Selection{}, ok, err
	}

	var selection Selection

	for _, item := range items {
		ticker, isText := item.(string)
		if ticker = strings.ToUpper(strings.TrimSpace(ticker)); !isText || ticker == "" {
			return Selection{}, true, fmt.Errorf("setting %q must list tickers as text", key)
		}

		if slices.Contains(selection.Tickers, ticker) {
			return Selection{}, true, fmt.Errorf("setting %q lists %q more than once", key, ticker)
		}

		selection.Tickers = append(selection.Tickers, ticker)
	}

	return selection, true, nil
}

// InstrumentIDs reads the word held or a non-empty list of distinct instrument ids, positive whole
// numbers in the order written. A single id is a list of one.
func (p Params) InstrumentIDs(key string) (IDSelection, bool, error) {
	if word, isText := p[key].(string); isText {
		if strings.ToLower(strings.TrimSpace(word)) == heldWord {
			return IDSelection{Held: true}, true, nil
		}

		return IDSelection{}, true, fmt.Errorf("setting %q must be %q or a list of instrument ids, got %q", key, heldWord, word)
	}

	items, ok, err := p.list(key)
	if err != nil || !ok {
		return IDSelection{}, ok, err
	}

	var selection IDSelection

	for _, item := range items {
		id, err := wholeNumber(item)
		if err != nil || id < 1 {
			return IDSelection{}, true, fmt.Errorf("setting %q must list instrument ids as positive whole numbers", key)
		}

		if slices.Contains(selection.IDs, id) {
			return IDSelection{}, true, fmt.Errorf("setting %q lists %d more than once", key, id)
		}

		selection.IDs = append(selection.IDs, id)
	}

	return selection, true, nil
}

// Words reads a setting that must be a non-empty list of distinct words as text, trimmed and in upper case.
func (p Params) Words(key string) ([]string, bool, error) {
	items, ok, err := p.list(key)
	if err != nil || !ok {
		return nil, ok, err
	}

	var words []string

	for _, item := range items {
		text, isText := item.(string)
		if text = strings.ToUpper(strings.TrimSpace(text)); !isText || text == "" {
			return nil, true, fmt.Errorf("setting %q must list words as text", key)
		}

		if slices.Contains(words, text) {
			return nil, true, fmt.Errorf("setting %q lists %q more than once", key, text)
		}

		words = append(words, text)
	}

	return words, true, nil
}

// Integer reads a setting that must be a whole number.
func (p Params) Integer(key string) (int, bool, error) {
	value, ok := p[key]
	if !ok {
		return 0, false, nil
	}

	number, err := wholeNumber(value)
	if err != nil {
		return 0, true, fmt.Errorf("setting %q must be a whole number", key)
	}

	return number, true, nil
}

// wholeNumber reads a YAML number that has no fraction; text is not a number.
func wholeNumber(value any) (int, error) {
	switch number := value.(type) {
	case int:
		return number, nil
	case int64:
		return int(number), nil
	case uint64:
		return int(number), nil //nolint:gosec // monitor settings are small
	case float64:
		if number == math.Trunc(number) {
			return int(number), nil
		}
	}

	return 0, errors.New("not a whole number")
}

func (p Params) list(key string) ([]any, bool, error) {
	value, ok := p[key]
	if !ok {
		return nil, false, nil
	}

	items, isList := value.([]any)
	if !isList || len(items) == 0 {
		return nil, true, fmt.Errorf("setting %q must be a non-empty list", key)
	}

	return items, true, nil
}
