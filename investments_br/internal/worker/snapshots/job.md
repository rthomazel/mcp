# Constants

taskTimeout = 30 minutes.

reasonDaily = "daily" and reasonRebuild = "rebuild", the reasons of the updates the job logs.

# Types

## Job

1. valuations domain.ValuationStore
2. snapshots domain.SnapshotStore
3. updates updatelog.Store
4. lookback int, the calendar days before the newest snapshot each run values again
5. timezone \*Location, the zone of today's date
6. clock func() Time, the time source, which tests replace

The routine that values the holdings on each business day and saves the snapshots, without scheduling.

# Functions

## NewJob(valuations, snapshots, updates, lookbackDays, timezone) \*Job

Build a Job using the real clock.

## Task(job \*Job, at []ClockTime) Task

Schedule the job at the times of day, with the task timeout, named "snapshots".

## Job.Run(ctx) error

1. Read the date of the first lot; with none, return without saving or logging.
2. Start there, or at the lookback before the newest snapshot when that is later.
3. Save every business day from the start to today, as save describes, with the reason "daily".

#### Errors

- **1, 2.** return the wrapped error.

## Job.Rebuild(ctx, from, to Date) error

Save every business day from the first date to the last, inclusive, with the reason "rebuild".

#### Errors

- ErrInvalidInput, for a reversed range or one with no business day.

## Job.save(ctx, from, to, reason) error

1. For each business day of the range value every holding and save the snapshots, adding the rows changed.
2. Count the holdings whose valuation has reasons it cannot be trusted; any makes the update incomplete, with the count and the first day in its message.
3. Log the update: no provider, data type "snapshots", the reason, the range, the rows changed and the status.

A valuation or save that failed logs a failed update with the error, including the days saved before, and returns the error.

## Job.today() Date

The date of the clock in the job's timezone, as a calendar date.

## businessDays(from, to Date) []Date

The business days of the range, inclusive, ascending.
