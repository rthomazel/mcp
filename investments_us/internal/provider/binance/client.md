# Constants

candlesPerRequest = 1000, the most candles the endpoint returns at once.

earliestDate = 2017-01-01, where a whole history starts; Binance lists nothing older.

Daily candles come from the public klines endpoint, which needs no key. The quote suffix of a crypto symbol, USD, is traded as USDT on Binance and USDT stands for USD.

# Types

## Client

1. httpClient \*http.Client, with a 30 second timeout
2. baseURL string, Binance's public address unless a test sets another
3. clock func() Time, decides the current UTC day, a test sets it

Implements domain.PriceProvider.

# Functions

## NewClient(baseURL string) \*Client

Build a client for the API at baseURL, https://api.binance.com when empty.

## Client.Name() string

Return "binance".

## Client.FetchPrices(ctx Context, instrument domain.Instrument, from \*Date) ([]PriceBar, error)

1. Map the instrument to its pair: a crypto symbol ending in USD, BNBUSD, is the pair of the same coin against USDT, BNBUSDT.
2. Start at from, or at earliestDate when from is nil.
3. Request daily candles from the start, candlesPerRequest at a time, until a response is not full or the open day is reached.
4. Read each candle: open time as the UTC day, the open, high, low and close as the text Binance wrote. The adjusted close equals the close and volume is zero, as for Tiingo's crypto.
5. Skip the day that is not over, so a stored day is final.
6. Validate each bar and require strictly ascending dates.
7. Return the bars, oldest first.

#### Errors

- **1.** domain.ErrSymbolNotFound for an instrument that is not crypto or whose symbol does not end in USD after a coin name.
- **3.** domain.ErrSymbolNotFound when Binance answers status 400 with code -1121, an unlisted pair; domain.ErrRateLimited for status 429 and 418; any other status is an error naming the status and the start of the body. A whole history that comes back empty is domain.ErrSymbolNotFound, a range from a date that comes back empty is no error.
- **4, 6.** one bad row fails the fetch, naming its position.

The transport errors drop the URL and keep the cause.
