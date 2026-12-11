# Constants

DefaultFormat = "plain", the only format of a notification.

# Types

## SnapshotIncompleteRenderer

1. updates updatelog.Store

## DataRunFailedRenderer and NotificationFailedRenderer

No fields.

Turn an event into plain text from the event alone, which is what notify.Renderer requires. Each monitor's renderer is tested with unrounded input, and shows what it prints rounded; events keep the exact figures.

# Functions

## NewRenderers(updates Store) map[string]map[string]Renderer

Return the renderer of each notifying event type by format: snapshot incomplete, data run failed, price target and notification failed. Later monitors add theirs.

## SnapshotIncompleteRenderer.RenderPlainText(ctx Context, event Event) (string, error)

1. Decode the event's date.
2. List the snapshots runs of the updates log.
3. Find the newest whose range holds the date.
4. If one is found, say there are no snapshots for the date and name how that run ended, its range, the rows it saved and its error.
5. Otherwise say there are no snapshots and no run is recorded for the date: the daily job did not run.

#### Errors

- **1, 2.** return the wrapped error.

## DataRunFailedRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Decode the run and name its data type, status, provider, start, records stored, the dates it covered and its error text.

#### Errors

- Return the wrapped error for data that does not decode.

## PriceTargetRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the instrument, the target, the date and the low, high and close of the day, each with Money so the foreign currency follows, and the note when there is one.

#### Errors

- Return the wrapped error for data that does not decode.

## NotificationFailedRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the failed event's type, its recorded time and the attempts, never its payload.

#### Errors

- Return the wrapped error for data that does not decode.

## PriceVolatilityRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the instrument, the move over the window with its dates, the variation against the threshold, the usual move over the look-back with the number of moves, and the close with Money.

#### Errors

- Return the wrapped error for data that does not decode.

## InstrumentDrawdownRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the instrument, its close with its date, the drawdown from the all-time high with the high's date, and the level with the date the stay at it began, for example `Fund closed at R$ 1,91 26-12-07, -7.0% drawdown from R$ 2,06 26-10-09. Below -4% since 26-10-26.` Dates are `yy-mm-dd` through notify.ShortDate and prices are BRL alone, without the foreign currency.

#### Errors

- Return the wrapped error for data that does not decode.

## InstrumentATHRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the instrument, the new high with its date and its increase over the previous high with its date, and the date of the last high announced when there is one, through notify.LastAnnounced. Dates are `yy-mm-dd` and prices are BRL alone.

#### Errors

- Return the wrapped error for data that does not decode.

## PortfolioDrawdownRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the value of the assets and its distance from the all-time high with the high's date, the level with the date the stay at it began, and say that the series includes deposits, redemptions and accrual and not only the market. Dates are `yy-mm-dd` and amounts are BRL alone.

#### Errors

- Return the wrapped error for data that does not decode.

## PortfolioATHRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the new high of the assets and its increase over the previous high with its date, the date of the last high announced when there is one, and say that the series includes deposits, redemptions and accrual and not only the market. Dates are `yy-mm-dd` and amounts are BRL alone.

#### Errors

- Return the wrapped error for data that does not decode.

## PortfolioMovementRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the movement as a percent and in BRL over the window with its dates, the values before and after with how much was prices and how much trades, and the largest gains and losses by instrument name; every amount with Money.

#### Errors

- Return the wrapped error for data that does not decode.

## AllocationDriftRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the group, the side, the allocation against the bound that was crossed, the start of the stay, and say that allocation also moves with trades and accrual; list each member with its allocation and its value with Money.

#### Errors

- Return the wrapped error for data that does not decode.

## InstrumentPerformanceRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Say the instrument outperformed or underperformed the benchmark over the window with its dates, both returns, the spread in points against the threshold, that the returns are price returns without payouts, and the latest price with Money.

#### Errors

- Return the wrapped error for data that does not decode.

## HoldingMaturityRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Say the instrument matures on its date, today, tomorrow, in some days, or some days ago while still held, with the gross value and the estimated net value when worked out, with Money.

#### Errors

- Return the wrapped error for data that does not decode.

## HoldingCouponDueRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Say the instrument had a coupon due on its date, how many days ago, with the expected coupon when there is one with Money, and say to record it with add_transaction.

#### Errors

- Return the wrapped error for data that does not decode.

## ReportStaleRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Say the latest report of the instrument is some days old with its value and date, and to update it with record_value; for none, say the instrument has no report and how long ago it was opened.

#### Errors

- Return the wrapped error for data that does not decode.

## TaxBandStepRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the instrument and the lot with its opening date, the step date and how far away it is (tomorrow, or in some days), the income tax rate and the transaction tax percent now and then, and the estimated tax now and then with the saving, saying the gain is held constant; every amount with Money.

#### Errors

- Return the wrapped error for data that does not decode.
