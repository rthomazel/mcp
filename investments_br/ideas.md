# Ideas

Things considered and left for later. Not specified, not scheduled.

## Manual split handling

Prices are unadjusted, so a stock split or reverse split looks like a price move. The market monitors (`price.target`, `price.volatility`, `instrument.drawdown`, `instrument.ath`, `instrument.performance`, `portfolio.movement`) can fire on it, and drawdown and high history across the split is wrong.

A tool to record a split by hand: the instrument, the date and the ratio. It would adjust what depends on unadjusted prices, either by storing the split and adjusting prices when read, or by rewriting the stored prices before the date. Open points:

- Whether units in the ledger change too, or only the price series. Marked holdings are valued as units times price, so both sides have to agree across the split.
- Whether monitors read adjusted prices, so an event's figures match the tool output.
- Whether events already recorded around the split are removed or left.

## Other open points

- Renaming the `as_of` column of the database.
- A `get_value_history` tool.
- Moving the Tiingo client to the shared `pkg` module.
- `tax.band-step`, specified in `spc/monitors/tax-band-step.spec.md` but not implemented.
- `portfolio.drawdown` and `portfolio.ath`, specified but not implemented.
