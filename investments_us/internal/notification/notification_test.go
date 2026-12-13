package notification

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

type fakeUpdates struct {
	domain.UpdateStore

	updates []domain.Update
	err     error
}

func (s *fakeUpdates) List(context.Context, domain.UpdateFilter) ([]domain.Update, error) {
	return s.updates, s.err
}

func TestRenderers(t *testing.T) {
	day := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	other := day.AddDate(0, 0, -1)
	data, err := json.Marshal(domain.SnapshotIncompleteData{Date: day})
	require.NoError(t, err)

	event := domain.Event{Type: domain.Events.SnapshotIncomplete, Data: data}
	renderers := NewRenderers(&fakeUpdates{updates: []domain.Update{
		{DateFrom: &other, DateTo: &other, ErrorMessage: "wrong day"},
		{DateFrom: &day, DateTo: &day, ErrorMessage: "VOO missing price"},
	}})

	text, err := renderers[domain.Events.SnapshotIncomplete][defaultFormat].RenderPlainText(context.Background(), event)
	require.NoError(t, err)
	assert.Contains(t, text, "26-01-05")
	assert.Contains(t, text, "VOO missing price")
	assert.NotContains(t, text, "wrong day")

	empty := NewRenderers(&fakeUpdates{})
	text, err = empty[domain.Events.SnapshotIncomplete][defaultFormat].RenderPlainText(context.Background(), event)
	require.NoError(t, err)
	assert.Contains(t, text, "no run was recorded")

	failing := NewRenderers(&fakeUpdates{err: errors.New("db")})
	_, err = failing[domain.Events.SnapshotIncomplete][defaultFormat].RenderPlainText(context.Background(), event)
	assert.Error(t, err)

	_, err = empty[domain.Events.SnapshotIncomplete][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: []byte("[")})
	assert.Error(t, err)

	failed, err := json.Marshal(domain.NotificationFailedData{EventID: 1, EventType: "notification.snapshot.incomplete", RecordedAt: day, Failures: 10})
	require.NoError(t, err)

	text, err = renderers[domain.Events.NotificationFailed][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: failed})
	require.NoError(t, err)
	assert.Contains(t, text, "notification.snapshot.incomplete")
	assert.Contains(t, text, "10")
}

func TestPortfolioDrawdownRenderer(t *testing.T) {
	day := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	data, err := json.Marshal(domain.PortfolioDrawdownData{
		Level: "-6", CrossedOn: day.AddDate(0, 0, -2), Date: day, DrawdownPercent: "-7.2",
		ValueUSD: "92800", HighDate: day.AddDate(0, 0, -19), HighValueUSD: "100000",
	})
	require.NoError(t, err)

	renderer := NewRenderers(&fakeUpdates{})[domain.Events.PortfolioDrawdown][defaultFormat]

	text, err := renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	require.NoError(t, err)
	assert.Equal(t, "Securities worth $92800 26-11-20, -7.2% drawdown from $100000 26-11-01. Below -6% since 26-11-18.\n"+
		"This value change is affected by sales and withdrawals.", text)

	_, err = renderer.RenderPlainText(context.Background(), domain.Event{Data: []byte("[")})
	assert.Error(t, err)
}

func TestPortfolioATHRenderer(t *testing.T) {
	day := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	last := day.AddDate(0, 0, -16)
	renderer := NewRenderers(&fakeUpdates{})[domain.Events.PortfolioATH][defaultFormat]

	data, err := json.Marshal(domain.PortfolioATHData{
		Date: day, ValueUSD: "110000", PreviousHighDate: day.AddDate(0, 0, -3), PreviousHighValueUSD: "108000",
		IncreaseUSD: "2000", IncreasePercent: "1.851851", LastAnnouncedDate: &last,
	})
	require.NoError(t, err)

	text, err := renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	require.NoError(t, err)
	assert.Equal(t, "Securities at all-time high $110000.00 26-11-20, +$2000.00 (+1.9%) over $108000.00 26-11-17. Last announced 26-11-04.\n"+
		"This value change is affected by sales and withdrawals.", text)

	data, err = json.Marshal(domain.PortfolioATHData{
		Date: day, ValueUSD: "2", PreviousHighValueUSD: "1", IncreaseUSD: "1", IncreasePercent: "1",
	})
	require.NoError(t, err)

	text, err = renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	require.NoError(t, err)
	assert.NotContains(t, text, "Last announced")

	_, err = renderer.RenderPlainText(context.Background(), domain.Event{Data: []byte("[")})
	assert.Error(t, err)
}

func TestPortfolioMovementRenderer(t *testing.T) {
	day := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	renderer := NewRenderers(&fakeUpdates{})[domain.Events.PortfolioMovement][defaultFormat]

	data, err := json.Marshal(domain.PortfolioMovementData{
		Date: day, Direction: "down", Window: "3d", StartDate: day.AddDate(0, 0, -3), StartValueUSD: "100000",
		EndValueUSD: "96000", MarketUSD: "-3456", MarketPercent: "-3.456", TradesUSD: "-544",
		Gainers: []domain.Contributor{{Symbol: "GLD", MovementUSD: "120"}},
		Losers:  []domain.Contributor{{Symbol: "QQQ", MovementUSD: "-2000"}, {Symbol: "VOO", MovementUSD: "-1576"}},
	})
	require.NoError(t, err)

	text, err := renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	require.NoError(t, err)
	assert.Contains(t, text, "Portfolio fell 3.5% over 3d.\n")
	assert.Contains(t, text, "from $100000.00 to $96000.00: market -$3456.00, trades -$544.00")
	assert.Contains(t, text, "Largest gains: GLD +$120.00.")
	assert.Contains(t, text, "Largest losses: QQQ -$2000.00, VOO -$1576.00.")
	assert.Contains(t, text, "This value change is affected by sales and withdrawals.")

	data, err = json.Marshal(domain.PortfolioMovementData{
		Date: day, Direction: "up", Window: "1d", StartValueUSD: "100", EndValueUSD: "110", MarketUSD: "10", MarketPercent: "0.5", TradesUSD: "0",
	})
	require.NoError(t, err)

	text, err = renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	require.NoError(t, err)
	assert.Contains(t, text, "Portfolio rose 0.5% over 1d.")
	assert.NotContains(t, text, "Largest")

	_, err = renderer.RenderPlainText(context.Background(), domain.Event{Data: []byte("[")})
	assert.Error(t, err)
}

func TestRenderersRoundDollarsToCents(t *testing.T) {
	day := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	renderers := NewRenderers(&fakeUpdates{})

	ath, err := json.Marshal(domain.PortfolioATHData{
		Date: day, ValueUSD: "1296.29535", PreviousHighValueUSD: "1295.004", IncreaseUSD: "1.29135", IncreasePercent: "0.0997",
	})
	require.NoError(t, err)

	text, err := renderers[domain.Events.PortfolioATH][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: ath})
	require.NoError(t, err)
	assert.Contains(t, text, "$1296.30 26-11-20")
	assert.Contains(t, text, "+$1.29 (+0.1%) over $1295.00")

	movement, err := json.Marshal(domain.PortfolioMovementData{
		Date: day, Direction: "up", Window: "1d", StartValueUSD: "1000.004", EndValueUSD: "1034.5", MarketUSD: "0.004",
		MarketPercent: "0.0004", TradesUSD: "-0.006", Gainers: []domain.Contributor{{Symbol: "VOO", MovementUSD: "34.555"}},
	})
	require.NoError(t, err)

	text, err = renderers[domain.Events.PortfolioMovement][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: movement})
	require.NoError(t, err)
	assert.Contains(t, text, "Portfolio rose 0.0% over 1d.")
	assert.Contains(t, text, "from $1000.00 to $1034.50: market +$0.00, trades -$0.01")
	assert.Contains(t, text, "VOO +$34.56.", "halves round away from zero")

	_, err = renderers[domain.Events.PortfolioMovement][defaultFormat].RenderPlainText(context.Background(),
		domain.Event{Data: []byte(`{"market_percent":"1","market_usd":"abc"}`)})
	assert.Error(t, err)
}

func TestPortfolioDrawdownRendererRounding(t *testing.T) {
	renderer := NewRenderers(&fakeUpdates{})[domain.Events.PortfolioDrawdown][defaultFormat]

	for percent, want := range map[string]string{
		"-7.2": "-7.2% drawdown", "-7.24": "-7.2% drawdown", "-7.25": "-7.3% drawdown", "-7.2999999": "-7.3% drawdown",
		"-7": "-7.0% drawdown", "-12.3456789": "-12.3% drawdown", "-99.96": "-100.0% drawdown",
	} {
		data, err := json.Marshal(domain.PortfolioDrawdownData{
			Level: "-3", DrawdownPercent: domain.Decimal(percent), ValueUSD: "90", HighValueUSD: "100",
		})
		require.NoError(t, err)

		text, err := renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
		require.NoError(t, err)
		assert.Contains(t, text, want, percent)
	}

	data, err := json.Marshal(domain.PortfolioDrawdownData{Level: "-3", DrawdownPercent: "abc"})
	require.NoError(t, err)

	_, err = renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	assert.Error(t, err)
}

func TestAllocationDriftRenderer(t *testing.T) {
	day := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	renderer := NewRenderers(&fakeUpdates{})[domain.Events.AllocationDrift][defaultFormat]
	maximum, minimum := domain.Decimal("15"), domain.Decimal("5")

	data, err := json.Marshal(domain.AllocationDriftData{
		Group: "us-core", Side: "above", Date: day, StayStart: day.AddDate(0, 0, -3), AllocationPercent: "17.456789",
		MaxPercent: &maximum, Members: []domain.MemberAllocation{{Symbol: "VOO", AllocationPercent: "10.04"}, {Symbol: "VTI", AllocationPercent: "7.416789"}},
	})
	require.NoError(t, err)

	text, err := renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	require.NoError(t, err)
	assert.Equal(t, "us-core allocation 17.5%, above its max of 15.0% since 26-11-17. Members: VOO 10.0%, VTI 7.4%. Trades also move it.", text)

	data, err = json.Marshal(domain.AllocationDriftData{Group: "gold", Side: "below", Date: day, StayStart: day, AllocationPercent: "4.96", MinPercent: &minimum})
	require.NoError(t, err)

	text, err = renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	require.NoError(t, err)
	assert.Equal(t, "gold allocation 4.96%, below its min of 5.00% since 26-11-20. Trades also move it.", text,
		"a rounding that would show the bound reached keeps two decimals")

	data, err = json.Marshal(domain.AllocationDriftData{Group: "gold", Side: "below", AllocationPercent: "4"})
	require.NoError(t, err)

	_, err = renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	assert.Error(t, err, "a side without its bound")

	_, err = renderer.RenderPlainText(context.Background(), domain.Event{Data: []byte("[")})
	assert.Error(t, err)
}

func TestPriceVolatilityRenderer(t *testing.T) {
	day := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	renderer := NewRenderers(&fakeUpdates{})[domain.Events.PriceVolatility][defaultFormat]

	data, err := json.Marshal(domain.PriceVolatilityData{
		Instrument: "QQQ", Date: day, Direction: "down", Window: "5d", Lookback: "3mo", StartDate: day.AddDate(0, 0, -5),
		MovePercent: "-4.3456789", Variation: "-2.449", Threshold: "2", VolatilityPercent: "1.7742", Moves: 61,
	})
	require.NoError(t, err)

	text, err := renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	require.NoError(t, err)
	assert.Equal(t, "QQQ -4.3% over 5d, 2.45σ. Usual move +1.8%, 3mo.", text)

	data, err = json.Marshal(domain.PriceVolatilityData{Instrument: "QQQ", Direction: "up", MovePercent: "x"})
	require.NoError(t, err)

	_, err = renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	assert.Error(t, err)

	_, err = renderer.RenderPlainText(context.Background(), domain.Event{Data: []byte("[")})
	assert.Error(t, err)
}

func TestPortfolioDrawdownRendererWholeDollars(t *testing.T) {
	renderer := NewRenderers(&fakeUpdates{})[domain.Events.PortfolioDrawdown][defaultFormat]

	data, err := json.Marshal(domain.PortfolioDrawdownData{
		Level: "-3", DrawdownPercent: "-3.5", ValueUSD: "96499.5", HighValueUSD: "100000.49",
	})
	require.NoError(t, err)

	text, err := renderer.RenderPlainText(context.Background(), domain.Event{Data: data})
	require.NoError(t, err)
	assert.Contains(t, text, "from $100000 ")
	assert.Contains(t, text, "worth $96500 ")
	assert.NotContains(t, text, "96499")
	assert.NotContains(t, text, "100000.49")
}

func TestInstrumentRenderers(t *testing.T) {
	day := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	last := day.AddDate(0, 0, -20)
	renderers := NewRenderers(&fakeUpdates{})

	target, err := json.Marshal(domain.PriceTargetData{
		Instrument: "QQQ", Price: "232", Date: day, Low: "230.004", High: "236.995", Close: "234.5",
	})
	require.NoError(t, err)

	text, err := renderers[domain.Events.PriceTarget][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: target})
	require.NoError(t, err)
	assert.Equal(t, "QQQ hit target $232.00, close: $234.50.", text)
	assert.NotContains(t, text, "Note:")

	target, err = json.Marshal(domain.PriceTargetData{Instrument: "QQQ", Price: "232", Date: day, Low: "230", High: "236", Close: "234", Note: "add to the position"})
	require.NoError(t, err)

	text, err = renderers[domain.Events.PriceTarget][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: target})
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(text, "\nNote: add to the position"), text)

	drawdown, err := json.Marshal(domain.InstrumentDrawdownData{
		Instrument: "QQQ", Level: "-5", CrossedOn: day.AddDate(0, 0, -2), Date: day, DrawdownPercent: "-7.2499",
		Close: "400.125", HighDate: day.AddDate(0, 0, -30), HighClose: "431.239",
	})
	require.NoError(t, err)

	text, err = renderers[domain.Events.InstrumentDrawdown][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: drawdown})
	require.NoError(t, err)
	assert.Equal(t, "QQQ closed at $400.13 26-11-20, -7.2% drawdown from $431.24 26-10-21. Below -5% since 26-11-18.", text)

	high, err := json.Marshal(domain.InstrumentATHData{
		Instrument: "QQQ", Date: day, Close: "450.999", PreviousHighDate: day.AddDate(0, 0, -3), PreviousHigh: "447.001",
		IncreasePercent: "0.8948", LastAnnouncedDate: &last,
	})
	require.NoError(t, err)

	text, err = renderers[domain.Events.InstrumentATH][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: high})
	require.NoError(t, err)
	assert.Equal(t, "QQQ closed at all-time high $451.00 26-11-20, +0.9% over $447.00 26-11-17. Last announced 26-10-31.", text)

	recovery, err := json.Marshal(domain.InstrumentRecoveryData{
		Instrument: "QQQ", Level: "-6", RecoveredOn: day.AddDate(0, 0, -2), Date: day, DrawdownPercent: "-4.9499",
		Close: "190.001", HighDate: day.AddDate(0, 0, -30), HighClose: "200", LowDate: day.AddDate(0, 0, -10), LowPercent: "-11.2",
	})
	require.NoError(t, err)

	text, err = renderers[domain.Events.InstrumentRecovery][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: recovery})
	require.NoError(t, err)
	assert.Equal(t, "QQQ closed at $190.00 26-11-20, -4.9% from $200.00 26-10-21. Above -6% since 26-11-18, after a low of -11.2% on 26-11-10.", text)

	portfolio, err := json.Marshal(domain.PortfolioRecoveryData{
		Level: "-6", RecoveredOn: day.AddDate(0, 0, -2), Date: day, DrawdownPercent: "-4", ValueUSD: "96000",
		HighDate: day.AddDate(0, 0, -30), HighValueUSD: "100000", LowDate: day.AddDate(0, 0, -10), LowPercent: "-11.2",
	})
	require.NoError(t, err)

	text, err = renderers[domain.Events.PortfolioRecovery][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: portfolio})
	require.NoError(t, err)
	assert.Equal(t, "Securities worth $96000 26-11-20, -4.0% from $100000 26-10-21. Above -6% since 26-11-18, after a low of -11.2% on 26-11-10.\n"+valueChangeNote, text)

	for eventType := range map[string]bool{domain.Events.InstrumentRecovery: true, domain.Events.PortfolioRecovery: true} {
		_, err = renderers[eventType][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: []byte("[")})
		assert.Error(t, err, eventType)
	}

	for eventType := range map[string]bool{domain.Events.PriceTarget: true, domain.Events.InstrumentDrawdown: true, domain.Events.InstrumentATH: true} {
		_, err = renderers[eventType][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: []byte("[")})
		assert.Error(t, err, eventType)
	}

	bad, err := json.Marshal(domain.InstrumentDrawdownData{Instrument: "QQQ", DrawdownPercent: "abc"})
	require.NoError(t, err)

	_, err = renderers[domain.Events.InstrumentDrawdown][defaultFormat].RenderPlainText(context.Background(), domain.Event{Data: bad})
	assert.Error(t, err)
}
