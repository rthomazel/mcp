package domain

import (
	"github.com/rthomazel/mcp/pkg/notify"
	"github.com/rthomazel/mcp/pkg/outbox"
)

// EventTypes names the event types in one place.
type EventTypes struct {
	SnapshotIncomplete string
	NotificationFailed string
	PortfolioDrawdown  string
	PortfolioATH       string
	PortfolioMovement  string
	AllocationDrift    string
	PriceVolatility    string
	PriceTarget        string
	InstrumentDrawdown string
	InstrumentATH      string
	PortfolioRecovery  string
	InstrumentRecovery string
}

// Events holds the event type names, dot-separated lowercase words.
var Events = EventTypes{
	SnapshotIncomplete: "notification.snapshot.incomplete",
	NotificationFailed: "notification.failed",
	PortfolioDrawdown:  "notification.portfolio.drawdown",
	PortfolioATH:       "notification.portfolio.ath",
	PortfolioMovement:  "notification.portfolio.movement",
	AllocationDrift:    "notification.allocation.drift",
	PriceVolatility:    "notification.price.volatility",
	PriceTarget:        "notification.price.target",
	InstrumentDrawdown: "notification.instrument.drawdown",
	InstrumentATH:      "notification.instrument.ath",
	PortfolioRecovery:  "notification.portfolio.recovery",
	InstrumentRecovery: "notification.instrument.recovery",
}

// NotificationPrefix starts the type of every event that produces a notification.
// The convention replaces a list: the events worker selects by it, and the
// notifications file may configure only types that have it.
const NotificationPrefix = notify.Prefix

// IsNotification reports whether the event type produces a notification.
func IsNotification(eventType string) bool { return notify.IsNotification(eventType) }

// SnapshotIncompleteData is the payload of Events.SnapshotIncomplete.
type SnapshotIncompleteData struct {
	Date Date `json:"date"`
}

// PortfolioDrawdownData is the payload of Events.PortfolioDrawdown. The subject
// of the event is the level, an at sign and the crossing date.
type PortfolioDrawdownData struct {
	Level           Decimal `json:"level"`
	CrossedOn       Date    `json:"crossed_on"`
	Date            Date    `json:"date"`
	DrawdownPercent Decimal `json:"drawdown_percent"`
	ValueUSD        Decimal `json:"value_usd"`
	HighDate        Date    `json:"high_date"`
	HighValueUSD    Decimal `json:"high_value_usd"`
}

// PortfolioATHData is the payload of Events.PortfolioATH. The subject of the
// event is the date of the high.
type PortfolioATHData struct {
	Date                 Date    `json:"date"`
	ValueUSD             Decimal `json:"value_usd"`
	PreviousHighDate     Date    `json:"previous_high_date"`
	PreviousHighValueUSD Decimal `json:"previous_high_value_usd"`
	IncreaseUSD          Decimal `json:"increase_usd"`
	IncreasePercent      Decimal `json:"increase_percent"`
	LastAnnouncedDate    *Date   `json:"last_announced_date,omitempty"`
}

// PortfolioMovementData is the payload of Events.PortfolioMovement. The
// subject of the event is the date, an at sign and the direction, up or down.
type PortfolioMovementData struct {
	Date          Date          `json:"date"`
	Direction     string        `json:"direction"`
	Window        string        `json:"window"`
	StartDate     Date          `json:"start_date"`
	StartValueUSD Decimal       `json:"start_value_usd"`
	EndValueUSD   Decimal       `json:"end_value_usd"`
	MarketUSD     Decimal       `json:"market_usd"`
	MarketPercent Decimal       `json:"market_percent"`
	TradesUSD     Decimal       `json:"trades_usd"`
	Gainers       []Contributor `json:"gainers"`
	Losers        []Contributor `json:"losers"`
}

// AllocationDriftData is the payload of Events.AllocationDrift. The subject of
// the event is the group name, the side and the stay start, joined by at signs.
type AllocationDriftData struct {
	Group             string             `json:"group"`
	Side              string             `json:"side"`
	Date              Date               `json:"date"`
	StayStart         Date               `json:"stay_start"`
	AllocationPercent Decimal            `json:"allocation_percent"`
	MinPercent        *Decimal           `json:"min_percent,omitempty"`
	MaxPercent        *Decimal           `json:"max_percent,omitempty"`
	Members           []MemberAllocation `json:"members"`
}

// PriceVolatilityData is the payload of Events.PriceVolatility. The subject of
// the event is the ticker, the date and the direction, joined by at signs.
type PriceVolatilityData struct {
	Instrument        string  `json:"instrument"`
	Date              Date    `json:"date"`
	Direction         string  `json:"direction"`
	Window            string  `json:"window"`
	Lookback          string  `json:"lookback"`
	StartDate         Date    `json:"start_date"`
	MovePercent       Decimal `json:"move_percent"`
	Variation         Decimal `json:"variation"`
	Threshold         Decimal `json:"threshold"`
	VolatilityPercent Decimal `json:"volatility_percent"`
	Moves             int     `json:"moves"`
}

// PriceTargetData is the payload of Events.PriceTarget. The subject of the
// event is the ticker and the target price, joined by an at sign. Prices are unadjusted.
type PriceTargetData struct {
	Instrument string  `json:"instrument"`
	Price      Decimal `json:"price"`
	Date       Date    `json:"date"`
	Low        Decimal `json:"low"`
	High       Decimal `json:"high"`
	Close      Decimal `json:"close"`
	Note       string  `json:"note,omitempty"`
}

// InstrumentDrawdownData is the payload of Events.InstrumentDrawdown. The
// subject of the event is the ticker, the level and the crossing date, joined
// by at signs. Closes are adjusted.
type InstrumentDrawdownData struct {
	Instrument      string  `json:"instrument"`
	Level           Decimal `json:"level"`
	CrossedOn       Date    `json:"crossed_on"`
	Date            Date    `json:"date"`
	DrawdownPercent Decimal `json:"drawdown_percent"`
	Close           Decimal `json:"close"`
	HighDate        Date    `json:"high_date"`
	HighClose       Decimal `json:"high_close"`
}

// PortfolioRecoveryData is the payload of Events.PortfolioRecovery. The subject of
// the event is the level and the recovery date, joined by an at sign.
type PortfolioRecoveryData struct {
	Level           Decimal `json:"level"`
	RecoveredOn     Date    `json:"recovered_on"`
	Date            Date    `json:"date"`
	DrawdownPercent Decimal `json:"drawdown_percent"`
	ValueUSD        Decimal `json:"value_usd"`
	HighDate        Date    `json:"high_date"`
	HighValueUSD    Decimal `json:"high_value_usd"`
	LowDate         Date    `json:"low_date"`
	LowPercent      Decimal `json:"low_percent"`
}

// InstrumentRecoveryData is the payload of Events.InstrumentRecovery. The
// subject of the event is the ticker, the level and the recovery date, joined
// by at signs. Closes are adjusted.
type InstrumentRecoveryData struct {
	Instrument      string  `json:"instrument"`
	Level           Decimal `json:"level"`
	RecoveredOn     Date    `json:"recovered_on"`
	Date            Date    `json:"date"`
	DrawdownPercent Decimal `json:"drawdown_percent"`
	Close           Decimal `json:"close"`
	HighDate        Date    `json:"high_date"`
	HighClose       Decimal `json:"high_close"`
	LowDate         Date    `json:"low_date"`
	LowPercent      Decimal `json:"low_percent"`
}

// InstrumentATHData is the payload of Events.InstrumentATH. The subject of the
// event is the ticker and the date of the high, joined by an at sign. Closes are adjusted.
type InstrumentATHData struct {
	Instrument        string  `json:"instrument"`
	Date              Date    `json:"date"`
	Close             Decimal `json:"close"`
	PreviousHighDate  Date    `json:"previous_high_date"`
	PreviousHigh      Decimal `json:"previous_high"`
	IncreasePercent   Decimal `json:"increase_percent"`
	LastAnnouncedDate *Date   `json:"last_announced_date,omitempty"`
}

// The outbox contracts live in pkg/outbox, shared with the other servers.
type (
	Event                  = outbox.Event
	DraftEvent             = outbox.Draft
	EventOutcome           = outbox.Outcome
	EventPolicy            = outbox.Policy
	EventHandler           = outbox.Handler
	EventHandlers          = outbox.Handlers
	EventHandlerSource     = outbox.HandlerSource
	NotificationFailedData = outbox.FailedData
)

// ValidEventType reports whether eventType is dot-separated lowercase words.
func ValidEventType(eventType string) bool { return outbox.ValidType(eventType) }
