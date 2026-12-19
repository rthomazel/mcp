package handlers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

// identityStore records identity calls over the canned instruments.
type identityStore struct {
	fakeStore

	drafted    domain.DraftIdentity
	identities []domain.Identity
	found      *domain.Instrument
	foundArgs  domain.Identifier
	err        error
}

func (s *identityStore) RecordInstrumentIdentity(_ context.Context, draft domain.DraftIdentity) (domain.Identity, error) {
	s.drafted = draft

	return domain.Identity{Name: draft.Name, Identifiers: draft.Identifiers, ValidFrom: draft.EffectiveDate, Note: draft.Note}, s.err
}

func (s *identityStore) ListInstrumentIdentities(context.Context, int) ([]domain.Identity, error) {
	return s.identities, s.err
}

func (s *identityStore) FindInstrumentByIdentifier(_ context.Context, identifier domain.Identifier, _ domain.Date) (*domain.Instrument, error) {
	s.foundArgs = identifier

	return s.found, s.err
}

func identityHandler(store *identityStore) *Handler {
	stores := store.bundle(store)

	return New(stores, nil, 0)
}

func TestRecordInstrumentIdentity(t *testing.T) {
	store := &identityStore{fakeStore: fakeStore{instruments: twoInstruments()}}

	result, err := identityHandler(store).HandleRecordInstrumentIdentity(context.Background(), request(map[string]any{
		"symbol": "vti", "name": "Total Market II", "effective_date": "2026-11-03", "note": "renamed",
		"identifiers": []any{map[string]any{"type": "isin", "value": "US9229087690"}},
	}))

	body := decode(t, result, err).(map[string]any)
	assert.Equal(t, "Total Market II", body["name"])
	assert.Equal(t, "2026-11-03", body["valid_from"])
	assert.Nil(t, body["valid_to"])
	assert.Equal(t, 1, store.drafted.InstrumentID)
	assert.Equal(t, []domain.Identifier{{Type: "isin", Value: "US9229087690"}}, store.drafted.Identifiers)
	assert.NotContains(t, text(t, result), `"id"`)
}

func TestRecordInstrumentIdentityRejectsBadInput(t *testing.T) {
	store := &identityStore{fakeStore: fakeStore{instruments: twoInstruments()}}
	handler := identityHandler(store)

	for name, args := range map[string]map[string]any{
		"no name":         {"symbol": "VTI", "effective_date": "2026-11-03"},
		"no date":         {"symbol": "VTI", "name": "X"},
		"bad identifiers": {"symbol": "VTI", "name": "X", "effective_date": "2026-11-03", "identifiers": "CUSIP"},
		"unknown symbol":  {"symbol": "NOPE", "name": "X", "effective_date": "2026-11-03"},
	} {
		t.Run(name, func(t *testing.T) {
			result, err := handler.HandleRecordInstrumentIdentity(context.Background(), request(args))
			require.NoError(t, err)
			assert.True(t, result.IsError)
			assert.Zero(t, store.drafted.InstrumentID, "nothing is recorded")
		})
	}
}

func TestGetInstrumentIdentitiesAndFind(t *testing.T) {
	to := day(2)
	store := &identityStore{
		fakeStore: fakeStore{instruments: twoInstruments()},
		identities: []domain.Identity{
			{Name: "Old", Identifiers: []domain.Identifier{{Type: "CUSIP", Value: "037833100"}}, ValidFrom: day(1), ValidTo: &to},
			{Name: "New", ValidFrom: day(3)},
		},
		found: &domain.Instrument{Symbol: "VTI", Exchange: "NYSE", Name: "New", Currency: "USD", InstrumentType: "ETF"},
	}
	handler := identityHandler(store)

	result, err := handler.HandleGetInstrumentIdentities(context.Background(), request(map[string]any{"symbol": "VTI"}))
	body := decode(t, result, err).(map[string]any)
	identities := body["identities"].([]any)
	require.Len(t, identities, 2)
	assert.Equal(t, "2026-11-02", identities[0].(map[string]any)["valid_to"])
	assert.Nil(t, identities[1].(map[string]any)["valid_to"])

	result, err = handler.HandleFindInstrumentByIdentifier(context.Background(), request(map[string]any{
		"type": "cusip", "value": "037833100", "date": "2026-11-01",
	}))
	body = decode(t, result, err).(map[string]any)
	assert.Equal(t, "VTI", body["instrument"].(map[string]any)["symbol"])
	assert.Equal(t, domain.Identifier{Type: "cusip", Value: "037833100"}, store.foundArgs)

	store.found = nil
	result, err = handler.HandleFindInstrumentByIdentifier(context.Background(), request(map[string]any{
		"type": "CUSIP", "value": "037833100", "date": "2026-11-01",
	}))
	body = decode(t, result, err).(map[string]any)
	assert.Nil(t, body["instrument"])
}

func TestListInstrumentsShowsOnlyCurrentIdentifiers(t *testing.T) {
	instruments := twoInstruments()
	instruments[0].Identifiers = []domain.Identifier{{Type: "ISIN", Value: "US9229087690"}}
	store := &fakeStore{instruments: instruments}

	result, err := newHandler(store, &fakeProvider{}).HandleListInstruments(context.Background(), request(nil))

	body := decode(t, result, err).([]any)
	assert.Len(t, body[0].(map[string]any)["identifiers"], 1)
	assert.NotContains(t, body[1], "identifiers", "no identifiers, no clutter")
	assert.NotContains(t, text(t, result), "valid_from", "the history is not part of the list")
}
