package domain

import (
	"context"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
)

// PriceTarget is an instrument's price range on its latest price date and whether a target price lies within it.
type PriceTarget struct {
	Date    decimal.Date
	Low     decimal.Decimal
	High    decimal.Decimal
	Close   decimal.Decimal
	Reached bool
}

// PriceVolatility is an instrument's price move over a window on its latest price date, against the volatility of
// its moves of the same length over a look-back. Prices are unadjusted.
type PriceVolatility struct {
	Date              decimal.Date
	StartDate         decimal.Date     // last price date on or before the window start
	MovePercent       decimal.Decimal  // price change over the window
	Close             decimal.Decimal  // the latest price
	Moves             int              // moves in the look-back the volatility is taken from
	VolatilityPercent *decimal.Decimal // sample standard deviation of those moves; nil when there are fewer than two or it is zero
	Variation         *decimal.Decimal // MovePercent over VolatilityPercent, in standard deviations, signed; nil without volatility
	AtLeastUp         bool             // Variation is at or above the threshold
	AtLeastDown       bool             // Variation is at or below minus the threshold
}

// DrawdownLevel is a level the drawdown is at or below.
type DrawdownLevel struct {
	Level     decimal.Decimal // negative percent, a multiple of the increment
	CrossedOn decimal.Date    // first date of the current stay at or below the level
}

// DrawdownState is the drawdown of an instrument's latest price from its all-time high. Prices are unadjusted.
type DrawdownState struct {
	Date            decimal.Date
	Close           decimal.Decimal
	DrawdownPercent decimal.Decimal // zero or negative
	HighDate        decimal.Date
	HighClose       decimal.Decimal
	Levels          []DrawdownLevel // shallowest first, capped by the store
}

// Extreme is a price on a date.
type Extreme struct {
	Date  decimal.Date
	Close decimal.Decimal
}

// HighState is an instrument's latest price against its highest earlier one. Prices are unadjusted.
type HighState struct {
	Date            decimal.Date
	Close           decimal.Decimal
	Previous        *Extreme        // highest earlier price, earliest date wins a tie; nil for the first price
	NewHigh         bool            // the price is strictly above every earlier one
	IncreasePercent decimal.Decimal // over the previous high; empty without one
}

// MaxContributors is the most gainers and the most losers a movement reports.
const MaxContributors = 3

// Contributor is an instrument and its market movement over a window, in BRL.
type Contributor struct {
	InstrumentID int             `json:"instrument_id"`
	Name         string          `json:"name"`
	Movement     decimal.Decimal `json:"movement"`
}

// MarketMovement is the movement of the marked holdings' prices over a window ending at the latest snapshot date.
type MarketMovement struct {
	StartDate     decimal.Date     // last snapshot date on or before the window start
	EndDate       decimal.Date     // latest snapshot date
	StartValue    decimal.Decimal  // gross value of the marked holdings on StartDate
	EndValue      decimal.Decimal  // gross value of the marked holdings on EndDate
	Market        decimal.Decimal  // sum of daily units held at the previous snapshot times the price change
	MarketPercent *decimal.Decimal // of StartValue; nil when it is zero
	Trades        decimal.Decimal  // the value change minus Market
	AtLeastUp     bool             // MarketPercent is at or above the threshold
	AtLeastDown   bool             // MarketPercent is at or below minus the threshold
	Gainers       []Contributor    // largest positive movements first, at most MaxContributors
	Losers        []Contributor    // largest negative movements first, at most MaxContributors
}

// MonitorStore is the read side the market monitors use, implemented by internal/storage/postgres.
type MonitorStore interface {
	// GetPriceTarget returns the instrument's range on its latest price date, or nil when it has no price. A day with
	// no high and low is judged on its price alone. Returns ErrInvalidInput for a price that is not positive.
	GetPriceTarget(ctx context.Context, instrumentID int, price decimal.Decimal) (*PriceTarget, error)
	// GetPriceVolatility returns the instrument's move over window on its latest price date against its volatility,
	// or nil when it has no price on or before the window start. Returns ErrInvalidInput for a threshold that is
	// not positive.
	GetPriceVolatility(ctx context.Context, instrumentID int, window, lookback duration.Duration, threshold decimal.Decimal) (*PriceVolatility, error)
	// GetInstrumentDrawdownState returns the drawdown of the instrument's latest price from its all-time high, with
	// every level of the increment it is at or below. Empty (zero date) when the instrument has no price.
	// Returns ErrInvalidInput for an increment that is not positive.
	GetInstrumentDrawdownState(ctx context.Context, instrumentID int, increment decimal.Decimal) (DrawdownState, error)
	// GetInstrumentHighState returns the instrument's latest price against its highest earlier one, or nil when it
	// has no price.
	GetInstrumentHighState(ctx context.Context, instrumentID int) (*HighState, error)
	// GetMarketMovement returns the market movement over window ending at the latest snapshot date, or nil when
	// there is no snapshot on or before the window start. Returns ErrInvalidInput for a threshold that is not positive.
	GetMarketMovement(ctx context.Context, window duration.Duration, threshold decimal.Decimal) (*MarketMovement, error)
	// ListHeldInstrumentIDs returns the marked instruments with a price series that are held on the latest snapshot date.
	ListHeldInstrumentIDs(ctx context.Context) ([]int, error)
}

// PriceTargetData is the payload of Events.PriceTarget.
type PriceTargetData struct {
	InstrumentID int             `json:"instrument_id"`
	Name         string          `json:"name"`
	Price        decimal.Decimal `json:"price"`
	Date         decimal.Date    `json:"date"`
	Low          decimal.Decimal `json:"low"`
	High         decimal.Decimal `json:"high"`
	Close        decimal.Decimal `json:"close"`
	Note         string          `json:"note,omitempty"`
	FX           *FXRate         `json:"fx,omitempty"`
}

// PriceVolatilityData is the payload of Events.PriceVolatility.
type PriceVolatilityData struct {
	InstrumentID      int             `json:"instrument_id"`
	Name              string          `json:"name"`
	Date              decimal.Date    `json:"date"`
	Direction         string          `json:"direction"`
	Window            string          `json:"window"`
	Lookback          string          `json:"lookback"`
	StartDate         decimal.Date    `json:"start_date"`
	MovePercent       decimal.Decimal `json:"move_percent"`
	Variation         decimal.Decimal `json:"variation"`
	Threshold         decimal.Decimal `json:"threshold"`
	VolatilityPercent decimal.Decimal `json:"volatility_percent"`
	Moves             int             `json:"moves"`
	Close             decimal.Decimal `json:"close"`
	FX                *FXRate         `json:"fx,omitempty"`
}

// InstrumentDrawdownData is the payload of Events.InstrumentDrawdown. Prices are unadjusted.
type InstrumentDrawdownData struct {
	InstrumentID    int             `json:"instrument_id"`
	Name            string          `json:"name"`
	Level           decimal.Decimal `json:"level"`
	CrossedOn       decimal.Date    `json:"crossed_on"`
	Date            decimal.Date    `json:"date"`
	DrawdownPercent decimal.Decimal `json:"drawdown_percent"`
	Close           decimal.Decimal `json:"close"`
	HighDate        decimal.Date    `json:"high_date"`
	HighClose       decimal.Decimal `json:"high_close"`
	FX              *FXRate         `json:"fx,omitempty"`
}

// InstrumentATHData is the payload of Events.InstrumentATH. Prices are unadjusted.
type InstrumentATHData struct {
	InstrumentID      int             `json:"instrument_id"`
	Name              string          `json:"name"`
	Date              decimal.Date    `json:"date"`
	Close             decimal.Decimal `json:"close"`
	PreviousHighDate  decimal.Date    `json:"previous_high_date"`
	PreviousHigh      decimal.Decimal `json:"previous_high"`
	IncreasePercent   decimal.Decimal `json:"increase_percent"`
	LastAnnouncedDate *decimal.Date   `json:"last_announced_date,omitempty"`
	FX                *FXRate         `json:"fx,omitempty"`
}

// PortfolioMovementData is the payload of Events.PortfolioMovement.
type PortfolioMovementData struct {
	Date          decimal.Date    `json:"date"`
	Direction     string          `json:"direction"`
	Window        string          `json:"window"`
	StartDate     decimal.Date    `json:"start_date"`
	StartValue    decimal.Decimal `json:"start_value"`
	EndValue      decimal.Decimal `json:"end_value"`
	Market        decimal.Decimal `json:"market"`
	MarketPercent decimal.Decimal `json:"market_percent"`
	Trades        decimal.Decimal `json:"trades"`
	Gainers       []Contributor   `json:"gainers"`
	Losers        []Contributor   `json:"losers"`
	FX            *FXRate         `json:"fx,omitempty"`
}
