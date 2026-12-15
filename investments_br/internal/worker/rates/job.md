# Constants

calendarYearsAhead = 2, how many years past the current one the business calendar is kept.

taskTimeout = 4 hours, enough for every index to wait out the longest retries of the provider, an hour each.

# Types

## Job

1. rates domain.RateStore
2. updates updatelog.Store
3. provider domain.RateProvider
4. historyStart Date, the first date loaded when an index has no rate yet
5. timezone \*Location, the zone of today's date
6. clock func() Time, the time source, which tests replace

The routine that loads the rate history and keeps it current, without scheduling.

# Functions

## NewJob(rates, updates, provider, historyStart, timezone) \*Job

Build a Job using the real clock.

## Task(job \*Job, at []ClockTime) Task

Schedule the job at the times of day, with the task timeout, named "rates".

## Job.Run(ctx) error

1. Take today's date in the job's timezone.
2. Ensure the business calendar from the history start to two years past today.
3. For each index (CDI, SELIC, IPCA) refresh it. An index that fails is logged and does not stop the others.
4. Return the failures together.

#### Errors

- **2.** return the wrapped error, before any index runs.
- **3.** failures are joined and returned after every index has been tried.

## Job.refresh(ctx, index, today) error

1. Take the first date to fetch: the history start when the index has no rate, else the day after the newest stored one (the month after, for IPCA).
2. When that date is after today, log a completed update with no records and return.
3. Fetch the rates from that date to today and store them.
4. Compare the stored rates from that date to the newest with the calendar; any missing rate or any rate on a holiday makes the update incomplete, with the counts and the first date in its message.
5. Log the update: provider "bcb", data type "rates", the index as its reason, the range, the records stored and the status.

The update of a fetch or store that failed has the failed status and the error message, and the error is returned.

A range after the last published rate returns nothing from the provider and is not a failure: the next run asks again from the same date.

## Job.today() Date

The date of the clock in the job's timezone, as a calendar date.
