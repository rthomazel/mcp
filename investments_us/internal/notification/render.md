# Interfaces

## Renderer

Alias of Renderer in pkg/notify; see its model. A renderer may read current system state, and writes no markup, so no handler is written for one service's formatting. Renderers are registered per event type and format; defaultFormat, plain, is the only format today. Every date in a message is written with notify.ShortDate, yy-mm-dd, and the messages are kept short.

# Types

## SnapshotIncompleteRenderer

1. updates domain.UpdateStore

## PortfolioDrawdownRenderer

No fields.

## PortfolioATHRenderer

No fields.

## PortfolioRecoveryRenderer

No fields.

## InstrumentRecoveryRenderer

No fields.

## PortfolioMovementRenderer

No fields.

## AllocationDriftRenderer

No fields.

## PriceVolatilityRenderer

No fields.

## PriceTargetRenderer

No fields.

## InstrumentDrawdownRenderer

No fields.

## InstrumentATHRenderer

No fields.

## NotificationFailedRenderer

No fields.

# Functions

## NewRenderers(updates domain.UpdateStore) map[string]map[string]Renderer

Return the renderer for domain.Events.SnapshotIncomplete, domain.Events.PortfolioDrawdown, domain.Events.PortfolioRecovery, domain.Events.InstrumentRecovery, domain.Events.PortfolioATH, domain.Events.PortfolioMovement, domain.Events.AllocationDrift, domain.Events.PriceVolatility and domain.Events.NotificationFailed under defaultFormat.

## SnapshotIncompleteRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as SnapshotIncompleteData.
2. List the incomplete snapshot runs through store.Updates.List.
3. Pick the newest whose date range is the event's date.
4. if one exists, return a message naming the date and the run's error message, which names the instruments and their issues.
5. Otherwise return a message naming the date and saying that no run was recorded for it.

#### Errors

- **1.** if decoding fails, return the wrapped error.

---

- **2.** if listing fails, return the wrapped error.

Only symbols, dates and counts reach the message. The no-run wording covers a price refresh job that never ran.

## PortfolioDrawdownRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as PortfolioDrawdownData.
2. Round the drawdown to one decimal place with its sign with signedPercent, and the two securities values to the whole dollar with wholeDollars.
3. Return notify.Drawdown text: the securities value with its date as notify.ShortDate (`yy-mm-dd`), the drawdown from the high with its date, and the level with the date the stay at it began, for example `Securities worth $92800 26-11-20, -7.2% drawdown from $100000 26-11-01. Below -6% since 26-11-18.`, then on its own line that this value change is affected by sales and withdrawals.

#### Errors

- **1.** if decoding fails, return the wrapped error.

---

- **2.** if the drawdown is not a decimal number, return an error naming it.

The message is built from the payload alone. Only the message is rounded; the payload keeps the exact figure, which stays equal to the value history's.

## NotificationFailedRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as NotificationFailedData.
2. Return a message naming the failed event's type, when it was recorded and the number of failed attempts, and saying that its delivery was given up on.

#### Errors

- **1.** if decoding fails, return the wrapped error.

It never repeats the failed event's payload.

## PortfolioATHRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as PortfolioATHData.
2. Round the increase percent with signedPercent and the increase with signedDollars.
3. Return notify.NewHigh text: the new value with its date as notify.ShortDate, the dollar and percent increase over the previous high with its value and date, and the date of the last announced high when there is one, then on its own line that this value change is affected by sales and withdrawals.

#### Errors

- **1.** if decoding fails, return the wrapped error.

---

- **2.** if the percent is not a decimal number, return an error naming it.

## PortfolioMovementRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as PortfolioMovementData.
2. Round the market percent with roundedPercent.
3. Write the dollar amounts and the gainers and losers by symbol with signed dollars.
4. Return notify.Movement.Text of them with the label Securities and, as its note, that this value change is affected by sales and withdrawals, for example `Portfolio fell 3.4% over 1d.`, then the securities values and the split into market and trades, then the largest gains and losses.

#### Errors

- **1.** if decoding fails, return the wrapped error.

---

- **2.** if the percent is not a decimal number, return an error naming it.

## AllocationDriftRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as AllocationDriftData.
2. Take the bound that was crossed, the maximum for above and the minimum for below.
3. Round the allocation and the bound with percentsAgainst, and each member's share with roundedPercent.
4. Return a short message naming the group, the allocation, the side and the bound crossed with the bound, the start of the stay as notify.ShortDate and the members with their shares when there are any, and saying that trades also move the allocation.

#### Errors

- **1.** if decoding fails, return the wrapped error.

---

- **2.** if the bound that applies is missing, return an error saying so.

---

- **3.** if a percent is not a decimal number, return an error naming it.

## PriceVolatilityRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as PriceVolatilityData.
2. Round the move and the volatility with roundedPercent and the variation, unsigned, with notify.StdDevs to two decimal places.
3. Return a short message naming the instrument, the signed move, the window, the variation in standard deviations (σ), and the usual move with the look-back, for example `QQQ -4.3% over 5d, 2.45σ. Usual move +1.8%, 3mo.`

#### Errors

- **1.** if decoding fails, return the wrapped error.

---

- **2.** if a figure is not a decimal number, return an error naming it.

## PriceTargetRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as PriceTargetData.
2. Round the target and the close to cents with dollars.
3. Build a message naming the instrument, the target and the day's close, for example `QQQ hit target $232.00, close: $234.50.`
4. When the note is not empty, add a last line, Note: and the note.
5. Return the message.

#### Errors

- **1.** if decoding fails, return the wrapped error.

---

- **2.** if an amount is not a decimal number, return an error naming it.

## InstrumentDrawdownRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as InstrumentDrawdownData.
2. Round the drawdown with signedPercent and the two closes to cents with dollars.
3. Return notify.Drawdown text: the instrument, its close with its date as notify.ShortDate (`yy-mm-dd`), the drawdown from the high with its date, and the level with the date the stay at it began, for example `SOXX closed at $135.55 26-12-07, -37.9% drawdown from $218.19 26-06-22. Below -36% since 26-11-02.`

#### Errors

- **1.** if decoding fails, return the wrapped error.

---

- **2.** if a figure is not a decimal number, return an error naming it.

## InstrumentATHRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as InstrumentATHData.
2. Round the increase with signedPercent and the two closes to cents with dollars.
3. Return notify.NewHigh text: the instrument, the new adjusted close with its date as notify.ShortDate, the rounded percent above the previous high with its close and date, and the date of the last announced high when there is one, for example `SOXX closed at all-time high $230.10 26-12-07, +5.4% over $218.19 26-06-22.`

#### Errors

- **1.** if decoding fails, return the wrapped error.

---

- **2.** if a figure is not a decimal number, return an error naming it.

## percentsAgainst(allocation Decimal, bound Decimal) (allocationText string, boundText string, err error)

Round both to one decimal with roundedPercent; when the two texts are equal, which would make a group outside its band read as exactly at the bound, round both to two decimals instead.

## roundedDollars(amount Decimal) (string, error)

Round to cents, halves away from zero, with math/big, and never return a negative zero: an amount that rounds to zero is 0.00.

## roundedWholeDollars(amount Decimal) (string, error)

The same rounding to the dollar: 96499.5 is 96500, and an amount that rounds to zero is 0.

## wholeDollars(amounts ...Decimal) ([]string, error)

Round each amount with roundedWholeDollars, in order, naming the failure. Used by the portfolio drawdown message, whose figures are large.

## dollars(amounts ...Decimal) ([]string, error)

Round each amount with roundedDollars, in order, naming the failure.

## roundedPercent(percent Decimal) (string, error)

Round to one decimal place, halves away from zero, with math/big so no float is involved, and keep the sign. Shared by the renderers that show a percent.

## signedPercent(percent Decimal) (string, error)

Return roundedPercent with its sign, a plus when it has none, and a percent sign, for example `-7.2%`. Used by the drawdown and all-time high messages.

## signedDollars(amount Decimal) (string, error)

Round the amount to cents, then write it with its sign before the dollar sign: +$34.00, -$50.00. Zero is written +$0.00.

## contributorList(contributors []domain.Contributor) (string, error)

Join each symbol and its signed dollars with commas.

Every percent is rounded to one decimal and every dollar amount to cents in the renderer, except the portfolio drawdown message, whose figures are large and are rounded to the dollar, never earlier: events keep the exact figures from the database, and a message never shows more digits than a reader can use. A renderer for a new event type uses roundedPercent and roundedDollars for each number it prints.

## PortfolioRecoveryRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as PortfolioRecoveryData.
2. Return notify.Recovery text: the securities value it recovered to, the distance below the high without its sign, or at high when the drawdown is zero, the high with its date, and the low with its date, for example `Securities recovered to $96000, 4.0% below high $100000 26-10-21. -11.2% low on 26-11-10.`, then on its own line that this value change is affected by sales and withdrawals.

## InstrumentRecoveryRenderer.RenderPlainText(ctx Context, event domain.Event) (string, error)

1. Decode the event data as InstrumentRecoveryData.
2. Return notify.Recovery text as for the portfolio, with the instrument and its close, for example `SOXX recovered to $190.00, 4.9% below high $200.00 26-06-22. -11.2% low on 26-11-20.`
