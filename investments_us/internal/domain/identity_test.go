package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validIdentity() DraftIdentity {
	return DraftIdentity{
		InstrumentID: 1, Name: "Example Successor ETF", EffectiveDate: time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC),
		Identifiers: []Identifier{{Type: "isin", Value: " us1234567890 "}},
	}
}

func TestDraftIdentityNormalizeAndValidate(t *testing.T) {
	draft := validIdentity().Normalize()

	assert.Equal(t, []Identifier{{Type: IdentifierISIN, Value: "US1234567890"}}, draft.Identifiers)
	require.NoError(t, draft.Validate())

	cases := map[string]func(*DraftIdentity){
		"no name":          func(d *DraftIdentity) { d.Name = "" },
		"no date":          func(d *DraftIdentity) { d.EffectiveDate = time.Time{} },
		"unknown type":     func(d *DraftIdentity) { d.Identifiers[0].Type = "TICKER" },
		"short isin":       func(d *DraftIdentity) { d.Identifiers[0].Value = "US032108664" },
		"non alphanumeric": func(d *DraftIdentity) { d.Identifiers[0].Value = "US03210866-9" },
		"empty value":      func(d *DraftIdentity) { d.Identifiers[0] = Identifier{Type: IdentifierFIGI} },
		"duplicate type": func(d *DraftIdentity) {
			d.Identifiers = append(d.Identifiers, Identifier{Type: IdentifierISIN, Value: "US0987654321"})
		},
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			bad := validIdentity().Normalize()
			bad.Identifiers = append([]Identifier(nil), bad.Identifiers...)
			mutate(&bad)

			assert.ErrorIs(t, bad.Validate(), ErrInvalidInput)
		})
	}
}

func TestDraftIdentitySameAs(t *testing.T) {
	draft := DraftIdentity{Name: "A", Identifiers: []Identifier{{"CUSIP", "037833100"}, {"ISIN", "US0378331005"}}}

	assert.True(t, draft.SameAs("A", []Identifier{{"ISIN", "US0378331005"}, {"CUSIP", "037833100"}}), "order does not matter")
	assert.False(t, draft.SameAs("B", draft.Identifiers))
	assert.False(t, draft.SameAs("A", draft.Identifiers[:1]))
	assert.False(t, draft.SameAs("A", []Identifier{{"CUSIP", "037833100"}, {"ISIN", "US0000000000"}}))
}
