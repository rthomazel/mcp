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

func TestMoney(t *testing.T) {
	rate := &domain.FXRate{Currency: "USD", Rate: "5.5726", Date: day("2026-11-27")}

	require.Equal(t, "R$ 12.345,67", Money("12345.67", nil))
	require.Equal(t, "R$ 12.345,67 (US$ 2,215.42 at 5.5726 on 2026-11-27)", Money("12345.67", rate))
	require.Equal(t, "R$ -100,00 (US$ -17.94 at 5.5726 on 2026-11-27)", Money("-100", rate))

	euro := &domain.FXRate{Currency: "EUR", Rate: "6.03", Date: day("2026-11-27")}
	require.Equal(t, "R$ 603,00 (€ 100.00 at 6.03 on 2026-11-27)", Money("603", euro))

	require.Equal(t, "R$ 10,00", Money("10", &domain.FXRate{Currency: "USD", Rate: "0"}), "a bad rate shows BRL alone")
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
	require.Equal(t, "There are no snapshots for 2026-12-01. The latest snapshot run that covered it failed, from 2026-11-24 to 2026-12-01, and saved 3 rows: valuing 2026-12-01: boom.", text)

	text = render(t, domain.Events.SnapshotIncomplete, store, `{"date":"2026-12-02T00:00:00Z"}`)
	require.Contains(t, text, "no snapshot run is recorded")

	_, err := NewRenderers(store)[domain.Events.SnapshotIncomplete][DefaultFormat].RenderPlainText(context.Background(), outbox.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestDataRunFailedRenderer(t *testing.T) {
	text := render(t, domain.Events.DataRunFailed, nil,
		`{"data_type":"prices","status":"incomplete","started_at":"2026-12-02T22:00:00Z","records_updated":4,"date_from":"2026-11-30T00:00:00Z","date_to":"2026-12-02T00:00:00Z","provider":"brapi","error_message":"IMAB11: brapi answered 429"}`)
	require.Equal(t, "The latest prices run incomplete (provider brapi). It started at 2026-12-02T22:00:00Z and stored 4 records, covering 2026-11-30 to 2026-12-02. IMAB11: brapi answered 429", text)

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
	require.Equal(t, "BOVA11 reached its target of R$ 125,50 (US$ 25.10 at 5 on 2026-11-30) on 2026-12-01: "+
		"low R$ 124,00 (US$ 24.80 at 5 on 2026-11-30), high R$ 126,00 (US$ 25.20 at 5 on 2026-11-30), "+
		"close R$ 125,00 (US$ 25.00 at 5 on 2026-11-30). Note: sell a third", text)

	_, err = (&PriceTargetRenderer{}).RenderPlainText(context.Background(), domain.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestPriceVolatilityRenderer(t *testing.T) {
	event := domain.Event{Data: []byte(`{"instrument_id":4,"name":"BOVA11","date":"2026-12-01T00:00:00Z","direction":"up",` +
		`"window":"1d","lookback":"3mo","start_date":"2026-11-30T00:00:00Z","move_percent":"2.43","variation":"2.4",` +
		`"threshold":"2","volatility_percent":"1.01","moves":60,"close":"125"}`)}

	text, err := (&PriceVolatilityRenderer{}).RenderPlainText(context.Background(), event)
	require.NoError(t, err)
	require.Equal(t, "BOVA11 moved +2.4% over 1d, from 2026-11-30 to 2026-12-01: 2.4 standard deviations against a threshold of 2, "+
		"with a usual move of +1.0% over the last 3mo (60 moves). Close: R$ 125,00.", text)

	_, err = (&PriceVolatilityRenderer{}).RenderPlainText(context.Background(), domain.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestInstrumentExtremeRenderers(t *testing.T) {
	ctx := context.Background()

	text, err := (&InstrumentDrawdownRenderer{}).RenderPlainText(ctx, domain.Event{Data: []byte(
		`{"instrument_id":4,"name":"BOVA11","level":"-10","crossed_on":"2026-11-25T00:00:00Z","date":"2026-12-01T00:00:00Z",` +
			`"drawdown_percent":"-12","close":"88","high_date":"2026-06-01T00:00:00Z","high_close":"100"}`)})
	require.NoError(t, err)
	require.Equal(t, "BOVA11 closed at R$ 88,00 on 2026-12-01, -12.0% from its all-time high of R$ 100,00 on 2026-06-01. "+
		"It has been at or below -10% since 2026-11-25.", text)

	text, err = (&InstrumentATHRenderer{}).RenderPlainText(ctx, domain.Event{Data: []byte(
		`{"instrument_id":4,"name":"BOVA11","date":"2026-12-01T00:00:00Z","close":"110","previous_high_date":"2026-06-01T00:00:00Z",` +
			`"previous_high":"100","increase_percent":"10","last_announced_date":"2026-11-10T00:00:00Z"}`)})
	require.NoError(t, err)
	require.Equal(t, "BOVA11 closed at a new all-time high of R$ 110,00 on 2026-12-01, +10.0% over the previous high of R$ 100,00 "+
		"on 2026-06-01. The last high announced was on 2026-11-10.", text)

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
	require.Equal(t, "The assets were worth R$ 910.000,00 on 2026-12-01, -9.0% from their all-time high of R$ 1.000.000,00 on 2026-06-01. "+
		"They have been at or below -6% since 2026-11-25. The series includes deposits, redemptions and accrual, not only the market.", text)

	text, err = (&PortfolioATHRenderer{}).RenderPlainText(ctx, domain.Event{Data: []byte(
		`{"date":"2026-12-01T00:00:00Z","value":"1100000","previous_high_date":"2026-06-01T00:00:00Z","previous_high":"1000000",` +
			`"increase_percent":"10","last_announced_date":"2026-11-10T00:00:00Z"}`)})
	require.NoError(t, err)
	require.Equal(t, "The assets reached a new all-time high of R$ 1.100.000,00 on 2026-12-01, +10.0% over the previous high of "+
		"R$ 1.000.000,00 on 2026-06-01. The last high announced was on 2026-11-10. "+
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
	require.Equal(t, "CDB A, lot 7 opened on 2026-06-10, pays less tax from 2026-12-08, in 5 days. The income tax rate goes from 22.5% to 20% "+
		"and the transaction tax from 0% to 0% of the gain. With a gain of R$ 1.000,00 held constant, the estimated tax goes from "+
		"R$ 225,00 to R$ 200,00: waiting saves R$ 25,00.", text)

	text, err = (&TaxBandStepRenderer{}).RenderPlainText(context.Background(), event("1"))
	require.NoError(t, err)
	require.Contains(t, text, "from 2026-12-08, tomorrow.")

	_, err = (&TaxBandStepRenderer{}).RenderPlainText(context.Background(), domain.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestPortfolioMovementRenderer(t *testing.T) {
	event := domain.Event{Data: []byte(`{"date":"2026-12-01T00:00:00Z","direction":"up","window":"1d","start_date":"2026-11-30T00:00:00Z",` +
		`"start_value":"2000","end_value":"2600","market":"50","market_percent":"2.5","trades":"550",` +
		`"gainers":[{"instrument_id":4,"name":"BOVA11","movement":"100"}],"losers":[{"instrument_id":5,"name":"Fund A","movement":"-50"}]}`)}

	text, err := (&PortfolioMovementRenderer{}).RenderPlainText(context.Background(), event)
	require.NoError(t, err)
	require.Equal(t, "The marked holdings moved +2.5% (R$ 50,00) with the market over 1d, from 2026-11-30 to 2026-12-01. "+
		"Their value went from R$ 2.000,00 to R$ 2.600,00: R$ 50,00 from prices and R$ 550,00 from trades. "+
		"Largest gains: BOVA11 R$ 100,00. Largest losses: Fund A R$ -50,00.", text)

	_, err = (&PortfolioMovementRenderer{}).RenderPlainText(context.Background(), domain.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestAllocationDriftRenderer(t *testing.T) {
	event := domain.Event{Data: []byte(`{"group":"equity","side":"above","date":"2026-12-01T00:00:00Z","stay_start":"2026-11-17T00:00:00Z",` +
		`"allocation_percent":"17.5","max_percent":"15","members":[{"instrument_id":4,"name":"BOVA11","allocation_percent":"10","value":"1000"}]}`)}

	text, err := (&AllocationDriftRenderer{}).RenderPlainText(context.Background(), event)
	require.NoError(t, err)
	require.Equal(t, "The group equity is above its band on 2026-12-01: 17.5% of the assets against a maximum of 15%, "+
		"outside it since 2026-11-17. Allocation also moves with trades and accrual, not only prices. "+
		"Members: BOVA11 10% (R$ 1.000,00).", text)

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
	require.Equal(t, "BOVA11 outperformed CDI over 30d, from 2026-11-02 to 2026-12-01: +5.0% against +1.0%, a spread of 4 points "+
		"against a threshold of 2. Price return, without payouts. Price: R$ 125,00.", text)

	text, err = (&InstrumentPerformanceRenderer{}).RenderPlainText(context.Background(), event("down"))
	require.NoError(t, err)
	require.Contains(t, text, "BOVA11 underperformed CDI")

	_, err = (&InstrumentPerformanceRenderer{}).RenderPlainText(context.Background(), domain.Event{Data: []byte(`x`)})
	require.Error(t, err)
}

func TestHoldingRenderers(t *testing.T) {
	ctx := context.Background()
	fx := `,"fx":{"currency":"USD","rate":"5","date":"2026-11-30T00:00:00Z"}`

	maturity := domain.Event{Data: []byte(`{"name":"CDB A","maturity_date":"2026-12-20T00:00:00Z","days_remaining":17,"gross_value":"1000","net_value":"950"` + fx + `}`)}
	text, err := (&HoldingMaturityRenderer{}).RenderPlainText(ctx, maturity)
	require.NoError(t, err)
	require.Contains(t, text, "CDB A matures on 2026-12-20, in 17 days")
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
