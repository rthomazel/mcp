# Constants

taskTimeout = 30 minutes.

# Types

## Job

1. prices domain.PriceStore
2. updates updatelog.Store
3. quotes domain.QuoteProvider, the source of the closes of listed instruments
4. quotas domain.QuotaProvider, the source of fund quotas
5. timezone \*Location, the zone of today's date
6. clock func() Time, the time source, which tests replace

The routine that loads the prices of the held marked instruments and keeps them current, without scheduling.

## wanted

1. instrument PricedInstrument
2. from Date, the first date to fetch
3. previous \*Price, the last price stored, which the first new quota is compared with

A fund to load.

# Functions

## NewJob(prices, updates, quotes, quotas, timezone) \*Job

Build a Job using the real clock.

## Task(job \*Job, at []ClockTime) Task

Schedule the job at the times of day, with the task timeout, named "prices".

## Job.Run(ctx) error

1. List the priced instruments and take today's date in the job's timezone.
2. For each one take the first date to fetch: the date of its first lot when it has no price, else the day after its newest price.
3. A listed instrument, one with a ticker, is refreshed on its own.
4. A fund is collected, and all of them are refreshed together after the listed ones.
5. Return the failures together; one instrument failing does not stop the others.

#### Errors

- **1.** return the wrapped error, before anything is loaded.
- **2, 3, 4.** failures are joined and returned after every instrument has been tried.

## Job.refreshListed(ctx, instrument, from, today) error

1. When the date is after today, log a completed update with no records and return.
2. Fetch the closes from the date to today and store them as prices of the instrument.
3. Log the update: provider "brapi", data type "prices", the ticker as its reason, the range, the records stored and the status.

A fetch or store that failed logs a failed update with the error message and returns the error. An empty answer is not a failure: the next run asks again from the same date.

## Job.refreshFunds(ctx, funds []wanted, today) error

1. A fund whose date is after today logs a completed update with no records.
2. Ask the quota provider once for every other fund, from the earliest of their dates to today.
3. For each fund keep the quotas of its own CNPJ and subclass from its own date, flag each quota equal to the one before it as carried forward, the last stored price standing before the first, store them and log the update with provider "cvm", the CNPJ and subclass as its reason.

A failed fetch logs a failed update for every fund asked; a failed store logs one for its fund. The errors are returned together.

## carried(fund, key, quotas) []Price

The prices of the fund's quotas from its own date, each flagged carried forward when its quota equals the previous one in value, "45.36" and "45.360" being equal.

## Job.today() Date

The date of the clock in the job's timezone, as a calendar date.
