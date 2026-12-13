# Constants

minSavingKey = "min_saving". The days default to 7 and the least saving to 0.

# Types

## TaxBandStep

1. valuations ValuationStore
2. instruments InstrumentStore
3. rules TaxRules
4. events EventStore
5. fx FX
6. today Today

Watches lots close to a lower tax rate. Specified in spc/monitors/tax-band-step.spec.md.

# Functions

## NewTaxBandStep(valuations, instruments, rules, events, fx, today) \*TaxBandStep

Build the monitor over the rules the valuation works the tax out with.

## TaxBandStep.Name() string

The event type without its prefix: tax.band_step.

## TaxBandStep.ValidateParams(params Params) error

Accept `days`, a whole number from 1, `min_saving`, a decimal that is not negative, and `held_instruments` and `instruments`, a non-empty list of distinct ids; the held ones by default. Any other key is refused.

## TaxBandStep.Run(ctx Context, params Params) error

Value the holdings today, then for each selected holding that is held, has its net worked out, has lots and a rule in the rules by its tax category:

1. For each lot with a gain, take the next step of its rule; skip the lot when there is none or it is more than `days` away.
2. Work out the estimated tax of the lot's gain held constant today and on the step date, from the rules, and the saving between them; skip the lot when the saving is not positive or is under `min_saving`.
3. Record a tax band step event with the figures and the rate of today, and as subject the lot id and the step date, joined by an at sign.

#### Errors

- Return the failures of every holding and lot joined.

A lot with no gain owes nothing, so it has nothing to save and is skipped even when `min_saving` is zero.
