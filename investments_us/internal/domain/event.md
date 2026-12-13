# Moved to pkg/outbox

Event, DraftEvent, EventOutcome, EventPolicy, EventHandler, EventHandlers, EventHandlerSource and NotificationFailedData are aliases of Event, Draft, Outcome, Policy, Handler, Handlers, HandlerSource and FailedData in pkg/outbox, and ValidEventType delegates to ValidType; see its model. NotificationFailedData is the payload of Events.NotificationFailed.

# Vars

## Events

1. Events.SnapshotIncomplete = "notification.snapshot.incomplete"
2. Events.NotificationFailed = "notification.failed"
3. Events.PortfolioDrawdown = "notification.portfolio.drawdown"
4. Events.PortfolioATH = "notification.portfolio.ath"
5. Events.PortfolioMovement = "notification.portfolio.movement"
6. Events.AllocationDrift = "notification.allocation.drift"
7. Events.PriceVolatility = "notification.price.volatility"
8. Events.PriceTarget = "notification.price.target"
9. Events.InstrumentDrawdown = "notification.instrument.drawdown"
10. Events.InstrumentATH = "notification.instrument.ath"
11. Events.PortfolioRecovery = "notification.portfolio.recovery"
12. Events.InstrumentRecovery = "notification.instrument.recovery"

Event types are dot-separated words, named here and nowhere else.

## NotificationPrefix = "notification."

Starts the type of every event that produces a notification. The convention replaces a list of notifying types: the events worker selects events by it, and the notifications file may configure only types that have it. Events of other types are for other handlers, which an events worker with another prefix or none can pick up.

## SnapshotIncompleteData

1. Date Date, the latest price date that has no completed snapshot

Payload of Events.SnapshotIncomplete. The subject of the event is the date, formatted YYYY-MM-DD.

## PortfolioDrawdownData

1. Level Decimal, the negative percent level that was crossed
2. CrossedOn Date, the first date of the stay at or below the level
3. Date Date, the latest series date when it was recorded
4. DrawdownPercent Decimal, the drawdown on Date, zero or negative
5. ValueUSD Decimal, the securities value on Date
6. HighDate Date, the date of the all-time high
7. HighValueUSD Decimal, the securities value on HighDate

Payload of Events.PortfolioDrawdown. The subject of the event is the level, an at sign and the crossing date, for example -6@2026-11-10. The level is formatted without trailing zeros, so a level keeps its subject when the increment changes to another divisor of it.

## PortfolioATHData

1. Date Date, the date of the new high
2. ValueUSD Decimal, the securities value on Date
3. PreviousHighDate Date
4. PreviousHighValueUSD Decimal
5. IncreaseUSD Decimal, over the previous high
6. IncreasePercent Decimal, over the previous high
7. LastAnnouncedDate *Date, the date of the last announced high, nil for the first

Payload of Events.PortfolioATH. The subject of the event is Date, formatted YYYY-MM-DD.

## PortfolioMovementData

1. Date Date, the latest snapshot date
2. Direction string, up or down
3. Window string, the window as the operator wrote it
4. StartDate Date, the base date of the window
5. StartValueUSD Decimal
6. EndValueUSD Decimal
7. MarketUSD Decimal
8. MarketPercent Decimal, of StartValueUSD
9. TradesUSD Decimal
10. Gainers []Contributor
11. Losers []Contributor

Payload of Events.PortfolioMovement. The subject of the event is Date, an at sign and Direction, for example 2026-11-20@up. Date is also what the monitor's interval is measured from.

## AllocationDriftData

1. Group string
2. Side string, above or below
3. Date Date, the latest snapshot date
4. StayStart Date, the first date of the stay outside the band
5. AllocationPercent Decimal, the group's share of the securities value on Date
6. MinPercent *Decimal, the configured minimum, nil when none
7. MaxPercent *Decimal, the configured maximum, nil when none
8. Members []MemberAllocation

Payload of Events.AllocationDrift. The subject of the event is the group name, the side and StayStart, joined by at signs, for example us-core@above@2026-11-17. The bounds are the ones configured when it was recorded, so the message still reads right after a retune.

## PriceVolatilityData

1. Instrument string, the ticker
2. Date Date, the latest price date
3. Direction string, up or down
4. Window string, as the operator wrote it
5. Lookback string, as the operator wrote it, or the default that applied
6. StartDate Date, the last price date on or before the window start
7. MovePercent Decimal, the adjusted close change over the window
8. Variation Decimal, the move in standard deviations, signed
9. Threshold Decimal, the configured number of standard deviations
10. VolatilityPercent Decimal, the standard deviation of the baseline moves
11. Moves int, how many moves the volatility is taken from

Payload of Events.PriceVolatility. The subject of the event is the ticker, Date and Direction, joined by at signs, for example QQQ@2026-11-20@up. Date is also what the instrument's interval is measured from.

## PriceTargetData

1. Instrument string, the ticker
2. Price Decimal, the target, normalized
3. Date Date, the latest price date
4. Low Decimal, the day's low
5. High Decimal, the day's high
6. Close Decimal, the day's close
7. Note string, why the target exists; omitted from the JSON when empty

Payload of Events.PriceTarget. The subject of the event is the ticker and Price joined by an at sign, for example QQQ@232. Prices are unadjusted. The subject carries no date, so a target is announced once until the event is deleted, which the outbox does a year after it was handled.

## InstrumentDrawdownData

1. Instrument string, the ticker
2. Level Decimal, the level crossed
3. CrossedOn Date, the first date of the stay at or below the level
4. Date Date, the latest price date
5. DrawdownPercent Decimal, zero or negative
6. Close Decimal, the adjusted close on Date
7. HighDate Date, the date of the all-time high
8. HighClose Decimal, the adjusted close at the high

Payload of Events.InstrumentDrawdown. The subject of the event is the ticker, Level and CrossedOn joined by at signs, for example QQQ@-5@2026-11-05.

## InstrumentATHData

1. Instrument string, the ticker
2. Date Date, the date of the new high
3. Close Decimal, the adjusted close on Date
4. PreviousHighDate Date, the date of the highest earlier close
5. PreviousHigh Decimal, that close
6. IncreasePercent Decimal, the increase over it
7. LastAnnouncedDate *Date, the date of the instrument's last announced high, omitted when none

Payload of Events.InstrumentATH. The subject of the event is the ticker and Date joined by an at sign, for example QQQ@2026-11-20. Date is also what the instrument's interval is measured from.

## IsNotification(eventType string) bool

Report whether eventType starts with NotificationPrefix.


## PortfolioRecoveryData

1. Level Decimal, the negative percent level recovered
2. RecoveredOn Date, the day after the most recent date at or below the level
3. Date Date, the latest series date when it was recorded
4. DrawdownPercent Decimal, the drawdown on Date, zero or negative
5. ValueUSD Decimal, the securities value on Date
6. HighDate Date, the date of the all-time high
7. HighValueUSD Decimal, the securities value on HighDate
8. LowDate Date, the date of the lowest value since the high
9. LowPercent Decimal, the low as a percent of the high, negative

Payload of Events.PortfolioRecovery. The subject of the event is the level, an at sign and the recovery date, for example -6@2026-12-05, formatted as for PortfolioDrawdownData.

## InstrumentRecoveryData

1. Ticker string
2. the fields of PortfolioRecoveryData, with Close and HighClose, adjusted, in place of the values

Payload of Events.InstrumentRecovery. The subject of the event is the ticker, Level and RecoveredOn joined by at signs, for example QQQ@-5@2026-12-05.
