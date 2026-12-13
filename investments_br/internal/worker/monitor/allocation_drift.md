# Constants

The setting names: groups, name, classes, tax_categories, instruments, min_pct, max_pct. maxPercentBand = "100".

# Types

## AllocationDrift

1. store MonitorStore
2. events EventStore
3. fx FX

Watches groups of holdings leaving their allocation band. Specified in spc/monitors/allocation-drift.spec.md.

# Functions

## NewAllocationDrift(store MonitorStore, events EventStore, fx FX) \*AllocationDrift

Build the monitor.

## AllocationDrift.Name() string

The event type without its prefix: allocation.drift.

## AllocationDrift.ValidateParams(params Params) error

Require `groups`, a non-empty list of groups with a unique name, at least one of classes (known classes), tax categories and instrument ids (the word `held` is refused), and a minimum, a maximum or both from 0 to 100 with the minimum not above the maximum. An instrument id may be in one group only. Any other key is refused.

## AllocationDrift.Run(ctx Context, params Params) error

1. Read the drift of the groups.
2. If there are no assets to judge, log and return.
3. Log a warning for every name that matches no registered asset.
4. For each group outside its band, record an allocation drift event with the group, side, allocation, bounds and members and the rate of the date, and as subject the group name, the side and the start of the stay, joined by at signs.
5. Log how many groups were judged and recorded.

#### Errors

- **1.** return the wrapped error, which names a holding in two groups.
- **4.** return the wrapped error for encoding or recording.
