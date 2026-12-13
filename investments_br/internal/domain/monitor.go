package domain

import (
	"context"

	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/duration"
	"github.com/rthomazel/mcp/pkg/extremes"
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

// The state of a price series against its all-time high, read in SQL and shared with the other servers. Prices are
// unadjusted.
type (
	DrawdownLevel = extremes.Level
	DrawdownState = extremes.DrawdownState
	Extreme       = extremes.Point
	HighState     = extremes.HighState
	RecoveryState = extremes.RecoveryState
)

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

// AllocationGroup is a named set of holdings judged as one against a band of allocation, in percent. A holding is a
// member when its class, tax category or id is named.
type AllocationGroup struct {
	Name          string
	Classes       []string
	TaxCategories []string
	Instruments   []int
	MinPercent    *decimal.Decimal // nil means no minimum
	MaxPercent    *decimal.Decimal // nil means no maximum
}

// Sides of a band a group is outside of.
const (
	SideAbove = "above"
	SideBelow = "below"
)

// MemberAllocation is a holding's share of the gross value of all assets.
type MemberAllocation struct {
	InstrumentID      int             `json:"instrument_id"`
	Name              string          `json:"name"`
	AllocationPercent decimal.Decimal `json:"allocation_percent"`
	Value             decimal.Decimal `json:"value"`
}

// GroupAllocation is a group's allocation on the latest date and its stay outside the band.
type GroupAllocation struct {
	Name              string
	AllocationPercent decimal.Decimal
	Side              string        // SideAbove, SideBelow, or empty when inside the band
	StayStart         *decimal.Date // first date of the current stay on Side; nil when inside the band
	Members           []MemberAllocation
}

// AllocationDrift is every group's allocation on the latest date of the asset series.
type AllocationDrift struct {
	Date      decimal.Date
	Groups    []GroupAllocation // in the order of the input groups
	Unmatched []string          // named classes, tax categories and ids that match no asset; their allocation is zero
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
	// GetAllocationDrift judges every group against its band on the latest date of the asset series, or returns nil
	// when there is no such date or the assets are worth zero. A holding in two groups is ErrInvalidInput.
	GetAllocationDrift(ctx context.Context, groups []AllocationGroup) (*AllocationDrift, error)
	// GetPerformance returns the instrument's return over window on its latest price date against the benchmark's, or
	// nil when the instrument or a benchmark instrument has no price on or before the window start. Returns
	// ErrMissingRates when an index lacks a figure the window needs, ErrInstrumentNotFound for a benchmark instrument
	// that is not registered and ErrInvalidInput for a threshold that is not positive.
	GetPerformance(ctx context.Context, instrumentID int, benchmark Benchmark, window duration.Duration, threshold decimal.Decimal) (*Performance, error)
	// GetPortfolioDrawdownState returns the drawdown of the assets' gross value on the latest complete snapshot day
	// from its all-time high, with every level of the increment it is at or below. The state's Close and HighClose
	// are values in BRL. Empty (zero date) when there is no complete snapshot day. Returns ErrInvalidInput for an
	// increment that is not positive.
	GetPortfolioDrawdownState(ctx context.Context, increment decimal.Decimal) (DrawdownState, error)
	// GetPortfolioHighState returns the assets' gross value on the latest complete snapshot day against the highest
	// earlier one, or nil when there is no such day. The state's Close and Extreme.Close are values in BRL.
	GetPortfolioHighState(ctx context.Context) (*HighState, error)
	// GetInstrumentRecoveryState returns the recovery of the instrument's latest price from the low of its decline from
	// the all-time high: the shallowest level the decline reached and the price is back above, and since when.
	// Returns ErrInvalidInput for an increment that is not positive.
	GetInstrumentRecoveryState(ctx context.Context, instrumentID int, increment decimal.Decimal) (RecoveryState, error)
	// GetPortfolioRecoveryState is GetInstrumentRecoveryState over the assets' gross value on the latest complete
	// snapshot day. Empty (zero date) when there is no such day.
	GetPortfolioRecoveryState(ctx context.Context, increment decimal.Decimal) (RecoveryState, error)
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

// PortfolioDrawdownData is the payload of Events.PortfolioDrawdown. Values are the gross value of the assets in BRL.
type PortfolioDrawdownData struct {
	Level           decimal.Decimal `json:"level"`
	CrossedOn       decimal.Date    `json:"crossed_on"`
	Date            decimal.Date    `json:"date"`
	DrawdownPercent decimal.Decimal `json:"drawdown_percent"`
	Value           decimal.Decimal `json:"value"`
	HighDate        decimal.Date    `json:"high_date"`
	HighValue       decimal.Decimal `json:"high_value"`
	FX              *FXRate         `json:"fx,omitempty"`
}

// PortfolioATHData is the payload of Events.PortfolioATH. Values are the gross value of the assets in BRL.
type PortfolioATHData struct {
	Date              decimal.Date    `json:"date"`
	Value             decimal.Decimal `json:"value"`
	PreviousHighDate  decimal.Date    `json:"previous_high_date"`
	PreviousHigh      decimal.Decimal `json:"previous_high"`
	Increase          decimal.Decimal `json:"increase,omitempty"` // in BRL over the previous high; absent in events recorded before it was carried
	IncreasePercent   decimal.Decimal `json:"increase_percent"`
	LastAnnouncedDate *decimal.Date   `json:"last_announced_date,omitempty"`
	FX                *FXRate         `json:"fx,omitempty"`
}

// InstrumentRecoveryData is the payload of Events.InstrumentRecovery. Prices are unadjusted.
type InstrumentRecoveryData struct {
	InstrumentID    int             `json:"instrument_id"`
	Name            string          `json:"name"`
	Level           decimal.Decimal `json:"level"`
	RecoveredOn     decimal.Date    `json:"recovered_on"`
	Date            decimal.Date    `json:"date"`
	DrawdownPercent decimal.Decimal `json:"drawdown_percent"`
	Close           decimal.Decimal `json:"close"`
	HighDate        decimal.Date    `json:"high_date"`
	HighClose       decimal.Decimal `json:"high_close"`
	LowDate         decimal.Date    `json:"low_date"`
	LowPercent      decimal.Decimal `json:"low_percent"`
	FX              *FXRate         `json:"fx,omitempty"`
}

// PortfolioRecoveryData is the payload of Events.PortfolioRecovery. Values are the gross value of the assets in BRL.
type PortfolioRecoveryData struct {
	Level           decimal.Decimal `json:"level"`
	RecoveredOn     decimal.Date    `json:"recovered_on"`
	Date            decimal.Date    `json:"date"`
	DrawdownPercent decimal.Decimal `json:"drawdown_percent"`
	Value           decimal.Decimal `json:"value"`
	HighDate        decimal.Date    `json:"high_date"`
	HighValue       decimal.Decimal `json:"high_value"`
	LowDate         decimal.Date    `json:"low_date"`
	LowPercent      decimal.Decimal `json:"low_percent"`
	FX              *FXRate         `json:"fx,omitempty"`
}

// TaxBandStepData is the payload of Events.TaxBandStep. Both taxes are the estimate on the lot's gain held constant.
type TaxBandStepData struct {
	InstrumentID int             `json:"instrument_id"`
	Name         string          `json:"name"`
	LotID        int64           `json:"lot_id"`
	OpenedOn     decimal.Date    `json:"opened_on"`
	Date         decimal.Date    `json:"date"`
	StepDate     decimal.Date    `json:"step_date"`
	DaysAway     int             `json:"days_away"`
	Gain         decimal.Decimal `json:"gain"`
	RateNow      decimal.Decimal `json:"rate_now"`
	RateAfter    decimal.Decimal `json:"rate_after"`
	IOFNow       decimal.Decimal `json:"iof_now"`
	IOFAfter     decimal.Decimal `json:"iof_after"`
	TaxNow       decimal.Decimal `json:"tax_now"`
	TaxAfter     decimal.Decimal `json:"tax_after"`
	Saving       decimal.Decimal `json:"saving"`
	FX           *FXRate         `json:"fx,omitempty"`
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

// AllocationDriftData is the payload of Events.AllocationDrift.
type AllocationDriftData struct {
	Group             string             `json:"group"`
	Side              string             `json:"side"`
	Date              decimal.Date       `json:"date"`
	StayStart         decimal.Date       `json:"stay_start"`
	AllocationPercent decimal.Decimal    `json:"allocation_percent"`
	MinPercent        *decimal.Decimal   `json:"min_percent,omitempty"`
	MaxPercent        *decimal.Decimal   `json:"max_percent,omitempty"`
	Members           []MemberAllocation `json:"members"`
	FX                *FXRate            `json:"fx,omitempty"`
}

// InstrumentPerformanceData is the payload of Events.InstrumentPerf. Returns are price returns on unadjusted prices.
type InstrumentPerformanceData struct {
	InstrumentID    int             `json:"instrument_id"`
	Name            string          `json:"name"`
	Benchmark       string          `json:"benchmark"` // the index, or the name of the benchmark instrument
	Date            decimal.Date    `json:"date"`
	Direction       string          `json:"direction"`
	Window          string          `json:"window"`
	StartDate       decimal.Date    `json:"start_date"`
	Return          decimal.Decimal `json:"return"`
	BenchmarkReturn decimal.Decimal `json:"benchmark_return"`
	Spread          decimal.Decimal `json:"spread"`
	Threshold       decimal.Decimal `json:"threshold"`
	Close           decimal.Decimal `json:"close"`
	FX              *FXRate         `json:"fx,omitempty"`
}
