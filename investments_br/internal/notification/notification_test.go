package notification

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/outbox"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

func day(value string) decimal.Date {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}

	return parsed
}

func TestSignedBRL(t *testing.T) {
	require.Equal(t, "+R$ 1.000,00", SignedBRL("1000"))
	require.Equal(t, "-R$ 50,50", SignedBRL("-50.5"))
}

func TestBRL(t *testing.T) {
	for in, want := range map[decimal.Decimal]string{
		"12345.67":    "R$ 12.345,67",
		"0":           "R$ 0,00",
		"999.999":     "R$ 1.000,00",
		"-1234567.8":  "R$ -1.234.567,80",
		"1000000":     "R$ 1.000.000,00",
		"12.345":      "R$ 12,35",
		"not a money": "not a money",
	} {
		require.Equal(t, want, BRL(in), string(in))
	}
}

func TestPercent(t *testing.T) {
	require.Equal(t, "-3.4%", Percent("-3.449"))
	require.Equal(t, "+1.0%", Percent("0.96"))
	require.Equal(t, "+0.0%", Percent("0"))
	require.Equal(t, "x%", Percent("x"))
}

type updates struct{ rows []updatelog.Update }

func (u *updates) Record(context.Context, updatelog.Update) error { return nil }

func (u *updates) List(context.Context, updatelog.Filter) ([]updatelog.Update, error) {
	return u.rows, nil
}

func render(t *testing.T, eventType string, store updatelog.Store, data string) string {
	t.Helper()

	renderer := NewRenderers(store)[eventType][DefaultFormat]
	require.NotNil(t, renderer, eventType)

	text, err := renderer.RenderPlainText(context.Background(), outbox.Event{Type: eventType, Data: []byte(data)})
	require.NoError(t, err)

	return text
}

func TestSnapshotIncompleteRenderer(t *testing.T) {
	from, to := day("2026-11-24"), day("2026-12-01")
	store := &updates{rows: []updatelog.Update{
		{DataType: "snapshots", Status: "failed", DateFrom: &from, DateTo: &to, RecordsUpdated: 3, ErrorMessage: "valuing 2026-12-01: boom"},
	}}

	text := render(t, domain.Events.SnapshotIncomplete, store, `{"date":"2026-12-01T00:00:00Z"}`)
	require.Equal(t, "There are no snapshots for 26-12-01. The latest snapshot run that covered it failed, from 26-11-24 to 26-12-01, and saved 3 rows: valuing 2026-12-01: boom.", text)

	text = render(t, domain.Events.SnapshotIncomplete, store, `{"date":"2026-12-02T00:00:00Z"}`)
	require.Contains(t, text, "no snapshot run is recorded")

	_, err := NewRenderers(store)[domain.Events.SnapshotIncomplete][DefaultFormat].RenderPlainText(context.Background(), outbox.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestDataRunFailedRenderer(t *testing.T) {
	text := render(t, domain.Events.DataRunFailed, nil,
		`{"data_type":"prices","status":"incomplete","started_at":"2026-12-02T22:00:00Z","records_updated":4,"date_from":"2026-11-30T00:00:00Z","date_to":"2026-12-02T00:00:00Z","provider":"brapi","error_message":"IMAB11: brapi answered 429"}`)
	require.Equal(t, "The latest prices run incomplete (provider brapi). It started at 2026-12-02T22:00:00Z and stored 4 records, covering 26-11-30 to 26-12-02. IMAB11: brapi answered 429", text)

	text = render(t, domain.Events.DataRunFailed, nil, `{"data_type":"snapshots","status":"failed","started_at":"2026-12-02T23:00:00Z","records_updated":0}`)
	require.Equal(t, "The latest snapshots run failed. It started at 2026-12-02T23:00:00Z and stored 0 records.", text)
}

func TestNotificationFailedRenderer(t *testing.T) {
	text := render(t, domain.Events.NotificationFailed, nil, `{"event_id":9,"event_type":"notification.price.target","recorded_at":"2026-12-02T09:00:00Z","failures":10}`)
	require.Equal(t, "Delivery of a notification.price.target notification recorded at 2026-12-02T09:00:00Z was given up on after 10 failed attempts.", text)
}

func TestPriceTargetRenderer(t *testing.T) {
	event := domain.Event{Data: []byte(`{"instrument_id":4,"name":"BOVA11","price":"125.5","date":"2026-12-01T00:00:00Z",` +
		`"low":"124","high":"126","close":"125","note":"sell a third","fx":{"currency":"USD","rate":"5","date":"2026-11-30T00:00:00Z"}}`)}

	text, err := (&PriceTargetRenderer{}).RenderPlainText(context.Background(), event)
	require.NoError(t, err)
	require.Equal(t, "BOVA11 hit target R$ 125,50, close: R$ 125,00.\nNote: sell a third", text)

	_, err = (&PriceTargetRenderer{}).RenderPlainText(context.Background(), domain.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestPriceVolatilityRenderer(t *testing.T) {
	event := domain.Event{Data: []byte(`{"instrument_id":4,"name":"BOVA11","date":"2026-12-01T00:00:00Z","direction":"up",` +
		`"window":"1d","lookback":"3mo","start_date":"2026-11-30T00:00:00Z","move_percent":"2.43","variation":"2.4",` +
		`"threshold":"2","volatility_percent":"1.01","moves":60,"close":"125"}`)}

	text, err := (&PriceVolatilityRenderer{}).RenderPlainText(context.Background(), event)
	require.NoError(t, err)
	require.Equal(t, "BOVA11 +2.4% over 1d, 2.40σ. Usual move +1.0%, 3mo. Close: R$ 125,00.", text)

	_, err = (&PriceVolatilityRenderer{}).RenderPlainText(context.Background(), domain.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestInstrumentExtremeRenderers(t *testing.T) {
	ctx := context.Background()

	text, err := (&InstrumentDrawdownRenderer{}).RenderPlainText(ctx, domain.Event{Data: []byte(
		`{"instrument_id":4,"name":"BOVA11","level":"-10","crossed_on":"2026-11-25T00:00:00Z","date":"2026-12-01T00:00:00Z",` +
			`"drawdown_percent":"-12","close":"88","high_date":"2026-06-01T00:00:00Z","high_close":"100"}`)})
	require.NoError(t, err)
	require.Equal(t, "BOVA11 closed at R$ 88,00 26-12-01, -12.0% drawdown from R$ 100,00 26-06-01. Below -10% since 26-11-25.", text)

	text, err = (&InstrumentATHRenderer{}).RenderPlainText(ctx, domain.Event{Data: []byte(
		`{"instrument_id":4,"name":"BOVA11","date":"2026-12-01T00:00:00Z","close":"110","previous_high_date":"2026-06-01T00:00:00Z",` +
			`"previous_high":"100","increase_percent":"10","last_announced_date":"2026-11-10T00:00:00Z"}`)})
	require.NoError(t, err)
	require.Equal(t, "BOVA11 closed at all-time high R$ 110,00 26-12-01, +10.0% over R$ 100,00 26-06-01. Last announced 26-11-10.", text)

	for _, renderer := range []interface {
		RenderPlainText(context.Context, domain.Event) (string, error)
	}{&InstrumentDrawdownRenderer{}, &InstrumentATHRenderer{}} {
		_, err := renderer.RenderPlainText(ctx, domain.Event{Data: []byte(`x`)})
		require.Error(t, err)
	}
}

func TestPortfolioExtremeRenderers(t *testing.T) {
	ctx := context.Background()

	text, err := (&PortfolioDrawdownRenderer{}).RenderPlainText(ctx, domain.Event{Data: []byte(
		`{"level":"-6","crossed_on":"2026-11-25T00:00:00Z","date":"2026-12-01T00:00:00Z","drawdown_percent":"-9",` +
			`"value":"910000","high_date":"2026-06-01T00:00:00Z","high_value":"1000000"}`)})
	require.NoError(t, err)
	require.Equal(t, "Assets worth R$ 910.000,00 26-12-01, -9.0% drawdown from R$ 1.000.000,00 26-06-01. Below -6% since 26-11-25.\n"+
		"The series includes deposits, redemptions and accrual, not only the market.", text)

	text, err = (&PortfolioATHRenderer{}).RenderPlainText(ctx, domain.Event{Data: []byte(
		`{"date":"2026-12-01T00:00:00Z","value":"1100000","previous_high_date":"2026-06-01T00:00:00Z","previous_high":"1000000",` +
			`"increase_percent":"10","last_announced_date":"2026-11-10T00:00:00Z"}`)})
	require.NoError(t, err)
	require.Equal(t, "Assets at all-time high R$ 1.100.000,00 26-12-01, +10.0% over R$ 1.000.000,00 26-06-01. Last announced 26-11-10.\n"+
		"The series includes deposits, redemptions and accrual, not only the market.", text)

	text, err = (&PortfolioATHRenderer{}).RenderPlainText(ctx, domain.Event{Data: []byte(
		`{"date":"2026-12-01T00:00:00Z","value":"1100000","previous_high_date":"2026-06-01T00:00:00Z","previous_high":"1000000",` +
			`"increase":"100000","increase_percent":"10"}`)})
	require.NoError(t, err)
	require.Equal(t, "Assets at all-time high R$ 1.100.000,00 26-12-01, +R$ 100.000,00 (+10.0%) over R$ 1.000.000,00 26-06-01.\n"+
		"The series includes deposits, redemptions and accrual, not only the market.", text)

	for _, renderer := range []interface {
		RenderPlainText(context.Context, domain.Event) (string, error)
	}{&PortfolioDrawdownRenderer{}, &PortfolioATHRenderer{}} {
		_, err := renderer.RenderPlainText(ctx, domain.Event{Data: []byte(`x`)})
		require.Error(t, err)
	}
}

func TestTaxBandStepRenderer(t *testing.T) {
	event := func(daysAway string) domain.Event {
		return domain.Event{Data: []byte(`{"instrument_id":4,"name":"CDB A","lot_id":7,"opened_on":"2026-06-10T00:00:00Z",` +
			`"date":"2026-12-03T00:00:00Z","step_date":"2026-12-08T00:00:00Z","days_away":` + daysAway + `,"gain":"1000",` +
			`"rate_now":"22.5","rate_after":"20","iof_now":"0","iof_after":"0","tax_now":"225","tax_after":"200","saving":"25"}`)}
	}

	text, err := (&TaxBandStepRenderer{}).RenderPlainText(context.Background(), event("5"))
	require.NoError(t, err)
	require.Equal(t, "CDB A, lot 7 (opened 26-06-10), pays less tax from 26-12-08, in 5 days.\n"+
		"Income tax 22.5% → 20%, IOF 0% → 0%. On a gain of R$ 1.000,00, tax goes from R$ 225,00 to R$ 200,00: waiting saves R$ 25,00.", text)

	text, err = (&TaxBandStepRenderer{}).RenderPlainText(context.Background(), event("1"))
	require.NoError(t, err)
	require.Contains(t, text, "from 26-12-08, tomorrow.")

	_, err = (&TaxBandStepRenderer{}).RenderPlainText(context.Background(), domain.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestPortfolioMovementRenderer(t *testing.T) {
	event := domain.Event{Data: []byte(`{"date":"2026-12-01T00:00:00Z","direction":"up","window":"1d","start_date":"2026-11-30T00:00:00Z",` +
		`"start_value":"2000","end_value":"2600","market":"50","market_percent":"2.5","trades":"550",` +
		`"gainers":[{"instrument_id":4,"name":"BOVA11","movement":"100"}],"losers":[{"instrument_id":5,"name":"Fund A","movement":"-50"}]}`)}

	text, err := (&PortfolioMovementRenderer{}).RenderPlainText(context.Background(), event)
	require.NoError(t, err)
	require.Equal(t, "Portfolio rose 2.5% over 1d.\n"+
		"Assets value went from R$ 2.000,00 to R$ 2.600,00: market R$ 50,00, trades R$ 550,00.\n"+
		"Largest gains: BOVA11 R$ 100,00.\nLargest losses: Fund A R$ -50,00.", text)

	_, err = (&PortfolioMovementRenderer{}).RenderPlainText(context.Background(), domain.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestAllocationDriftRenderer(t *testing.T) {
	event := domain.Event{Data: []byte(`{"group":"equity","side":"above","date":"2026-12-01T00:00:00Z","stay_start":"2026-11-17T00:00:00Z",` +
		`"allocation_percent":"17.5","max_percent":"15","members":[{"instrument_id":4,"name":"BOVA11","allocation_percent":"10","value":"1000"}]}`)}

	text, err := (&AllocationDriftRenderer{}).RenderPlainText(context.Background(), event)
	require.NoError(t, err)
	require.Equal(t, "equity allocation 17.5%, above its max of 15.0% since 26-11-17. "+
		"Members: BOVA11 10.0% R$ 1.000,00. Trades and accrual also move it.", text)

	long := domain.Event{Data: []byte(`{"group":"equity","side":"above","date":"2026-12-01T00:00:00Z","stay_start":"2026-11-17T00:00:00Z",` +
		`"allocation_percent":"17.5432198765","max_percent":"15","members":[{"instrument_id":4,"name":"BOVA11","allocation_percent":"10.0449123","value":"1000"}]}`)}

	text, err = (&AllocationDriftRenderer{}).RenderPlainText(context.Background(), long)
	require.NoError(t, err)
	require.Equal(t, "equity allocation 17.5%, above its max of 15.0% since 26-11-17. "+
		"Members: BOVA11 10.0% R$ 1.000,00. Trades and accrual also move it.", text)

	close := domain.Event{Data: []byte(`{"group":"equity","side":"above","date":"2026-12-01T00:00:00Z","stay_start":"2026-11-17T00:00:00Z",` +
		`"allocation_percent":"15.0412","max_percent":"15"}`)}

	text, err = (&AllocationDriftRenderer{}).RenderPlainText(context.Background(), close)
	require.NoError(t, err)
	require.Contains(t, text, "equity allocation 15.04%, above its max of 15.00% since")

	_, err = (&AllocationDriftRenderer{}).RenderPlainText(context.Background(), domain.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestInstrumentPerformanceRenderer(t *testing.T) {
	event := func(direction string) domain.Event {
		return domain.Event{Data: []byte(`{"instrument_id":4,"name":"BOVA11","benchmark":"CDI","date":"2026-12-01T00:00:00Z","direction":"` + direction + `",` +
			`"window":"30d","start_date":"2026-11-02T00:00:00Z","return":"5","benchmark_return":"1","spread":"4","threshold":"2","close":"125"}`)}
	}

	text, err := (&InstrumentPerformanceRenderer{}).RenderPlainText(context.Background(), event("up"))
	require.NoError(t, err)
	require.Equal(t, "BOVA11 outperformed over 30d: +5.0%. CDI +1.0%. Spread +4.0. Last: R$ 125,00. Excludes payouts.", text)

	text, err = (&InstrumentPerformanceRenderer{}).RenderPlainText(context.Background(), event("down"))
	require.NoError(t, err)
	require.Contains(t, text, "BOVA11 underperformed over 30d")

	_, err = (&InstrumentPerformanceRenderer{}).RenderPlainText(context.Background(), domain.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestHoldingRenderers(t *testing.T) {
	ctx := context.Background()
	fx := `,"fx":{"currency":"USD","rate":"5","date":"2026-11-30T00:00:00Z"}`

	maturity := domain.Event{Data: []byte(`{"name":"CDB A","maturity_date":"2026-12-20T00:00:00Z","days_remaining":17,"gross_value":"1000","net_value":"950"` + fx + `}`)}
	text, err := (&HoldingMaturityRenderer{}).RenderPlainText(ctx, maturity)
	require.NoError(t, err)
	require.Contains(t, text, "CDB A matures on 26-12-20, in 17 days")
	require.Contains(t, text, "estimated net value")

	overdue := domain.Event{Data: []byte(`{"name":"CDB A","maturity_date":"2026-12-01T00:00:00Z","days_remaining":-2,"gross_value":"1000"}`)}
	text, err = (&HoldingMaturityRenderer{}).RenderPlainText(ctx, overdue)
	require.NoError(t, err)
	require.Contains(t, text, "2 days ago and it is still held")

	coupon := domain.Event{Data: []byte(`{"name":"Debenture","scheduled_date":"2026-11-16T00:00:00Z","days_ago":17,"expected":"12.00"}`)}
	text, err = (&HoldingCouponDueRenderer{}).RenderPlainText(ctx, coupon)
	require.NoError(t, err)
	require.Contains(t, text, "add_transaction")
	require.Contains(t, text, "R$ 12,00")

	stale := domain.Event{Data: []byte(`{"name":"Note","days_old":23,"report_date":"2026-11-10T00:00:00Z","report_value":"1000"}`)}
	text, err = (&ReportStaleRenderer{}).RenderPlainText(ctx, stale)
	require.NoError(t, err)
	require.Contains(t, text, "23 days old")
	require.Contains(t, text, "record_value")

	none := domain.Event{Data: []byte(`{"name":"Note","days_old":30}`)}
	text, err = (&ReportStaleRenderer{}).RenderPlainText(ctx, none)
	require.NoError(t, err)
	require.Contains(t, text, "has no report yet")

	for _, renderer := range []interface {
		RenderPlainText(context.Context, domain.Event) (string, error)
	}{&HoldingMaturityRenderer{}, &HoldingCouponDueRenderer{}, &ReportStaleRenderer{}} {
		_, err := renderer.RenderPlainText(ctx, domain.Event{Data: []byte(`x`)})
		require.Error(t, err)
	}
}

func TestRecoveryRenderers(t *testing.T) {
	ctx := context.Background()

	text, err := (&PortfolioRecoveryRenderer{}).RenderPlainText(ctx, domain.Event{Data: []byte(
		`{"level":"-6","recovered_on":"2026-12-05T00:00:00Z","date":"2026-12-07T00:00:00Z","drawdown_percent":"-4",` +
			`"value":"960000","high_date":"2026-11-01T00:00:00Z","high_value":"1000000","low_date":"2026-11-20T00:00:00Z","low_percent":"-11.2"}`)})
	require.NoError(t, err)
	require.Equal(t, "Assets worth R$ 960.000,00 26-12-07, -4.0% from R$ 1.000.000,00 26-11-01. Above -6% since 26-12-05, after a low of -11.2% on 26-11-20.\n"+
		"The series includes deposits, redemptions and accrual, not only the market.", text)

	text, err = (&InstrumentRecoveryRenderer{}).RenderPlainText(ctx, domain.Event{Data: []byte(
		`{"name":"Fund","level":"-4","recovered_on":"2026-12-05T00:00:00Z","date":"2026-12-07T00:00:00Z","drawdown_percent":"-3.9",` +
			`"close":"1.98","high_date":"2026-10-09T00:00:00Z","high_close":"2.06","low_date":"2026-10-26T00:00:00Z","low_percent":"-7"}`)})
	require.NoError(t, err)
	require.Equal(t, "Fund closed at R$ 1,98 26-12-07, -3.9% from R$ 2,06 26-10-09. Above -4% since 26-12-05, after a low of -7.0% on 26-10-26.", text)

	for _, renderer := range []interface {
		RenderPlainText(context.Context, domain.Event) (string, error)
	}{&PortfolioRecoveryRenderer{}, &InstrumentRecoveryRenderer{}} {
		_, err := renderer.RenderPlainText(ctx, domain.Event{Data: []byte(`x`)})
		require.Error(t, err)
	}
}
