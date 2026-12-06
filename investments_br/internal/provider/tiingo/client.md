# Constants

defaultBaseURL = "https://api.tiingo.com", providerName = "tiingo", requestTimeout = 30 seconds.
lookback = 10 days, how far before the date a request reaches, so a weekend or holiday finds the day before.
pairUSDBRL = "usdbrl" and pairEURUSD = "eurusd", the pairs Tiingo serves daily. It does not serve EUR/BRL.

# Types

## Client

1. httpClient \*HTTP client with the request timeout
2. baseURL string
3. apiKey string

Fetches foreign exchange rates from Tiingo. The API key travels only in the Authorization header and never appears in a URL, log or error.

# Functions

## NewClient(apiKey string, baseURL string) \*Client

Build a Client; an empty base URL means the public API.

## Client.Name() string

Return "tiingo".

## Client.FetchRate(ctx Context, currency string, date Date) (FXRate, error)

1. For USD, read the daily closes of USD/BRL from lookback days before date through date, and return the close of the latest day, with that day.
2. For EUR, read the closes of USD/BRL and of EUR/USD, take the latest day both have, and return their product, rounded as Amount.Text does, with that day.
3. Any other currency is refused.

#### Errors

- **1, 2.** return an error naming the pair for a request that fails, an answer other than 200, a body that does not parse, or no day in range; the URL and the key are never in it.
- **3.** return ErrInvalidInput.

The rate is BRL per one unit of the currency. The closes are kept as the text Tiingo sends, so no float touches them.

## Client.FetchRates(ctx Context, currency string, from, to Date) ([]FXRate, error)

1. For USD, read the daily closes of USD/BRL from the first day to the last, in one request, and return the close of each day, oldest first.
2. For EUR, read the closes of USD/BRL and of EUR/USD, and return for each day both have the product, rounded as Amount.Text does.
3. Any other currency is refused.

#### Errors

- **1, 2.** as FetchRate for a request that fails; a range with no day returns an empty list.
- **3.** return ErrInvalidInput.

## closes(ctx Context, pair string, date Date) (map[Time]Decimal, error)

The closes from lookback days before date through date: closesBetween with that range.

## closesBetween(ctx Context, pair string, from, to Date) (map[Time]Decimal, error)

Request /tiingo/fx/{pair}/prices with the start and end dates and a daily resample, and read each bar's day and close.

## latest(a, b map[Time]Decimal) (Time, bool)

The newest day of a that is also in b when b is given.
