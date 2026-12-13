# Constants

DefaultFormat = "plain", the only format of a notification.

# Types

## SnapshotIncompleteRenderer

1. updates updatelog.Store

## DataRunFailedRenderer and NotificationFailedRenderer

No fields.

Turn an event into plain text from the event alone, which is what notify.Renderer requires. Each monitor's renderer is tested with unrounded input, and shows what it prints rounded; events keep the exact figures. Every date in a message is written with notify.ShortDate, yy-mm-dd, every amount is BRL alone, and the messages are kept short.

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

Name the instrument, the target and the close of the day, and the note on its own line when there is one, for example `BOVA11 hit target R$ 125,50, close: R$ 125,00.`

#### Errors

- Return the wrapped error for data that does not decode.

## NotificationFailedRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the failed event's type, its recorded time and the attempts, never its payload.

#### Errors

- Return the wrapped error for data that does not decode.

## PriceVolatilityRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the instrument, the move over the window, the variation in standard deviations (σ) to two decimal places, the usual move with the look-back, and the close, for example `BOVA11 +2.4% over 1d, 2.40σ. Usual move +1.0%, 3mo. Close: R$ 125,00.`

#### Errors

- Return the wrapped error for data that does not decode.

## InstrumentDrawdownRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the instrument, its close with its date, the drawdown from the all-time high with the high's date, and the level with the date the stay at it began, for example `Fund closed at R$ 1,91 26-12-07, -7.0% drawdown from R$ 2,06 26-10-09. Below -4% since 26-10-26.` Dates are `yy-mm-dd` through notify.ShortDate and prices are BRL alone, without the foreign currency.

#### Errors

- Return the wrapped error for data that does not decode.

## InstrumentATHRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Return notify.NewHigh text: name the instrument, the new high with its date and its increase over the previous high with its date, and the date of the last high announced when there is one. Dates are `yy-mm-dd` and prices are BRL alone.

#### Errors

- Return the wrapped error for data that does not decode.

## PortfolioDrawdownRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Return notify.Drawdown text: name the value of the assets and its distance from the all-time high with the high's date, the level with the date the stay at it began, and on its own line that the series includes deposits, redemptions and accrual and not only the market. Dates are `yy-mm-dd` and amounts are BRL alone.

#### Errors

- Return the wrapped error for data that does not decode.

## PortfolioATHRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Return notify.NewHigh text: name the new high of the assets and its increase over the previous high, in BRL with SignedBRL and in percent, with its date, the date of the last high announced when there is one, and on its own line that the series includes deposits, redemptions and accrual and not only the market. An event recorded before the increase was carried has no amount, and the message gives the percent alone. Dates are `yy-mm-dd` and amounts are BRL alone.

#### Errors

- Return the wrapped error for data that does not decode.

## PortfolioMovementRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Return notify.Movement.Text with the label Assets, the unsigned market percent, the window, the values before and after with how much was prices and how much trades, and the largest gains and losses by instrument name; every amount with BRL, for example `Portfolio rose 2.5% over 1d.`

#### Errors

- Return the wrapped error for data that does not decode.

## AllocationDriftRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the group, the allocation, the side and the bound that was crossed, with percents to one decimal (two when the allocation and the bound would read equal), the start of the stay, the members with their allocation and value, and say that trades and accrual also move the allocation.

#### Errors

- Return the wrapped error for data that does not decode.

## InstrumentPerformanceRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Say the instrument outperformed or underperformed over the window with its return, then the benchmark's return, the spread in points to one decimal with its sign, the latest price in BRL, and that the returns exclude payouts, for example `Guepardo underperformed over 30d: -2.2%. CDI +1.1%. Spread -3.3. Last: R$ 56,45. Excludes payouts.` Neither the dates nor the threshold are shown.

#### Errors

- Return the wrapped error for data that does not decode.

## HoldingMaturityRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Say the instrument matures on its date, today, tomorrow, in some days, or some days ago while still held, with the gross value and the estimated net value when worked out, with BRL.

#### Errors

- Return the wrapped error for data that does not decode.

## HoldingCouponDueRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Say the instrument had a coupon due on its date, how many days ago, with the expected coupon when there is one with BRL, and say to record it with add_transaction.

#### Errors

- Return the wrapped error for data that does not decode.

## ReportStaleRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Say the latest report of the instrument is some days old with its value and date, and to update it with record_value; for none, say the instrument has no report and how long ago it was opened.

#### Errors

- Return the wrapped error for data that does not decode.

## TaxBandStepRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Name the instrument and the lot with its opening date, the step date and how far away it is (tomorrow, or in some days) on a first line, and on a second the income tax rate and the IOF percent now and then, and the estimated tax now and then with the saving.

#### Errors

- Return the wrapped error for data that does not decode.

## InstrumentRecoveryRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Return notify.Recovery text: the instrument and its close it recovered to, the distance below the high without its sign, or at high when the drawdown is zero, the high with its date, and the low with its date, for example `Fund recovered to R$ 1,98, 3.9% below high R$ 2,06 26-10-09. -7.0% low on 26-10-26.` Dates are `yy-mm-dd` and prices BRL alone.

## PortfolioRecoveryRenderer.RenderPlainText(ctx Context, event Event) (string, error)

Return notify.Recovery text for the value of the assets as PortfolioDrawdownRenderer does, for example `Assets recovered to R$ 960.000,00, 4.0% below high R$ 1.000.000,00 26-11-01. -11.2% low on 26-11-20.`, and on its own line that the series includes deposits, redemptions and accrual and not only the market. Both renderers are registered for their event types with the others.
