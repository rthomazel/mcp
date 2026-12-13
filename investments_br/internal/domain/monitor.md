# Types

## PriceTarget

1. Date Date, the latest price date of the instrument
2. Low Decimal, the day's low, or the price when none is stored
3. High Decimal, the day's high, or the price when none is stored
4. Close Decimal, the price
5. Reached bool, whether the target lies within the range, ends included

## MonitorStore

The read side the market monitors use, implemented by the Postgres store.

## PriceTargetData

The payload of the price target event: the instrument id and name, the target price, the date, low, high and close of the day, the target's note and the foreign currency rate when there is one. Amounts are BRL.

# Functions

## MonitorStore.GetPriceTarget(ctx Context, instrumentID int, price Decimal) (\*PriceTarget, error)

Return the instrument's range on its latest price date, or nil when it has no price.

#### Errors

- Return ErrInvalidInput for a price that is not positive.

## PriceVolatility

1. Date Date, the latest price date
2. StartDate Date, the last price date on or before the window start
3. MovePercent Decimal, the price change over the window
4. Close Decimal, the latest price
5. Moves int, how many moves of the look-back the volatility comes from
6. VolatilityPercent \*Decimal, the sample standard deviation of those moves; nil when there are fewer than two or it is zero
7. Variation \*Decimal, the move over the volatility, signed; nil without volatility
8. AtLeastUp, AtLeastDown bool, whether the variation reaches the threshold in each direction

## PriceVolatilityData

The payload of the price volatility event: the instrument id and name, the date, direction, window and look-back, the start date, move, variation, threshold, volatility, moves, the close and the foreign currency rate when there is one.

## MonitorStore.GetPriceVolatility(ctx Context, instrumentID int, window Duration, lookback Duration, threshold Decimal) (\*PriceVolatility, error)

Return the instrument's move over the window on its latest price date against the volatility of its moves of the same length over the look-back, or nil when it has no price on or before the window start.

#### Errors

- Return ErrInvalidInput for a threshold that is not positive.

## DrawdownLevel, DrawdownState, Extreme and HighState

Aliases of Level, DrawdownState, Point and HighState in pkg/extremes, shared with the other servers; see its model. The state is the series' latest date and value, its drawdown from the all-time high, the date and value of that high and the levels it is at or below; the high state is the latest date and value against the highest earlier one. For an instrument the values are unadjusted prices; for the portfolio, the gross value of the assets.

## InstrumentDrawdownData and InstrumentATHData

The payloads of the instrument drawdown and all-time high events: the instrument id and name, the figures of the state, the last announced high date for the latter, and the foreign currency rate when there is one. Prices are unadjusted.

## MonitorStore.GetInstrumentDrawdownState(ctx Context, instrumentID int, increment Decimal) (DrawdownState, error)

Return the drawdown of the instrument's latest price from its all-time high, with every level of the increment it is at or below; the state is empty when the instrument has no price.

#### Errors

- Return ErrInvalidInput for an increment that is not positive.

## MonitorStore.GetInstrumentHighState(ctx Context, instrumentID int) (\*HighState, error)

Return the instrument's latest price against its highest earlier one, or nil when it has no price.

## MonitorStore.ListHeldInstrumentIDs(ctx Context) ([]int, error)

Return the marked instruments with a price series that have a holding on the latest snapshot date.

## PortfolioDrawdownData and PortfolioATHData

The payloads of the portfolio drawdown and all-time high events: the figures of the state with values in place of closes, the level and its crossing date for the former, the increase over the previous high in BRL, absent in events recorded before it was carried, and the last announced high date for the latter, and the foreign currency rate when there is one. The values are the gross value of the assets in BRL.

## MonitorStore.GetPortfolioDrawdownState(ctx Context, increment Decimal) (DrawdownState, error)

Return the drawdown of the assets' gross value on the latest complete snapshot day from its all-time high, with every level of the increment it is at or below; Close and HighClose are values. The state is empty when there is no such day.

#### Errors

- Return ErrInvalidInput for an increment that is not positive.

## MonitorStore.GetPortfolioHighState(ctx Context) (\*HighState, error)

Return the assets' gross value on the latest complete snapshot day against the highest earlier one, or nil when there is no such day.

## Contributor and MarketMovement

A contributor is an instrument id, name and its market movement in BRL. MaxContributors = 3 is the most gainers and losers reported.

The movement is over a window ending at the latest snapshot date: the start date (the last snapshot date on or before the window start), the end date, the gross value of the marked holdings on each, the market movement (the sum over the days of the units held at the earlier snapshot times the change of the price, a price being a snapshot's gross value over its units), the trades (the value change minus the market), the market movement as a percent of the start value (nil when that is zero), whether it reaches the threshold up or down, and the largest gainers and losers. Only marked holdings are in it; accrual and manual holdings grow by the rate, not the market.

## PortfolioMovementData

The payload of the portfolio movement event: the window figures, the percent, the contributors and the foreign currency rate when there is one.

## MonitorStore.GetMarketMovement(ctx Context, window Duration, threshold Decimal) (\*MarketMovement, error)

Return the market movement over the window ending at the latest snapshot date, or nil when there is no snapshot, or none on or before the window start.

#### Errors

- Return ErrInvalidInput for a threshold that is not positive.

## AllocationGroup, MemberAllocation, GroupAllocation and AllocationDrift

A group is a name, the classes, tax categories and instrument ids that make its members, and a minimum and a maximum allocation in percent, either of which may be absent. A holding is a member when its class, tax category or id is named. The sides are above and below.

A member's allocation is its gross value over the gross value of all assets on the day, with the value. A group's allocation carries its side, nil when inside the band, the first date of the stay outside it, and its members. The drift is the latest date, every group in the order given, and the named classes, tax categories and ids that match no asset, whose allocation is zero.

## AllocationDriftData

The payload of the allocation drift event: the group, side, date, stay start, allocation, the bounds, the members and the foreign currency rate when there is one.

## MonitorStore.GetAllocationDrift(ctx Context, groups []AllocationGroup) (\*AllocationDrift, error)

Judge every group against its band on the latest date of the asset series, or return nil when there is no such date or the assets are worth zero.

#### Errors

- Return ErrInvalidInput for a holding in two groups.

## IsClass(name string) bool

Whether name is an instrument class (in domain/instrument).

## InstrumentPerformanceData

The payload of the instrument performance event: the instrument id and name, the benchmark (the index, or the name of the benchmark instrument), the date, direction, window and start date, the two returns, the spread, the threshold, the close and the foreign currency rate when there is one. Returns are price returns on unadjusted prices.

## MonitorStore.GetPerformance(ctx Context, instrumentID int, benchmark Benchmark, window Duration, threshold Decimal) (\*Performance, error)

Return the instrument's return over the window on its latest price date against the benchmark's over the same dates, or nil when the instrument or a benchmark instrument has no price on or before the window start.

#### Errors

- Return ErrMissingRates when an index lacks a figure the window needs.
- Return ErrInstrumentNotFound for a benchmark instrument that is not registered.
- Return ErrInvalidInput for a threshold that is not positive.

## RecoveryState

Alias of RecoveryState in pkg/extremes. For an instrument the values are unadjusted prices; for the portfolio, the gross value of the assets.

## PortfolioRecoveryData and InstrumentRecoveryData

Payloads of PortfolioRecovery and InstrumentRecovery: the fields of the US PortfolioRecoveryData, with the instrument id and currency for the instrument. Subjects are the level and recovery date joined by an at sign, and for an instrument the id and an at sign first. The amounts are in the currency of the series.

## MonitorStore.GetPortfolioRecoveryState(ctx Context, increment Decimal) (RecoveryState, error)

GetPortfolioDrawdownState's series read with extremes.ReadRecovery. A zero state without two complete snapshot days. ErrInvalidInput for an increment that is not positive.

## MonitorStore.GetInstrumentRecoveryState(ctx Context, instrumentID int, increment Decimal) (RecoveryState, error)

GetInstrumentDrawdownState's series read with extremes.ReadRecovery. Same errors.
