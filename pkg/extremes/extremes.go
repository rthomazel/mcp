package extremes

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
	"github.com/rthomazel/mcp/pkg/monitors"
	"github.com/rthomazel/mcp/pkg/outbox"
)

// MaxLevels is the most levels a drawdown state reports.
const MaxLevels = 100

// Point is a value on a date.
type Point struct {
	Date  decimal.Date
	Value decimal.Decimal
}

// Level is a drawdown level the latest value is at or below.
type Level struct {
	Level     decimal.Decimal // negative percent, a multiple of the increment
	CrossedOn decimal.Date    // first date of the current stay at or below the level
}

// DrawdownState is the drawdown of a series' latest value from its all-time high.
type DrawdownState struct {
	Date            decimal.Date
	Value           decimal.Decimal
	DrawdownPercent decimal.Decimal // zero or negative
	HighDate        decimal.Date
	HighValue       decimal.Decimal
	Levels          []Level // shallowest first, capped at MaxLevels
}

// HighState is a series' latest value against its highest earlier one.
type HighState struct {
	Date            decimal.Date
	Value           decimal.Decimal
	Previous        *Point          // highest earlier value, earliest date wins a tie; nil for the first value
	NewHigh         bool            // the value is strictly above every earlier one
	Increase        decimal.Decimal // over the previous high; empty without one
	IncreasePercent decimal.Decimal // over the previous high; empty without one
}

// State is everything the monitors judge about a series' latest value, read at once so that they agree.
type State struct {
	Date            decimal.Date
	Value           decimal.Decimal
	DrawdownPercent decimal.Decimal // from the all-time high, zero or negative
	HighDate        decimal.Date    // the all-time high through Date, the earliest date winning a tie
	HighValue       decimal.Decimal
	LowDate         decimal.Date // the lowest value from HighDate through Date, the earliest date winning a tie
	LowValue        decimal.Decimal
	LowPercent      decimal.Decimal // of HighValue, zero or negative
	Previous        *Point          // highest value before Date, earliest date wins a tie; nil for the first value
	NewHigh         bool            // Value is strictly above every earlier one
	Increase        decimal.Decimal // over Previous; empty without one
	IncreasePercent decimal.Decimal // over Previous; empty without one
	Levels          []Level         // every level Value is at or below, shallowest first, capped at MaxLevels
	RecoveredLevel  decimal.Decimal // the shallowest level the low reached and Value is back above; empty when none
	RecoveredOn     decimal.Date    // the day after the latest date at or below RecoveredLevel
}

// RecoveryState is the recovery of a series' latest value from the low of its decline from the all-time high.
type RecoveryState struct {
	Date            decimal.Date
	Value           decimal.Decimal
	DrawdownPercent decimal.Decimal // from the all-time high, zero or negative
	HighDate        decimal.Date
	HighValue       decimal.Decimal
	LowDate         decimal.Date
	LowValue        decimal.Decimal
	LowPercent      decimal.Decimal
	Level           decimal.Decimal // the shallowest recovered level, empty when none
	RecoveredOn     decimal.Date
}

// Drawdown is the drawdown view of the state.
func (s State) Drawdown() DrawdownState {
	return DrawdownState{
		Date: s.Date, Value: s.Value, DrawdownPercent: s.DrawdownPercent,
		HighDate: s.HighDate, HighValue: s.HighValue, Levels: s.Levels,
	}
}

// High is the high view of the state, nil for an empty series.
func (s State) High() *HighState {
	if s.Date.IsZero() {
		return nil
	}

	return &HighState{
		Date: s.Date, Value: s.Value, Previous: s.Previous, NewHigh: s.NewHigh,
		Increase: s.Increase, IncreasePercent: s.IncreasePercent,
	}
}

// Recovery is the recovery view of the state.
func (s State) Recovery() RecoveryState {
	return RecoveryState{
		Date: s.Date, Value: s.Value, DrawdownPercent: s.DrawdownPercent,
		HighDate: s.HighDate, HighValue: s.HighValue, LowDate: s.LowDate, LowValue: s.LowValue,
		LowPercent: s.LowPercent, Level: s.RecoveredLevel, RecoveredOn: s.RecoveredOn,
	}
}

// Subject is the level, an at sign and the recovery date, empty when nothing is recovered. A level is announced once
// for each recovery of it because a new recovery has a new date.
func (s RecoveryState) Subject() string {
	if s.Level == "" {
		return ""
	}

	return string(s.Level) + "@" + s.RecoveredOn.Format(time.DateOnly)
}

// RecordRecovery records one event for the shallowest recovered level, with the subject prefix, which is empty or ends
// in an at sign, before the level's subject and the payload built from the state as its data. It reports false and
// records nothing when no level is recovered; recording is idempotent per subject.
func RecordRecovery(ctx context.Context, events outbox.Store, eventType, subjectPrefix string, state RecoveryState, payload func(RecoveryState) any) (bool, error) {
	if state.Level == "" {
		return false, nil
	}

	data, err := json.Marshal(payload(state))
	if err != nil {
		return false, fmt.Errorf("encoding event data: %w", err)
	}

	subject := subjectPrefix + state.Subject()

	if _, err := events.Record(ctx, outbox.Draft{Type: eventType, Subject: &subject, Data: data}); err != nil {
		return false, fmt.Errorf("recording event: %w", err)
	}

	return true, nil
}

// Deepest is the deepest level the drawdown is at or below, false when it is at none.
func (s DrawdownState) Deepest() (Level, bool) {
	if len(s.Levels) == 0 {
		return Level{}, false
	}

	return s.Levels[len(s.Levels)-1], true
}

// Subject is the level, an at sign and the crossing date, which makes each level once for each stay.
func (l Level) Subject() string {
	return string(l.Level) + "@" + l.CrossedOn.Format(time.DateOnly)
}

// RecordDeepest records one event for the deepest level of the state, with the subject prefix, which is empty or ends
// in an at sign, before the level's subject and the payload built from that level as its data. It reports false and
// records nothing when the drawdown is at no level; recording is idempotent per subject.
func RecordDeepest(ctx context.Context, events outbox.Store, eventType, subjectPrefix string, state DrawdownState, payload func(Level) any) (bool, error) {
	level, ok := state.Deepest()
	if !ok {
		return false, nil
	}

	data, err := json.Marshal(payload(level))
	if err != nil {
		return false, fmt.Errorf("encoding event data: %w", err)
	}

	subject := subjectPrefix + level.Subject()

	if _, err := events.Record(ctx, outbox.Draft{Type: eventType, Subject: &subject, Data: data}); err != nil {
		return false, fmt.Errorf("recording event: %w", err)
	}

	return true, nil
}

// HighOutcome is what judging a high state came to.
type HighOutcome int

const (
	// NoNewHigh is a latest value that is not above every earlier one, or no value.
	NoNewHigh HighOutcome = iota
	// WithinInterval is a new high, after one announced less than the interval before.
	WithinInterval
	// Announced is a new high that was recorded.
	Announced
)

// RecordHigh records one event for a new high unless one of the type, with a subject starting with the prefix, was
// announced less than the interval before. The payload is built with the date of that last event, nil when none, and
// the subject is the prefix and the date of the value, so the prefix is empty or ends in an at sign.
func RecordHigh(ctx context.Context, events outbox.Store, eventType, subjectPrefix string, state *HighState,
	interval duration.Duration, payload func(last *decimal.Date) any,
) (HighOutcome, error) {
	if state == nil || !state.NewHigh {
		return NoNewHigh, nil
	}

	last, err := monitors.LastEventDate(ctx, events, eventType, subjectPrefix)
	if err != nil {
		return NoNewHigh, err
	}

	if monitors.WithinInterval(last, interval, state.Date) {
		return WithinInterval, nil
	}

	data, err := json.Marshal(payload(last))
	if err != nil {
		return NoNewHigh, fmt.Errorf("encoding event data: %w", err)
	}

	subject := subjectPrefix + state.Date.Format(time.DateOnly)

	if _, err := events.Record(ctx, outbox.Draft{Type: eventType, Subject: &subject, Data: data}); err != nil {
		return NoNewHigh, fmt.Errorf("recording event: %w", err)
	}

	return Announced, nil
}
