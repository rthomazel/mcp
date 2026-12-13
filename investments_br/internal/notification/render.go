package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/notify"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

// DefaultFormat is the only format of a notification: plain text.
const DefaultFormat = notify.DefaultFormat

// SnapshotIncompleteRenderer describes the missing snapshots of a business day.
type SnapshotIncompleteRenderer struct {
	updates updatelog.Store
}

// DataRunFailedRenderer describes a run of a job that did not end well.
type DataRunFailedRenderer struct{}

// PriceTargetRenderer describes a price range that reached a target.
type PriceTargetRenderer struct{}

// PriceVolatilityRenderer describes a price move that is large against the instrument's usual moves.
type PriceVolatilityRenderer struct{}

// InstrumentDrawdownRenderer describes an instrument that fell to a level below its all-time high.
type InstrumentDrawdownRenderer struct{}

// InstrumentATHRenderer describes an instrument that closed at a new all-time high.
type InstrumentATHRenderer struct{}

// InstrumentRecoveryRenderer describes an instrument that rose back above a level of its drawdown.
type InstrumentRecoveryRenderer struct{}

// PortfolioRecoveryRenderer describes the assets rising back above a level of their drawdown.
type PortfolioRecoveryRenderer struct{}

// PortfolioDrawdownRenderer describes the assets falling to a level below their all-time high.
type PortfolioDrawdownRenderer struct{}

// PortfolioATHRenderer describes the assets reaching a new all-time high.
type PortfolioATHRenderer struct{}

// PortfolioMovementRenderer describes a move of the marked holdings caused by prices.
type PortfolioMovementRenderer struct{}

// AllocationDriftRenderer describes a group of holdings outside its allocation band.
type AllocationDriftRenderer struct{}

// InstrumentPerformanceRenderer describes an instrument that under- or outperformed its benchmark.
type InstrumentPerformanceRenderer struct{}

// HoldingMaturityRenderer, HoldingCouponDueRenderer and ReportStaleRenderer remind the operator of what a holding needs.
type (
	HoldingMaturityRenderer  struct{}
	HoldingCouponDueRenderer struct{}
	ReportStaleRenderer      struct{}
)

// TaxBandStepRenderer tells the operator a lot is close to a lower tax rate and what waiting is worth.
type TaxBandStepRenderer struct{}

// NotificationFailedRenderer announces an event whose delivery was given up on.
type NotificationFailedRenderer struct{}

// seriesNote is the closing line of the portfolio messages.
const seriesNote = "The series includes deposits, redemptions and accrual, not only the market."

// NewRenderers returns the renderer of each notifying event type by format.
func NewRenderers(updates updatelog.Store) map[string]map[string]notify.Renderer {
	return map[string]map[string]notify.Renderer{
		domain.Events.SnapshotIncomplete: {DefaultFormat: &SnapshotIncompleteRenderer{updates: updates}},
		domain.Events.DataRunFailed:      {DefaultFormat: &DataRunFailedRenderer{}},
		domain.Events.PriceTarget:        {DefaultFormat: &PriceTargetRenderer{}},
		domain.Events.PriceVolatility:    {DefaultFormat: &PriceVolatilityRenderer{}},
		domain.Events.InstrumentDrawdown: {DefaultFormat: &InstrumentDrawdownRenderer{}},
		domain.Events.InstrumentATH:      {DefaultFormat: &InstrumentATHRenderer{}},
		domain.Events.PortfolioMovement:  {DefaultFormat: &PortfolioMovementRenderer{}},
		domain.Events.PortfolioDrawdown:  {DefaultFormat: &PortfolioDrawdownRenderer{}},
		domain.Events.PortfolioATH:       {DefaultFormat: &PortfolioATHRenderer{}},
		domain.Events.InstrumentRecovery: {DefaultFormat: &InstrumentRecoveryRenderer{}},
		domain.Events.PortfolioRecovery:  {DefaultFormat: &PortfolioRecoveryRenderer{}},
		domain.Events.AllocationDrift:    {DefaultFormat: &AllocationDriftRenderer{}},
		domain.Events.InstrumentPerf:     {DefaultFormat: &InstrumentPerformanceRenderer{}},
		domain.Events.HoldingMaturity:    {DefaultFormat: &HoldingMaturityRenderer{}},
		domain.Events.HoldingCouponDue:   {DefaultFormat: &HoldingCouponDueRenderer{}},
		domain.Events.ReportStale:        {DefaultFormat: &ReportStaleRenderer{}},
		domain.Events.TaxBandStep:        {DefaultFormat: &TaxBandStepRenderer{}},
		domain.Events.NotificationFailed: {DefaultFormat: &NotificationFailedRenderer{}},
	}
}

// RenderPlainText names the date and the snapshot run that covered it, or that no run was recorded.
func (r *SnapshotIncompleteRenderer) RenderPlainText(ctx context.Context, event domain.Event) (string, error) {
	var data domain.SnapshotIncompleteData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding snapshot incomplete data: %w", err)
	}

	updates, err := r.updates.List(ctx, updatelog.Filter{DataType: domain.DataTypeSnapshots})
	if err != nil {
		return "", fmt.Errorf("listing snapshot runs: %w", err)
	}

	date := notify.ShortDate(data.Date)

	for _, update := range updates {
		if update.DateFrom == nil || update.DateTo == nil || data.Date.Before(*update.DateFrom) || data.Date.After(*update.DateTo) {
			continue
		}

		text := fmt.Sprintf("There are no snapshots for %s. The latest snapshot run that covered it %s, from %s to %s, and saved %d rows",
			date, update.Status, notify.ShortDate(*update.DateFrom), notify.ShortDate(*update.DateTo), update.RecordsUpdated)
		if update.ErrorMessage != "" {
			text += ": " + update.ErrorMessage
		}

		return text + ".", nil
	}

	return fmt.Sprintf("There are no snapshots for %s and no snapshot run is recorded for it: the daily job did not run.", date), nil
}

// RenderPlainText names the data type, the status and the run, with the error it logged.
func (r *DataRunFailedRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.DataRunFailedData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding data run failed data: %w", err)
	}

	var text strings.Builder

	fmt.Fprintf(&text, "The latest %s run %s", data.DataType, data.Status)

	if data.Provider != "" {
		fmt.Fprintf(&text, " (provider %s)", data.Provider)
	}

	fmt.Fprintf(&text, ". It started at %s and stored %d records", data.StartedAt, data.RecordsUpdated)

	if data.DateFrom != nil && data.DateTo != nil {
		fmt.Fprintf(&text, ", covering %s to %s", notify.ShortDate(*data.DateFrom), notify.ShortDate(*data.DateTo))
	}

	text.WriteString(".")

	if data.ErrorMessage != "" {
		text.WriteString(" " + data.ErrorMessage)
	}

	return text.String(), nil
}

// RenderPlainText names the failed event's type, recorded time and attempts, never its payload.
func (r *NotificationFailedRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.NotificationFailedData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding notification failed data: %w", err)
	}

	return fmt.Sprintf("Delivery of a %s notification recorded at %s was given up on after %d failed attempts.",
		data.EventType, data.RecordedAt.Format(time.RFC3339), data.Failures), nil
}

// RenderPlainText names the instrument, the target and the day's range, with the target's note.
func (r *PriceTargetRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PriceTargetData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding price target data: %w", err)
	}

	text := fmt.Sprintf("%s hit target %s, close: %s.", data.Name, BRL(data.Price), BRL(data.Close))
	if data.Note != "" {
		text += "\nNote: " + data.Note
	}

	return text, nil
}

// RenderPlainText names the instrument, the move and how many standard deviations it is, and the close.
func (r *PriceVolatilityRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PriceVolatilityData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding price volatility data: %w", err)
	}

	variation, err := notify.StdDevs(data.Variation)
	if err != nil {
		return "", fmt.Errorf("rounding variation: %w", err)
	}

	return fmt.Sprintf("%s %s over %s, %sσ. Usual move %s, %s. Close: %s.",
		data.Name, Percent(data.MovePercent), data.Window, variation, Percent(data.VolatilityPercent), data.Lookback, BRL(data.Close)), nil
}

// RenderPlainText names the instrument, its close, the drawdown from the high, the level and when the stay at it began.
func (r *InstrumentDrawdownRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.InstrumentDrawdownData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding instrument drawdown data: %w", err)
	}

	return notify.Drawdown{
		Lead: data.Name + " closed at", Value: BRL(data.Close), Date: data.Date, Percent: Percent(data.DrawdownPercent),
		High: BRL(data.HighClose), HighDate: data.HighDate, Level: string(data.Level), Since: data.CrossedOn,
	}.Text(), nil
}

// RenderPlainText names the instrument, the new high and the one it passed.
func (r *InstrumentATHRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.InstrumentATHData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding instrument all-time high data: %w", err)
	}

	return notify.NewHigh{
		Lead: data.Name + " closed at all-time high", Value: BRL(data.Close), Date: data.Date, Percent: Percent(data.IncreasePercent),
		Previous: BRL(data.PreviousHigh), PreviousDate: data.PreviousHighDate, Last: data.LastAnnouncedDate,
	}.Text(), nil
}

// RenderPlainText names the assets' value against the high, the level and when the stay at it began, and says that
// deposits and redemptions move the series like the market.
func (r *PortfolioDrawdownRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PortfolioDrawdownData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding portfolio drawdown data: %w", err)
	}

	return notify.Drawdown{
		Lead: "Assets worth", Value: BRL(data.Value), Date: data.Date, Percent: Percent(data.DrawdownPercent),
		High: BRL(data.HighValue), HighDate: data.HighDate, Level: string(data.Level), Since: data.CrossedOn,
		Note: seriesNote,
	}.Text(), nil
}

// RenderPlainText names the assets' new high, the gain over the one it passed and that one. An event recorded before
// the gain was carried has none.
func (r *PortfolioATHRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PortfolioATHData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding portfolio all-time high data: %w", err)
	}

	high := notify.NewHigh{
		Lead: "Assets at all-time high", Value: BRL(data.Value), Date: data.Date, Percent: Percent(data.IncreasePercent),
		Previous: BRL(data.PreviousHigh), PreviousDate: data.PreviousHighDate, Last: data.LastAnnouncedDate, Note: seriesNote,
	}
	if data.Increase != "" {
		high.Gain = SignedBRL(data.Increase)
	}

	return high.Text(), nil
}

// RenderPlainText names the window, the movement as a percent and in BRL, the values before and after, how much of
// the change was the market and how much trades, and the largest contributors.
func (r *PortfolioMovementRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PortfolioMovementData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding portfolio movement data: %w", err)
	}

	percent, err := notify.UnsignedPercent(data.MarketPercent)
	if err != nil {
		return "", fmt.Errorf("rounding market percent: %w", err)
	}

	return notify.Movement{
		Rose: data.Direction != "down", Percent: percent, Window: data.Window, ValueLabel: "Assets",
		From: BRL(data.StartValue), To: BRL(data.EndValue), Market: BRL(data.Market), Trades: BRL(data.Trades),
		Gainers: contributorList(data.Gainers), Losers: contributorList(data.Losers),
	}.Text(), nil
}

func contributorList(contributors []domain.Contributor) []string {
	names := make([]string, len(contributors))
	for i, contributor := range contributors {
		names[i] = contributor.Name + " " + BRL(contributor.Movement)
	}

	return names
}

// RenderPlainText names the group, the side and the allocation against the bound, the start of the stay and the
// members. Allocation moves with trades and accrual as well as with prices, and the message says so.
func (r *AllocationDriftRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.AllocationDriftData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding allocation drift data: %w", err)
	}

	bound, word := data.MinPercent, "min"
	if data.Side == domain.SideAbove {
		bound, word = data.MaxPercent, "max"
	}

	allocation, limit := Plain(data.AllocationPercent, 1), ""

	if bound != nil {
		allocation, limit = percentsAgainst(data.AllocationPercent, *bound)
	}

	var text strings.Builder

	fmt.Fprintf(&text, "%s allocation %s%%, %s its %s of %s%%", data.Group, allocation, data.Side, word, limit)

	fmt.Fprintf(&text, " since %s.", notify.ShortDate(data.StayStart))

	if len(data.Members) > 0 {
		members := make([]string, len(data.Members))
		for i, member := range data.Members {
			members[i] = fmt.Sprintf("%s %s%% %s", member.Name, Plain(member.AllocationPercent, 1), BRL(member.Value))
		}

		text.WriteString(" Members: " + strings.Join(members, ", ") + ".")
	}

	return text.String() + " Trades and accrual also move it.", nil
}

// RenderPlainText names the instrument, the window, both returns, the spread and the latest price. The returns are price
// returns: they leave out what the instrument paid out.
func (r *InstrumentPerformanceRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.InstrumentPerformanceData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding instrument performance data: %w", err)
	}

	word := "outperformed"
	if data.Direction == "down" {
		word = "underperformed"
	}

	return fmt.Sprintf("%s %s over %s: %s. %s %s. Spread %s. Last: %s. Excludes payouts.",
		data.Name, word, data.Window, Percent(data.Return), data.Benchmark, Percent(data.BenchmarkReturn),
		Points(data.Spread), BRL(data.Close)), nil
}

// RenderPlainText names the holding, its maturity date and the days left or gone, and its value.
func (r *HoldingMaturityRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.HoldingMaturityData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding holding maturity data: %w", err)
	}

	when := fmt.Sprintf("in %d days", data.DaysRemaining)

	switch {
	case data.DaysRemaining == 0:
		when = "today"
	case data.DaysRemaining < 0:
		when = fmt.Sprintf("%d days ago and it is still held", -data.DaysRemaining)
	case data.DaysRemaining == 1:
		when = "tomorrow"
	}

	text := fmt.Sprintf("%s matures on %s, %s. Its gross value today is %s", data.Name,
		notify.ShortDate(data.MaturityDate), when, BRL(data.GrossValue))
	if data.NetValue != "" {
		text += " and its estimated net value " + BRL(data.NetValue)
	}

	return text + ".", nil
}

// RenderPlainText names the holding and the scheduled date of the coupon that was not recorded.
func (r *HoldingCouponDueRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.HoldingCouponDueData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding holding coupon due data: %w", err)
	}

	text := fmt.Sprintf("%s had a coupon due on %s, %d days ago, and none is recorded.",
		data.Name, notify.ShortDate(data.ScheduledDate), data.DaysAgo)
	if data.Expected != "" {
		text += " The terms give about " + BRL(data.Expected) + "."
	}

	return text + " Record it with add_transaction.", nil
}

// RenderPlainText names the holding and its latest report, or that it has none.
func (r *ReportStaleRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.ReportStaleData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding report stale data: %w", err)
	}

	if data.ReportDate == nil {
		return fmt.Sprintf("%s has no report yet and was opened %d days ago. Report its value with record_value.", data.Name, data.DaysOld), nil
	}

	return fmt.Sprintf("The latest report of %s is %d days old: %s on %s. Update it with record_value.",
		data.Name, data.DaysOld, BRL(data.ReportValue), notify.ShortDate(*data.ReportDate)), nil
}

// RenderPlainText names the instrument and lot, the step date and how far away it is, the rates now and then, and what
// waiting is worth with the gain held constant; every amount with Money.
func (r *TaxBandStepRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.TaxBandStepData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding tax band step data: %w", err)
	}

	return fmt.Sprintf("%s, lot %d (opened %s), pays less tax from %s, %s.\n"+
		"Income tax %s%% → %s%%, IOF %s%% → %s%%. On a gain of %s, tax goes from %s to %s: waiting saves %s.",
		data.Name, data.LotID, notify.ShortDate(data.OpenedOn), notify.ShortDate(data.StepDate), stepAway(data.DaysAway),
		data.RateNow, data.RateAfter, data.IOFNow, data.IOFAfter,
		BRL(data.Gain), BRL(data.TaxNow), BRL(data.TaxAfter), BRL(data.Saving)), nil
}

// stepAway is how far a step is, in words.
func stepAway(days int) string {
	if days == 1 {
		return "tomorrow"
	}

	return fmt.Sprintf("in %d days", days)
}

// RenderPlainText names the instrument, its close, the distance from the high, the level recovered and since when,
// and the low before it.
func (r *InstrumentRecoveryRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.InstrumentRecoveryData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding instrument recovery data: %w", err)
	}

	return notify.Recovery{
		Lead: data.Name + " closed at", Value: BRL(data.Close), Date: data.Date, Percent: Percent(data.DrawdownPercent),
		High: BRL(data.HighClose), HighDate: data.HighDate, Level: string(data.Level), Since: data.RecoveredOn,
		LowPercent: Percent(data.LowPercent), LowDate: data.LowDate,
	}.Text(), nil
}

// RenderPlainText names the assets' value against the high, the level recovered and since when, and the low before
// it, and says that deposits and redemptions move the series like the market.
func (r *PortfolioRecoveryRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PortfolioRecoveryData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding portfolio recovery data: %w", err)
	}

	return notify.Recovery{
		Lead: "Assets worth", Value: BRL(data.Value), Date: data.Date, Percent: Percent(data.DrawdownPercent),
		High: BRL(data.HighValue), HighDate: data.HighDate, Level: string(data.Level), Since: data.RecoveredOn,
		LowPercent: Percent(data.LowPercent), LowDate: data.LowDate, Note: seriesNote,
	}.Text(), nil
}
