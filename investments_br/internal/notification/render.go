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

	date := data.Date.Format(time.DateOnly)

	for _, update := range updates {
		if update.DateFrom == nil || update.DateTo == nil || data.Date.Before(*update.DateFrom) || data.Date.After(*update.DateTo) {
			continue
		}

		text := fmt.Sprintf("There are no snapshots for %s. The latest snapshot run that covered it %s, from %s to %s, and saved %d rows",
			date, update.Status, update.DateFrom.Format(time.DateOnly), update.DateTo.Format(time.DateOnly), update.RecordsUpdated)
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
		fmt.Fprintf(&text, ", covering %s to %s", data.DateFrom.Format(time.DateOnly), data.DateTo.Format(time.DateOnly))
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

	text := fmt.Sprintf("%s reached its target of %s on %s: low %s, high %s, close %s.",
		data.Name, Money(data.Price, data.FX), data.Date.Format(time.DateOnly),
		Money(data.Low, data.FX), Money(data.High, data.FX), Money(data.Close, data.FX))
	if data.Note != "" {
		text += " Note: " + data.Note
	}

	return text, nil
}

// RenderPlainText names the instrument, the move and how many standard deviations it is, and the close.
func (r *PriceVolatilityRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PriceVolatilityData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding price volatility data: %w", err)
	}

	return fmt.Sprintf("%s moved %s over %s, from %s to %s: %s standard deviations against a threshold of %s, "+
		"with a usual move of %s over the last %s (%d moves). Close: %s.",
		data.Name, Percent(data.MovePercent), data.Window, data.StartDate.Format(time.DateOnly), data.Date.Format(time.DateOnly),
		data.Variation, data.Threshold, Percent(data.VolatilityPercent), data.Lookback, data.Moves, Money(data.Close, data.FX)), nil
}

// RenderPlainText names the instrument, its price against the high, the level and when the stay at it began.
func (r *InstrumentDrawdownRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.InstrumentDrawdownData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding instrument drawdown data: %w", err)
	}

	return fmt.Sprintf("%s closed at %s on %s, %s from its all-time high of %s on %s. It has been at or below %s%% since %s.",
		data.Name, Money(data.Close, data.FX), data.Date.Format(time.DateOnly), Percent(data.DrawdownPercent),
		Money(data.HighClose, data.FX), data.HighDate.Format(time.DateOnly), data.Level, data.CrossedOn.Format(time.DateOnly)), nil
}

// RenderPlainText names the instrument, the new high and the one it passed.
func (r *InstrumentATHRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.InstrumentATHData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding instrument all-time high data: %w", err)
	}

	text := fmt.Sprintf("%s closed at a new all-time high of %s on %s, %s over the previous high of %s on %s.",
		data.Name, Money(data.Close, data.FX), data.Date.Format(time.DateOnly), Percent(data.IncreasePercent),
		Money(data.PreviousHigh, data.FX), data.PreviousHighDate.Format(time.DateOnly))
	if data.LastAnnouncedDate != nil {
		text += " The last high announced was on " + data.LastAnnouncedDate.Format(time.DateOnly) + "."
	}

	return text, nil
}

// RenderPlainText names the assets' value against the high, the level and when the stay at it began, and says that
// deposits and redemptions move the series like the market.
func (r *PortfolioDrawdownRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PortfolioDrawdownData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding portfolio drawdown data: %w", err)
	}

	return fmt.Sprintf("The assets were worth %s on %s, %s from their all-time high of %s on %s. They have been at or below %s%% since %s. "+
		"The series includes deposits, redemptions and accrual, not only the market.",
		Money(data.Value, data.FX), data.Date.Format(time.DateOnly), Percent(data.DrawdownPercent),
		Money(data.HighValue, data.FX), data.HighDate.Format(time.DateOnly), data.Level, data.CrossedOn.Format(time.DateOnly)), nil
}

// RenderPlainText names the assets' new high and the one it passed.
func (r *PortfolioATHRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PortfolioATHData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding portfolio all-time high data: %w", err)
	}

	text := fmt.Sprintf("The assets reached a new all-time high of %s on %s, %s over the previous high of %s on %s.",
		Money(data.Value, data.FX), data.Date.Format(time.DateOnly), Percent(data.IncreasePercent),
		Money(data.PreviousHigh, data.FX), data.PreviousHighDate.Format(time.DateOnly))
	if data.LastAnnouncedDate != nil {
		text += " The last high announced was on " + data.LastAnnouncedDate.Format(time.DateOnly) + "."
	}

	return text + " The series includes deposits, redemptions and accrual, not only the market.", nil
}

// RenderPlainText names the window, the movement as a percent and in BRL, the values before and after, how much of
// the change was the market and how much trades, and the largest contributors.
func (r *PortfolioMovementRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PortfolioMovementData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding portfolio movement data: %w", err)
	}

	var text strings.Builder

	fmt.Fprintf(&text, "The marked holdings moved %s (%s) with the market over %s, from %s to %s. Their value went from %s to %s: %s from prices and %s from trades.",
		Percent(data.MarketPercent), Money(data.Market, data.FX), data.Window, data.StartDate.Format(time.DateOnly),
		data.Date.Format(time.DateOnly), Money(data.StartValue, data.FX), Money(data.EndValue, data.FX),
		Money(data.Market, data.FX), Money(data.Trades, data.FX))

	for _, group := range []struct {
		label string
		items []domain.Contributor
	}{{"Largest gains", data.Gainers}, {"Largest losses", data.Losers}} {
		if len(group.items) == 0 {
			continue
		}

		names := make([]string, len(group.items))
		for i, item := range group.items {
			names[i] = item.Name + " " + Money(item.Movement, data.FX)
		}

		fmt.Fprintf(&text, " %s: %s.", group.label, strings.Join(names, ", "))
	}

	return text.String(), nil
}

// RenderPlainText names the group, the side and the allocation against the bound, the start of the stay and the
// members. Allocation moves with trades and accrual as well as with prices, and the message says so.
func (r *AllocationDriftRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.AllocationDriftData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding allocation drift data: %w", err)
	}

	bound, word := data.MinPercent, "minimum"
	if data.Side == domain.SideAbove {
		bound, word = data.MaxPercent, "maximum"
	}

	var text strings.Builder

	fmt.Fprintf(&text, "The group %s is %s its band on %s: %s%% of the assets against a %s of ",
		data.Group, data.Side, data.Date.Format(time.DateOnly), data.AllocationPercent, word)

	if bound != nil {
		fmt.Fprintf(&text, "%s%%", *bound)
	}

	fmt.Fprintf(&text, ", outside it since %s. Allocation also moves with trades and accrual, not only prices.",
		data.StayStart.Format(time.DateOnly))

	if len(data.Members) > 0 {
		members := make([]string, len(data.Members))
		for i, member := range data.Members {
			members[i] = fmt.Sprintf("%s %s%% (%s)", member.Name, member.AllocationPercent, Money(member.Value, data.FX))
		}

		text.WriteString(" Members: " + strings.Join(members, ", ") + ".")
	}

	return text.String(), nil
}

// RenderPlainText names the instrument and benchmark, the window with its dates, both returns, the spread against the
// threshold, and the latest price. The returns are price returns: they leave out what the instrument paid out.
func (r *InstrumentPerformanceRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.InstrumentPerformanceData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding instrument performance data: %w", err)
	}

	word := "outperformed"
	if data.Direction == "down" {
		word = "underperformed"
	}

	return fmt.Sprintf("%s %s %s over %s, from %s to %s: %s against %s, a spread of %s points against a threshold of %s. "+
		"Price return, without payouts. Price: %s.",
		data.Name, word, data.Benchmark, data.Window, data.StartDate.Format(time.DateOnly), data.Date.Format(time.DateOnly),
		Percent(data.Return), Percent(data.BenchmarkReturn), data.Spread, data.Threshold, Money(data.Close, data.FX)), nil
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
		data.MaturityDate.Format(time.DateOnly), when, Money(data.GrossValue, data.FX))
	if data.NetValue != "" {
		text += " and its estimated net value " + Money(data.NetValue, data.FX)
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
		data.Name, data.ScheduledDate.Format(time.DateOnly), data.DaysAgo)
	if data.Expected != "" {
		text += " The terms give about " + Money(data.Expected, data.FX) + "."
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
		data.Name, data.DaysOld, Money(data.ReportValue, data.FX), data.ReportDate.Format(time.DateOnly)), nil
}

// RenderPlainText names the instrument and lot, the step date and how far away it is, the rates now and then, and what
// waiting is worth with the gain held constant; every amount with Money.
func (r *TaxBandStepRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.TaxBandStepData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding tax band step data: %w", err)
	}

	return fmt.Sprintf("%s, lot %d opened on %s, pays less tax from %s, %s. The income tax rate goes from %s%% to %s%% and the transaction tax from %s%% to %s%% of the gain. "+
		"With a gain of %s held constant, the estimated tax goes from %s to %s: waiting saves %s.",
		data.Name, data.LotID, data.OpenedOn.Format(time.DateOnly), data.StepDate.Format(time.DateOnly), stepAway(data.DaysAway),
		data.RateNow, data.RateAfter, data.IOFNow, data.IOFAfter,
		Money(data.Gain, data.FX), Money(data.TaxNow, data.FX), Money(data.TaxAfter, data.FX), Money(data.Saving, data.FX)), nil
}

// stepAway is how far a step is, in words.
func stepAway(days int) string {
	if days == 1 {
		return "tomorrow"
	}

	return fmt.Sprintf("in %d days", days)
}
