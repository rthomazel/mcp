package domain

import (
	"fmt"
	"strings"
	"unicode"
)

// Identifier types accepted for an instrument identity.
const (
	IdentifierCUSIP = "CUSIP"
	IdentifierISIN  = "ISIN"
	IdentifierFIGI  = "FIGI"
	IdentifierSEDOL = "SEDOL"
)

const (
	cusipLength = 9
	isinLength  = 12
)

// Identifier is one security identifier of an identity, such as a CUSIP.
type Identifier struct {
	Type  string
	Value string
}

// Identity is one dated legal identity of an instrument. ValidTo is the
// inclusive last day, nil while the identity is current.
type Identity struct {
	Name        string
	Identifiers []Identifier
	ValidFrom   Date
	ValidTo     *Date
	Note        string
}

// DraftIdentity is a requested identity change for an instrument, effective
// from EffectiveDate.
type DraftIdentity struct {
	InstrumentID  int
	Name          string
	Identifiers   []Identifier
	EffectiveDate Date
	Note          string
}

// Normalize trims the name and note and upper-cases identifier types and values.
func (d DraftIdentity) Normalize() DraftIdentity {
	d.Name = strings.TrimSpace(d.Name)
	d.Note = strings.TrimSpace(d.Note)
	d.Identifiers = NormalizeIdentifiers(d.Identifiers)

	return d
}

// NormalizeIdentifiers trims and upper-cases types and values.
func NormalizeIdentifiers(identifiers []Identifier) []Identifier {
	normalized := make([]Identifier, 0, len(identifiers))
	for _, identifier := range identifiers {
		normalized = append(normalized, Identifier{
			Type:  strings.ToUpper(strings.TrimSpace(identifier.Type)),
			Value: strings.ToUpper(strings.TrimSpace(identifier.Value)),
		})
	}

	return normalized
}

// Validate checks a normalized draft; it does not normalize.
func (d DraftIdentity) Validate() error {
	if d.Name == "" {
		return fmt.Errorf("%w: identity name is required", ErrInvalidInput)
	}

	if d.EffectiveDate.IsZero() {
		return fmt.Errorf("%w: identity effective date is required", ErrInvalidInput)
	}

	if len(d.Note) > maxIdentityNote {
		return fmt.Errorf("%w: identity note is longer than %d characters", ErrInvalidInput, maxIdentityNote)
	}

	seen := map[string]bool{}

	for _, identifier := range d.Identifiers {
		if err := identifier.Validate(); err != nil {
			return err
		}

		if seen[identifier.Type] {
			return fmt.Errorf("%w: identifier type %s is given twice", ErrInvalidInput, identifier.Type)
		}

		seen[identifier.Type] = true
	}

	return nil
}

const maxIdentityNote = 1000

// Validate checks a normalized identifier.
func (i Identifier) Validate() error {
	var want int

	switch i.Type {
	case IdentifierCUSIP:
		want = cusipLength
	case IdentifierISIN:
		want = isinLength
	case IdentifierFIGI, IdentifierSEDOL:
	default:
		return fmt.Errorf("%w: unknown identifier type %q", ErrInvalidInput, i.Type)
	}

	if i.Value == "" || strings.IndexFunc(i.Value, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) >= 0 {
		return fmt.Errorf("%w: %s must be letters and digits only", ErrInvalidInput, i.Type)
	}

	if want != 0 && len(i.Value) != want {
		return fmt.Errorf("%w: %s must be %d characters, got %q", ErrInvalidInput, i.Type, want, i.Value)
	}

	return nil
}

// SameAs reports whether the two identity descriptions carry the same name and
// identifier set, in any order.
func (d DraftIdentity) SameAs(name string, identifiers []Identifier) bool {
	if d.Name != name || len(d.Identifiers) != len(identifiers) {
		return false
	}

	held := make(map[Identifier]bool, len(identifiers))
	for _, identifier := range identifiers {
		held[identifier] = true
	}

	for _, identifier := range d.Identifiers {
		if !held[identifier] {
			return false
		}
	}

	return true
}
