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

// MonitorStore is the read side the market monitors use, implemented by internal/storage/postgres.
type MonitorStore interface {
	// GetPriceTarget returns the instrument's range on its latest price date, or nil when it has no price. A day with
	// no high and low is judged on its price alone. Returns ErrInvalidInput for a price that is not positive.
	GetPriceTarget(ctx context.Context, instrumentID int, price decimal.Decimal) (*PriceTarget, error)
	// GetPriceVolatility returns the instrument's move over window on its latest price date against its volatility,
	// or nil when it has no price on or before the window start. Returns ErrInvalidInput for a threshold that is
	// not positive.
	GetPriceVolatility(ctx context.Context, instrumentID int, window, lookback duration.Duration, threshold decimal.Decimal) (*PriceVolatility, error)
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
