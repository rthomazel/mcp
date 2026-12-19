package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

func identityDay(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func registerIdentityETF(t *testing.T, store *Stores, symbol, name string) domain.Instrument {
	t.Helper()

	instrument, err := store.RegisterInstrument(context.Background(), domain.Instrument{
		Symbol: symbol, Exchange: "NYSE ARCA", Name: name, Currency: "USD", InstrumentType: "ETF",
	})
	require.NoError(t, err)

	return instrument
}

func TestInstrumentIdentityMerger(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	fund := registerIdentityETF(t, store, "ABCD", "Example Fund ETF")

	old := domain.Identifier{Type: "ISIN", Value: "US0987654321"}
	successor := domain.Identifier{Type: "ISIN", Value: "US1234567890"}

	_, err := store.RecordInstrumentIdentity(ctx, domain.DraftIdentity{
		InstrumentID: fund.ID, Name: "Example Fund ETF", Identifiers: []domain.Identifier{old},
		EffectiveDate: identityDay(2014, 1, 2),
	})
	require.NoError(t, err)

	_, err = store.RecordInstrumentIdentity(ctx, domain.DraftIdentity{
		InstrumentID: fund.ID, Name: "Example Successor ETF", Identifiers: []domain.Identifier{successor},
		EffectiveDate: identityDay(2024, 3, 15), Note: "1-for-1 merger",
	})
	require.NoError(t, err)

	history, err := store.ListInstrumentIdentities(ctx, fund.ID)
	require.NoError(t, err)
	require.Len(t, history, 2)
	assert.Equal(t, "Example Fund ETF", history[0].Name)
	require.NotNil(t, history[0].ValidTo)
	assert.Equal(t, identityDay(2024, 3, 14), *history[0].ValidTo)
	assert.Equal(t, []domain.Identifier{old}, history[0].Identifiers)
	assert.Equal(t, "Example Successor ETF", history[1].Name)
	assert.Nil(t, history[1].ValidTo)
	assert.Equal(t, "1-for-1 merger", history[1].Note)

	list, err := store.ListInstruments(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "Example Successor ETF", list[0].Name, "the displayed name follows the current identity")
	assert.Equal(t, []domain.Identifier{successor}, list[0].Identifiers, "the list carries only the current identifiers")

	for _, probe := range []struct {
		identifier domain.Identifier
		date       time.Time
		found      bool
	}{
		{old, identityDay(2024, 3, 14), true},
		{old, identityDay(2024, 3, 15), false},
		{successor, identityDay(2024, 3, 15), true},
		{successor, identityDay(2024, 3, 14), false},
		{domain.Identifier{Type: "ISIN", Value: "us1234567890"}, identityDay(2026, 12, 1), true},
	} {
		found, err := store.FindInstrumentByIdentifier(ctx, probe.identifier, probe.date)
		require.NoError(t, err)

		if probe.found {
			require.NotNil(t, found, "%v on %v", probe.identifier, probe.date)
			assert.Equal(t, "ABCD", found.Symbol)
		} else {
			assert.Nil(t, found, "%v on %v", probe.identifier, probe.date)
		}
	}
}

func TestInstrumentIdentityRejections(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	first := registerIdentityETF(t, store, "AAA", "First")
	second := registerIdentityETF(t, store, "BBB", "Second")
	shared := domain.Identifier{Type: "CUSIP", Value: "037833100"}

	_, err := store.RecordInstrumentIdentity(ctx, domain.DraftIdentity{
		InstrumentID: first.ID, Name: "First", Identifiers: []domain.Identifier{shared}, EffectiveDate: identityDay(2020, 1, 1),
	})
	require.NoError(t, err)

	_, err = store.RecordInstrumentIdentity(ctx, domain.DraftIdentity{
		InstrumentID: second.ID, Name: "Second", Identifiers: []domain.Identifier{shared}, EffectiveDate: identityDay(2021, 1, 1),
	})
	assert.ErrorIs(t, err, domain.ErrInvalidInput, "an identifier held by another instrument")

	repeat := domain.DraftIdentity{
		InstrumentID: first.ID, Name: "First", Identifiers: []domain.Identifier{shared}, EffectiveDate: identityDay(2022, 1, 1),
	}
	_, err = store.RecordInstrumentIdentity(ctx, repeat)
	assert.ErrorIs(t, err, domain.ErrInvalidInput, "a repeat of the current identity")

	earlier := domain.DraftIdentity{InstrumentID: first.ID, Name: "Renamed", EffectiveDate: identityDay(2020, 1, 1)}
	_, err = store.RecordInstrumentIdentity(ctx, earlier)
	assert.ErrorIs(t, err, domain.ErrInvalidInput, "not after the current identity's start")

	_, err = store.RecordInstrumentIdentity(ctx, domain.DraftIdentity{InstrumentID: 999, Name: "X", EffectiveDate: identityDay(2020, 1, 1)})
	assert.ErrorIs(t, err, domain.ErrInstrumentNotFound)

	_, err = store.ListInstrumentIdentities(ctx, 999)
	assert.ErrorIs(t, err, domain.ErrInstrumentNotFound)

	history, err := store.ListInstrumentIdentities(ctx, first.ID)
	require.NoError(t, err)
	require.Len(t, history, 1, "rejected changes leave the chain untouched")
	assert.Nil(t, history[0].ValidTo)

	// Once the first instrument moves on, the identifier is free for another one.
	_, err = store.RecordInstrumentIdentity(ctx, domain.DraftIdentity{
		InstrumentID: first.ID, Name: "First renamed", EffectiveDate: identityDay(2021, 6, 1),
	})
	require.NoError(t, err)

	_, err = store.RecordInstrumentIdentity(ctx, domain.DraftIdentity{
		InstrumentID: second.ID, Name: "Second", Identifiers: []domain.Identifier{shared}, EffectiveDate: identityDay(2021, 6, 1),
	})
	require.NoError(t, err)

	_, err = store.FindInstrumentByIdentifier(ctx, domain.Identifier{Type: "TICKER", Value: "X"}, identityDay(2021, 6, 1))
	assert.ErrorIs(t, err, domain.ErrInvalidInput)
}
