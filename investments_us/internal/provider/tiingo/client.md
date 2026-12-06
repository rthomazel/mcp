# Constants

defaultBaseURL = "https://api.tiingo.com"
providerName = "tiingo"
earliestDate = "1900-01-01", the start date sent for a full history, since the endpoint returns only the latest row when no start date is given.
requestTimeout = 60 seconds, a full history is about 1 MB.
maxErrorBodyBytes = 200, the most of a response body that is included in an error.
priceColumns = "date,open,high,low,close,adjClose,volume".
cryptoPath = "/tiingo/crypto/prices", the crypto daily bars endpoint, which answers only in JSON.
cryptoEarliestDate = "2010-01-01", the start date sent for a full crypto history; the endpoint returns nothing for a start as early as 1900.
cryptoFrequency = "1day", the resample frequency, which gives one bar per UTC day.
cryptoWindowDays = 4000, the longest span requested at once; the endpoint cuts a response off silently at 5000 days from the start date.

# Types

## Client

1. httpClient *http.Client
2. baseURL string
3. apiKey string
4. clock func() time.Time, time.Now outside tests, which decides the current UTC day

Implements domain.PriceProvider, with a compile-time assertion. The API key travels only in the Authorization header and never appears in a URL, log or error.

# Functions

## NewClient(apiKey string, baseURL string) *Client

Build a Client with an HTTP client using requestTimeout. An empty baseURL means defaultBaseURL; tests point it at a local server.

## Client.Name() string

Return providerName.

## Client.FetchPrices(ctx Context, instrument domain.Instrument, from *domain.Date) ([]domain.PriceBar, error)

1. if the instrument type is domain.InstrumentCrypto, return fetchCrypto for its symbol.
2. Otherwise return fetchEquity for its symbol.

The two sources differ in endpoint, format and symbol convention, so each has its own function; they share get and checkResponse.

## Client.fetchEquity(ctx Context, symbol string, from *domain.Date) ([]domain.PriceBar, error)

1. Convert the symbol to Tiingo's format by replacing periods with dashes.
2. Build GET {baseURL}/tiingo/daily/{symbol}/prices with the symbol path-escaped, startDate set to from or earliestDate, format csv and columns priceColumns.
3. Fetch the body with get.
4. Parse the body with parseBars.
5. Return the bars.

#### Errors

- **3.** return get's error.

---

- **4.** if parsing fails, return the wrapped error.

CSV is requested because it carries exact decimal text, so no float64 is involved, and it is far smaller than JSON.
For CSV the provider reports an unknown ticker as HTTP 200 with an error line in the body, not as 404; checkResponse handles it and also covers the other endpoints.
Exceeding the rate limit is not described in the provider documentation. Treating 429 as the signal is an assumption to confirm the first time it happens.
The provider has no exchange parameter, so the instrument's exchange is not used. Mutual funds return a price a day later than exchange-traded securities; the client does not special-case them.

## Client.fetchCrypto(ctx Context, symbol string, from *domain.Date) ([]domain.PriceBar, error)

1. Lower-case the symbol, which is the USD pair such as BTCUSD, for Tiingo's ticker.
2. Take the start from from or cryptoEarliestDate and today as the current UTC date from clock.
3. For each window of at most cryptoWindowDays days from the start, until a window ends on or after today:
   1. Build GET {baseURL}{cryptoPath} with tickers set to the ticker, startDate and endDate set to the window and resampleFreq set to cryptoFrequency.
   2. Fetch the body with get.
   3. Parse the body with parseCryptoBars and today, and append the bars.
4. if there are no bars and from is nil, return domain.ErrSymbolNotFound naming the symbol.
5. Return the bars.

#### Errors

- **3.2.** return get's error.

---

- **3.3.** if parsing fails, return the wrapped error.

---

- **4.** a full history of a covered pair is never empty, so an empty one is how the endpoint reports an unknown pair: it answers HTTP 200 with an empty array and no error.

The windows keep every response inside the cap, which would otherwise cut a long history short with no error; a full history takes two requests. A later window never overlaps the previous one, and a window before the pair existed is simply empty. An empty result with a from date is not an error: it means no completed day since from. The endpoint gives no exchange or currency choice; the pair fixes the currency, and the server accepts USD pairs only.

## Client.get(ctx Context, endpoint string, symbol string) ([]byte, error)

1. Build the request, setting the headers Authorization: Token {apiKey} and Content-Type: application/json.
2. Send it.
3. Read the response body.
4. Check the response with checkResponse.
5. Return the body.

#### Errors

- **1.** if building fails, return the wrapped error.

---

- **2.** if the request fails, return the wrapped error without the URL.

---

- **3.** if reading fails, return the wrapped error.

---

- **4.** return checkResponse's error.

The API key travels only in the header and never appears in an error.

## checkResponse(status int, body []byte, symbol string) error

1. if the status is 429, return domain.ErrRateLimited.
2. if the status is 404, return domain.ErrSymbolNotFound naming the symbol.
3. if the status is otherwise not 200, return an error with the status and the body truncated to maxErrorBodyBytes.
4. if the body starts with "Error:", return domain.ErrSymbolNotFound naming the symbol when the message says not found, otherwise an error with the message.
5. Return nil.

## parseBars(body []byte) ([]domain.PriceBar, error)

1. Read the header row and map column names to positions, requiring every name in priceColumns.
2. For each record, parse the date as YYYY-MM-DD, the prices with domain.ParseDecimal and the volume as an integer, then validate the bar with PriceBar.Validate.
3. Check the dates are strictly ascending.
4. Return the bars; a header-only body returns an empty slice.

#### Errors

- **1.** if the body is empty or a required column is missing, return an error naming it.

---

- **2.** if any record fails, return an error naming its line; no bars are returned.

---

- **3.** if a date is not after the previous one, return an error naming it.

The whole fetch fails on one bad row, never partially, so a gap or a zeroed price is never stored silently. Volume is read as an integer; adjusted volume and the other adjusted prices are not requested.

## parseCryptoBars(body []byte, today domain.Date) ([]domain.PriceBar, error)

1. Decode the JSON array keeping every number as its text, so no float64 is involved.
2. Take the price data of the first ticker; an empty array or a ticker without data returns an empty slice.
3. For each record, parse the date from the timestamp as a UTC date and skip it when it is not before today, since that day is still open.
4. Build the bar from open, high, low and close, with the close as the adjusted close and zero volume, parse each price with domain.ParseDecimal, and validate it with PriceBar.Validate.
5. Check the dates are strictly ascending.
6. Return the bars.

#### Errors

- **1.** if the body is not the expected JSON, return an error.

---

- **3.** if a timestamp does not parse, return an error naming its position.

---

- **4.** if any record fails, return an error naming its position; no bars are returned.

---

- **5.** if a date is not after the previous one, return an error naming it.

Dropping the open day means a stored crypto day is always final, so a fetch never keeps a partial figure. The quote volume fields are ignored: volume is fractional there and valuation never uses it.
Numbers for Bitcoin and Ethereum never arrive in exponent form, and domain.ParseDecimal rejects that form, so a coin with a tiny price would fail the whole fetch loudly rather than store a wrong value; only major coins are supported, so no normalization is added. A just-closed day can still be revised for a short while after UTC midnight; the refresh already re-fetches the latest stored day.
