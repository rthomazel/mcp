# Constants

windowYears = 10, the longest range one request may ask for.

The series codes of the Central Bank's open time series, one per index: CDI 12 (percent per business day), SELIC 11 (percent per business day) and IPCA 433 (percent of the month, dated its first day).

# Types

## Client

1. http \*http.Client, with a 30 second timeout
2. baseURL string, the Central Bank's address unless a test sets another

Implements domain.RateProvider.

# Functions

## NewClient(baseURL string) \*Client

Build a client for the API at baseURL, https://api.bcb.gov.br when empty.

## Client.Name() string

Return "bcb".

## Client.FetchRates(ctx, index string, from, to Date) ([]Rate, error)

1. Look up the series of the index.
2. Split the range into windows of at most ten years, the longest range the API accepts.
3. For each window request the series as JSON, with the dates written day/month/year.
4. Decode each row of date and value, parse the date, and validate the value as a decimal number kept as the API wrote it.
5. Return the rates of all windows in order.

A 404 answer is a range with no published value and returns no rates; this was seen live for the days after the last published CDI. Any other status other than 200 is an error naming the status and the start of the body.

#### Errors

- **1.** ErrInvalidInput for an index without a series.
- **3, 4.** wrap the transport, status, decoding and parsing errors naming the index.
