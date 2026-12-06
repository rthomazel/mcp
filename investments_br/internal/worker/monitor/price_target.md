# Types

## FX

Gives the foreign currency rate of a date, nil when there is none; implemented by the fx source.

## PriceTarget

1. store MonitorStore
2. instruments InstrumentStore
3. events EventStore
4. fx FX

Watches instrument price ranges reaching target prices. Specified in spc/monitors/price-target.spec.md.

# Functions

## NewPriceTarget(store MonitorStore, instruments InstrumentStore, events EventStore, fx FX) \*PriceTarget

Build the monitor.

## PriceTarget.Name() string

The event type without its prefix: price.target.

## PriceTarget.ValidateParams(params Params) error

Require `targets`, a non-empty list of mappings each with an instrument id, a positive price as text and an optional note; the same instrument and price twice is refused, and so is any other key.

## PriceTarget.Run(ctx Context, params Params) error

For each target:

1. Read the instrument; if it is not registered, log a warning and go on.
2. Read its range on the latest price date.
3. If there is no price or the target is outside the range, go on.
4. Record a price target event with the instrument, range and note and the rate of the price date, and as subject the instrument id, an at sign and the normalized price.

#### Errors

- Return the failures of every target joined, each naming the instrument and price; one target's failure does not stop the others.

An event exists once for an instrument and price however long the price stays in range.
