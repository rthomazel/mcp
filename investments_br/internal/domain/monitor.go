package domain

import (
	"context"

	"github.com/rthomazel/mcp/pkg/decimal"
)

// PriceTarget is an instrument's price range on its latest price date and whether a target price lies within it.
type PriceTarget struct {
	Date    decimal.Date
	Low     decimal.Decimal
	High    decimal.Decimal
	Close   decimal.Decimal
	Reached bool
}

// MonitorStore is the read side the market monitors use, implemented by internal/storage/postgres.
type MonitorStore interface {
	// GetPriceTarget returns the instrument's range on its latest price date, or nil when it has no price. A day with
	// no high and low is judged on its price alone. Returns ErrInvalidInput for a price that is not positive.
	GetPriceTarget(ctx context.Context, instrumentID int, price decimal.Decimal) (*PriceTarget, error)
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
