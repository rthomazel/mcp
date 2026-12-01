# Constants

zone = "America/Sao_Paulo", where the exchange's days are counted: a row's date is midnight there.

The ranges the API accepts for the history, with the days each reaches back: 5d, 1mo, 3mo, 6mo, 1y, 2y, 5y, 10y, and max beyond them.

# Types

## Client

1. http \*http.Client, with a 60 second timeout
2. baseURL string, brapi's address unless a test sets another
3. token string, sent as a bearer token when not empty
4. location \*Location, São Paulo
5. clock func() Time, which tests replace

Implements domain.QuoteProvider.

# Functions

## NewClient(baseURL, token string) (\*Client, error)

Build a client for the API at baseURL, https://brapi.dev when empty, sending token as a bearer token when it is not empty.

#### Errors

- return the wrapped error when the São Paulo zone does not load.

## Client.Name() string

Return "brapi".

## Client.FetchPrices(ctx, ticker string, from, to Date) ([]PricePoint, error)

1. Pick the shortest range that reaches back from today to the first date; `fromDate` and `toDate` are ignored by the API.
2. Request `/api/quote/{ticker}` with a one day interval and that range, with the bearer token when there is one.
3. For each day of the history that has a close and whose date, taken in the São Paulo zone, is in the range, give a price point: the close as the text the API wrote, the high and low when present, the volume when present. The close is the unadjusted one.
4. Return the points in the order sent, ascending.

#### Errors

- **2.** wrap a request failure; a status other than 200 returns an error with the status and the start of the body, so a range the key does not allow is an error and not a short history.
- **3.** an answer with no result, or a close that is not a number or a volume that is not an integer, returns an error.

## Client.rangeFor(from Date) string

The first range of the list whose days reach the age of the date in days, "max" when none does.
