# Types

## ReportStale

1. valuations ValuationStore
2. instruments InstrumentStore
3. ledger LedgerStore
4. events EventStore
5. fx FX
6. today Today

Watches manual holdings whose latest report is old. Specified in spc/monitors/report-stale.spec.md.

# Functions

## NewReportStale(valuations ValuationStore, instruments InstrumentStore, ledger LedgerStore, events EventStore, fx FX, today Today) \*ReportStale

Build the monitor.

## ReportStale.Name() string

The event type without its prefix: report.stale.

## ReportStale.ValidateParams(params Params) error

Accept `days`, a positive whole number (default 10), `interval` (default 7d) and `held_instruments` and `instruments` (default the held ones); refuse any other key.

## ReportStale.Run(ctx Context, params Params) error

For each selected holding valued by the manual method:

1. Age is the days since the valuation's value date, its latest report; a holding with no report has the age of its first lot, and none if it has no lot. A report of a holding not held is not judged.
2. Skip it if the age is under the days, or the last event of the holding is less than the interval before today.
3. Record a report stale event with the report date and value (none when there is no report), the age and the rate of today, and as subject the instrument id, an at sign and today.

#### Errors

- Return the failures joined, each naming the instrument.
