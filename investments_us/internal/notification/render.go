package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
	"github.com/rthomazel/mcp/pkg/notify"
)

// SnapshotIncompleteRenderer describes the incomplete snapshot run for the event's date.
type SnapshotIncompleteRenderer struct {
	updates domain.UpdateStore
}

// PortfolioDrawdownRenderer announces a level of drawdown crossed.
type PortfolioDrawdownRenderer struct{}

// PortfolioRecoveryRenderer announces a level of drawdown recovered.
type PortfolioRecoveryRenderer struct{}

// InstrumentRecoveryRenderer announces a level of an instrument's drawdown recovered.
type InstrumentRecoveryRenderer struct{}

// PortfolioATHRenderer announces a new all-time high.
type PortfolioATHRenderer struct{}

// PortfolioMovementRenderer announces a market movement over a window.
type PortfolioMovementRenderer struct{}

// AllocationDriftRenderer announces a group outside its allocation band.
type AllocationDriftRenderer struct{}

// PriceVolatilityRenderer announces an unusual price move.
type PriceVolatilityRenderer struct{}

// PriceTargetRenderer announces a price target reached.
type PriceTargetRenderer struct{}

// InstrumentDrawdownRenderer announces a level of an instrument's drawdown crossed.
type InstrumentDrawdownRenderer struct{}

// InstrumentATHRenderer announces an instrument's new all-time high.
type InstrumentATHRenderer struct{}

// NotificationFailedRenderer announces an event whose delivery was given up on.
type NotificationFailedRenderer struct{}

// valueChangeNote is the closing line of the portfolio messages.
const valueChangeNote = "This value change is affected by sales and withdrawals."

// NewRenderers returns the renderer of each notifying event type by format.
func NewRenderers(updates domain.UpdateStore) map[string]map[string]Renderer {
	return map[string]map[string]Renderer{
		domain.Events.SnapshotIncomplete: {defaultFormat: &SnapshotIncompleteRenderer{updates: updates}},
		domain.Events.PortfolioDrawdown:  {defaultFormat: &PortfolioDrawdownRenderer{}},
		domain.Events.PortfolioATH:       {defaultFormat: &PortfolioATHRenderer{}},
		domain.Events.PortfolioMovement:  {defaultFormat: &PortfolioMovementRenderer{}},
		domain.Events.AllocationDrift:    {defaultFormat: &AllocationDriftRenderer{}},
		domain.Events.PriceVolatility:    {defaultFormat: &PriceVolatilityRenderer{}},
		domain.Events.PriceTarget:        {defaultFormat: &PriceTargetRenderer{}},
		domain.Events.InstrumentDrawdown: {defaultFormat: &InstrumentDrawdownRenderer{}},
		domain.Events.InstrumentATH:      {defaultFormat: &InstrumentATHRenderer{}},
		domain.Events.PortfolioRecovery:  {defaultFormat: &PortfolioRecoveryRenderer{}},
		domain.Events.InstrumentRecovery: {defaultFormat: &InstrumentRecoveryRenderer{}},
		domain.Events.NotificationFailed: {defaultFormat: &NotificationFailedRenderer{}},
	}
}

// RenderPlainText names the date and the run's error message, or that no run was recorded.
func (r *SnapshotIncompleteRenderer) RenderPlainText(ctx context.Context, event domain.Event) (string, error) {
	var data domain.SnapshotIncompleteData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding snapshot incomplete data: %w", err)
	}

	updates, err := r.updates.List(ctx, domain.UpdateFilter{
		DataType: domain.UpdateDataSnapshots, Status: domain.UpdateStatusIncomplete,
	})
	if err != nil {
		return "", fmt.Errorf("listing incomplete snapshot runs: %w", err)
	}

	date := notify.ShortDate(data.Date)

	for _, update := range updates {
		if update.DateFrom != nil && update.DateTo != nil && update.DateFrom.Equal(data.Date) && update.DateTo.Equal(data.Date) {
			return fmt.Sprintf("Snapshot for %s is incomplete: %s", date, update.ErrorMessage), nil
		}
	}

	return fmt.Sprintf("Snapshot for %s is incomplete: no run was recorded for it.", date), nil
}

// RenderPlainText names the securities value against the high, the level and when the stay at it began, and says
// that sales and withdrawals move the series like the market.
func (r *PortfolioDrawdownRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PortfolioDrawdownData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding portfolio drawdown data: %w", err)
	}

	drawdown, err := signedPercent(data.DrawdownPercent)
	if err != nil {
		return "", fmt.Errorf("rounding drawdown percent: %w", err)
	}

	amounts, err := wholeDollars(data.ValueUSD, data.HighValueUSD)
	if err != nil {
		return "", err
	}

	return notify.Drawdown{
		Lead: "Securities worth", Value: "$" + amounts[0], Date: data.Date, Percent: drawdown,
		High: "$" + amounts[1], HighDate: data.HighDate, Level: string(data.Level), Since: data.CrossedOn,
		Note: valueChangeNote,
	}.Text(), nil
}

// RenderPlainText names the securities' new high, the gain over the one it passed and that one.
func (r *PortfolioATHRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PortfolioATHData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding portfolio ATH data: %w", err)
	}

	increase, err := signedPercent(data.IncreasePercent)
	if err != nil {
		return "", fmt.Errorf("rounding increase percent: %w", err)
	}

	gain, err := signedDollars(data.IncreaseUSD)
	if err != nil {
		return "", err
	}

	amounts, err := dollars(data.ValueUSD, data.PreviousHighValueUSD)
	if err != nil {
		return "", err
	}

	return notify.NewHigh{
		Lead: "Securities at all-time high", Value: "$" + amounts[0], Date: data.Date, Gain: gain, Percent: increase,
		Previous: "$" + amounts[1], PreviousDate: data.PreviousHighDate, Last: data.LastAnnouncedDate, Note: valueChangeNote,
	}.Text(), nil
}

// RenderPlainText names the window, the market movement, the values, the split between
// market and trades and the largest contributors.
func (r *PortfolioMovementRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PortfolioMovementData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding portfolio movement data: %w", err)
	}

	percent, err := roundedPercent(data.MarketPercent)
	if err != nil {
		return "", fmt.Errorf("rounding market percent: %w", err)
	}

	market, err := signedDollars(data.MarketUSD)
	if err != nil {
		return "", err
	}

	trades, err := signedDollars(data.TradesUSD)
	if err != nil {
		return "", err
	}

	values, err := dollars(data.StartValueUSD, data.EndValueUSD)
	if err != nil {
		return "", err
	}

	gainers, err := contributorList(data.Gainers)
	if err != nil {
		return "", err
	}

	losers, err := contributorList(data.Losers)
	if err != nil {
		return "", err
	}

	return notify.Movement{
		Rose: data.Direction != "down", Percent: strings.TrimPrefix(percent, "-"), Window: data.Window,
		ValueLabel: "Securities", From: "$" + values[0], To: "$" + values[1], Market: market, Trades: trades,
		Gainers: gainers, Losers: losers, Note: valueChangeNote,
	}.Text(), nil
}

// RenderPlainText names the group, the side and the bound crossed, the allocation, the start of the stay and the members.
func (r *AllocationDriftRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.AllocationDriftData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding allocation drift data: %w", err)
	}

	bound, name := data.MaxPercent, "max"
	if data.Side == domain.SideBelow {
		bound, name = data.MinPercent, "min"
	}

	if bound == nil {
		return "", fmt.Errorf("allocation drift event has no %s to compare with", name)
	}

	allocation, limit, err := percentsAgainst(data.AllocationPercent, *bound)
	if err != nil {
		return "", fmt.Errorf("rounding allocation: %w", err)
	}

	members := make([]string, len(data.Members))

	for i, member := range data.Members {
		share, err := roundedPercent(member.AllocationPercent)
		if err != nil {
			return "", fmt.Errorf("rounding allocation of %s: %w", member.Symbol, err)
		}

		members[i] = member.Symbol + " " + share + "%"
	}

	text := fmt.Sprintf("%s allocation %s%%, %s its %s of %s%% since %s.",
		data.Group, allocation, data.Side, name, limit, notify.ShortDate(data.StayStart))

	if len(members) > 0 {
		text += " Members: " + strings.Join(members, ", ") + "."
	}

	return text + " Trades also move it.", nil
}

// RenderPlainText names the instrument, the move over the window, its size in standard deviations and the usual move.
func (r *PriceVolatilityRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PriceVolatilityData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding price volatility data: %w", err)
	}

	move, err := roundedPercent(data.MovePercent)
	if err != nil {
		return "", fmt.Errorf("rounding move percent: %w", err)
	}

	variation, err := notify.StdDevs(data.Variation)
	if err != nil {
		return "", fmt.Errorf("rounding variation: %w", err)
	}

	volatility, err := roundedPercent(data.VolatilityPercent)
	if err != nil {
		return "", fmt.Errorf("rounding volatility: %w", err)
	}

	return fmt.Sprintf("%s %s%% over %s, %sσ. Usual move %s%%, %s.",
		data.Instrument, signed(move), data.Window, variation, signed(volatility), data.Lookback), nil
}

// RenderPlainText names the instrument, the target and the day's close, then the note if any.
func (r *PriceTargetRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PriceTargetData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding price target data: %w", err)
	}

	amounts, err := dollars(data.Price, data.Close)
	if err != nil {
		return "", err
	}

	text := fmt.Sprintf("%s hit target $%s, close: $%s.", data.Instrument, amounts[0], amounts[1])

	if data.Note != "" {
		text += "\nNote: " + data.Note
	}

	return text, nil
}

// RenderPlainText names the instrument, its close, the drawdown from the high, the level and when the stay at it began.
func (r *InstrumentDrawdownRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.InstrumentDrawdownData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding instrument drawdown data: %w", err)
	}

	drawdown, err := signedPercent(data.DrawdownPercent)
	if err != nil {
		return "", fmt.Errorf("rounding drawdown percent: %w", err)
	}

	amounts, err := dollars(data.Close, data.HighClose)
	if err != nil {
		return "", err
	}

	return notify.Drawdown{
		Lead: data.Instrument + " closed at", Value: "$" + amounts[0], Date: data.Date, Percent: drawdown,
		High: "$" + amounts[1], HighDate: data.HighDate, Level: string(data.Level), Since: data.CrossedOn,
	}.Text(), nil
}

// RenderPlainText names the instrument, the new adjusted close and the previous high it passed.
func (r *InstrumentATHRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.InstrumentATHData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding instrument ATH data: %w", err)
	}

	increase, err := signedPercent(data.IncreasePercent)
	if err != nil {
		return "", fmt.Errorf("rounding increase percent: %w", err)
	}

	amounts, err := dollars(data.Close, data.PreviousHigh)
	if err != nil {
		return "", err
	}

	return notify.NewHigh{
		Lead: data.Instrument + " closed at all-time high", Value: "$" + amounts[0], Date: data.Date, Percent: increase,
		Previous: "$" + amounts[1], PreviousDate: data.PreviousHighDate, Last: data.LastAnnouncedDate,
	}.Text(), nil
}

// percentsAgainst rounds an allocation and the bound it is compared with to one decimal, and to two when
// that would show them equal, so a group outside its band never reads as exactly at the bound.
func percentsAgainst(allocation, bound domain.Decimal) (allocationText, boundText string, err error) {
	allocationText, err = roundedPercent(allocation)
	if err != nil {
		return "", "", err
	}

	boundText, err = roundedPercent(bound)
	if err != nil {
		return "", "", err
	}

	if allocationText != boundText {
		return allocationText, boundText, nil
	}

	for _, value := range []struct {
		percent domain.Decimal
		text    *string
	}{{allocation, &allocationText}, {bound, &boundText}} {
		rat, _ := new(big.Rat).SetString(string(value.percent))
		*value.text = rat.FloatString(2)
	}

	return allocationText, boundText, nil
}

// signed puts a plus before a rounded percent that has no sign.
func signed(percent string) string {
	if strings.HasPrefix(percent, "-") {
		return percent
	}

	return "+" + percent
}

// signedPercent rounds a percent to one decimal place with its sign and the percent sign: `-7.2%`, `+1.0%`.
func signedPercent(percent domain.Decimal) (string, error) {
	text, err := roundedPercent(percent)
	if err != nil {
		return "", err
	}

	return signed(text) + "%", nil
}

// roundedPercent rounds a percent to one decimal place, halves away from zero.
func roundedPercent(percent domain.Decimal) (string, error) {
	rat, ok := new(big.Rat).SetString(string(percent))
	if !ok {
		return "", fmt.Errorf("%q is not a decimal number", percent)
	}

	return rat.FloatString(1), nil
}

// roundedDollars rounds an amount to cents, halves away from zero, never negative zero.
func roundedDollars(amount domain.Decimal) (string, error) {
	return roundedTo(amount, 2)
}

// roundedWholeDollars rounds an amount to the dollar, halves away from zero, never negative zero.
func roundedWholeDollars(amount domain.Decimal) (string, error) {
	return roundedTo(amount, 0)
}

func roundedTo(amount domain.Decimal, places int) (string, error) {
	rat, ok := new(big.Rat).SetString(string(amount))
	if !ok {
		return "", fmt.Errorf("%q is not a decimal number", amount)
	}

	text := rat.FloatString(places)
	if strings.Trim(text, "-0.") == "" {
		return rat.SetInt64(0).FloatString(places), nil
	}

	return text, nil
}

// signedDollars writes an amount rounded to cents with its sign before the dollar sign.
func signedDollars(amount domain.Decimal) (string, error) {
	text, err := roundedDollars(amount)
	if err != nil {
		return "", err
	}

	if strings.HasPrefix(text, "-") {
		return "-$" + strings.TrimPrefix(text, "-"), nil
	}

	return "+$" + text, nil
}

// dollars rounds each amount to cents, in order.
func dollars(amounts ...domain.Decimal) ([]string, error) {
	rounded := make([]string, len(amounts))

	for i, amount := range amounts {
		text, err := roundedDollars(amount)
		if err != nil {
			return nil, fmt.Errorf("rounding amount: %w", err)
		}

		rounded[i] = text
	}

	return rounded, nil
}

// wholeDollars rounds each amount to the dollar, in order.
func wholeDollars(amounts ...domain.Decimal) ([]string, error) {
	rounded := make([]string, len(amounts))

	for i, amount := range amounts {
		text, err := roundedWholeDollars(amount)
		if err != nil {
			return nil, fmt.Errorf("rounding amount: %w", err)
		}

		rounded[i] = text
	}

	return rounded, nil
}

func contributorList(contributors []domain.Contributor) ([]string, error) {
	parts := make([]string, len(contributors))

	for i, contributor := range contributors {
		amount, err := signedDollars(contributor.MovementUSD)
		if err != nil {
			return nil, fmt.Errorf("rounding movement of %s: %w", contributor.Symbol, err)
		}

		parts[i] = contributor.Symbol + " " + amount
	}

	return parts, nil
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

// RenderPlainText names the securities value against the high, the level recovered and since when, and the low
// before it, and says that sales and withdrawals move the series like the market.
func (r *PortfolioRecoveryRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.PortfolioRecoveryData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding portfolio recovery data: %w", err)
	}

	percents, err := signedPercents(data.DrawdownPercent, data.LowPercent)
	if err != nil {
		return "", err
	}

	amounts, err := wholeDollars(data.ValueUSD, data.HighValueUSD)
	if err != nil {
		return "", err
	}

	return notify.Recovery{
		Lead: "Securities worth", Value: "$" + amounts[0], Date: data.Date, Percent: percents[0],
		High: "$" + amounts[1], HighDate: data.HighDate, Level: string(data.Level), Since: data.RecoveredOn,
		LowPercent: percents[1], LowDate: data.LowDate, Note: valueChangeNote,
	}.Text(), nil
}

// RenderPlainText names the instrument, its close, the distance from the high, the level recovered and since when,
// and the low before it.
func (r *InstrumentRecoveryRenderer) RenderPlainText(_ context.Context, event domain.Event) (string, error) {
	var data domain.InstrumentRecoveryData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return "", fmt.Errorf("decoding instrument recovery data: %w", err)
	}

	percents, err := signedPercents(data.DrawdownPercent, data.LowPercent)
	if err != nil {
		return "", err
	}

	amounts, err := dollars(data.Close, data.HighClose)
	if err != nil {
		return "", err
	}

	return notify.Recovery{
		Lead: data.Instrument + " closed at", Value: "$" + amounts[0], Date: data.Date, Percent: percents[0],
		High: "$" + amounts[1], HighDate: data.HighDate, Level: string(data.Level), Since: data.RecoveredOn,
		LowPercent: percents[1], LowDate: data.LowDate,
	}.Text(), nil
}

// signedPercents writes each value as signedPercent does.
func signedPercents(values ...domain.Decimal) ([]string, error) {
	out := make([]string, len(values))

	for i, value := range values {
		text, err := signedPercent(value)
		if err != nil {
			return nil, fmt.Errorf("rounding percent: %w", err)
		}

		out[i] = text
	}

	return out, nil
}
