package monitor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
	"github.com/rthomazel/mcp/pkg/monitors"
)

func (s *fakeStore) GetRecoveryState(_ context.Context, increment domain.Decimal) (domain.RecoveryState, error) {
	s.increment = increment

	return s.recovery, s.drawdownErr
}

func (s *fakeStore) GetInstrumentRecoveryState(_ context.Context, ticker string, increment domain.Decimal) (domain.RecoveryState, error) {
	s.increment = increment

	return s.instrumentRecovery[ticker], s.instrumentErrs[ticker]
}

func recovered() domain.RecoveryState {
	return domain.RecoveryState{
		Date: day(12, 7), Value: "960", DrawdownPercent: "-4", HighDate: day(11, 1), HighValue: "1000",
		LowDate: day(11, 20), LowValue: "888", LowPercent: "-11.2", Level: "-6", RecoveredOn: day(12, 5),
	}
}

func TestPortfolioRecoveryRecordsTheRecoveredLevel(t *testing.T) {
	store := &fakeStore{created: true, recovery: recovered()}
	monitor := NewPortfolioRecovery(store, store)

	assert.Equal(t, "portfolio.recovery", monitor.Name())
	require.NoError(t, monitor.Run(context.Background(), monitors.Params{"increment_pct": "3"}))
	assert.EqualValues(t, "3", store.increment)
	require.Len(t, store.recorded, 1)
	assert.Equal(t, domain.Events.PortfolioRecovery, store.recorded[0].Type)
	assert.Equal(t, "-6@2026-12-05", *store.recorded[0].Subject)

	var data domain.PortfolioRecoveryData
	require.NoError(t, json.Unmarshal(store.recorded[0].Data, &data))
	assert.Equal(t, domain.PortfolioRecoveryData{
		Level: "-6", RecoveredOn: day(12, 5), Date: day(12, 7), DrawdownPercent: "-4", ValueUSD: "960",
		HighDate: day(11, 1), HighValueUSD: "1000", LowDate: day(11, 20), LowPercent: "-11.2",
	}, data)
}

func TestPortfolioRecoveryRecordsNothingWithoutARecoveredLevel(t *testing.T) {
	store := &fakeStore{}

	require.NoError(t, NewPortfolioRecovery(store, store).Run(context.Background(), monitors.Params{"increment_pct": "3"}))
	assert.Empty(t, store.recorded)
}

func TestPortfolioRecoveryRequiresAPositiveIncrement(t *testing.T) {
	monitor := NewPortfolioRecovery(&fakeStore{}, &fakeStore{})

	assert.Error(t, monitor.ValidateParams(nil))
	assert.Error(t, monitor.ValidateParams(monitors.Params{"increment_pct": "0"}))
	assert.Error(t, monitor.ValidateParams(monitors.Params{"increment_pct": "3", "interval": "5d"}))
	assert.NoError(t, monitor.ValidateParams(monitors.Params{"increment_pct": "3"}))
}

func TestInstrumentRecoveryRecordsPerInstrument(t *testing.T) {
	store := &fakeStore{created: true, instrumentRecovery: map[string]domain.RecoveryState{"QQQ": recovered(), "VOO": {}}}
	monitor := NewInstrumentRecovery(store, store)

	assert.Equal(t, "instrument.recovery", monitor.Name())
	require.NoError(t, monitor.Run(context.Background(), monitors.Params{"increment_pct": "3", "instruments": []any{"QQQ", "VOO"}}))
	require.Len(t, store.recorded, 1)
	assert.Equal(t, domain.Events.InstrumentRecovery, store.recorded[0].Type)
	assert.Equal(t, "QQQ@-6@2026-12-05", *store.recorded[0].Subject)

	var data domain.InstrumentRecoveryData
	require.NoError(t, json.Unmarshal(store.recorded[0].Data, &data))
	assert.Equal(t, "QQQ", data.Instrument)
	assert.EqualValues(t, "960", data.Close)
}

func TestInstrumentRecoveryRequiresInstruments(t *testing.T) {
	monitor := NewInstrumentRecovery(&fakeStore{}, &fakeStore{})

	assert.Error(t, monitor.ValidateParams(monitors.Params{"increment_pct": "3"}))
}
