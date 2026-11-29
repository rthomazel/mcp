---
id: 2026-11-29-brapi-integration
type: documentation
summary: How the Brazil portfolio uses the brapi.dev API: the integration prompt, chosen operations, observed behavior and open points.
author: Thom
created: 2026-11-29
agents: claude
---

# brapi.dev integration notes

Documentation, not a specification. It records how brapi is to be integrated and what was
observed from the API on 2026-11-29. The intent lives in the Brazil portfolio spec
(2026-11-29-brazil-portfolio).

## Integration guidelines

Distilled from brapi's suggested integration prompt.

Before coding:

- Read the API's llms.txt and OpenAPI file; the field dictionary is at /api/v2/dictionary.
- Settle which data is needed first (quote, history, dividends, balance sheets, funds,
  currency or macro), and ask if it is unclear.
- Pick one specific /api/v2 operation and batch tickers with the symbols parameter.

Implementing:

- The key comes from the BRAPI_API_KEY environment variable, never from code, a frontend or
  the repository, and travels in a bearer Authorization header.
- Handle 401, 404, 429 (honoring Retry-After) and null fields.
- Follow the project's existing HTTP client patterns.
- Verify with PETR4 and VALE3 and show the response.

## Data needed

Daily quote and daily price history for listed securities, today a single ETF. Other brapi
data (funds, Treasury, currency, macro) is out of scope for the first integration.

## Operations chosen

Both take a comma separated `symbols` parameter, so several tickers go in one call
(the maximum per call depends on the plan; one on the free plan, to confirm).

- **Quote:** `GET /api/v2/stocks/quote`. Latest price, day range, previous close, volume and
  the market timestamp. Used for the daily update.
- **History:** `GET /api/v2/stocks/historical`, with a relative window (`range`, `interval`)
  or `startDate` and `endDate`. Daily bars with open, high, low, close, volume and adjusted
  close. The plan limits the accepted ranges and the window size; a request over the limit
  is a 400.

Possible later, not chosen now: `/api/v2/funds/nav/history` (fund quota history, which may
cover pension plan funds), `/api/v2/treasury/indicators/history`,
`/api/v2/currency/historical` (daily PTAX) and `/api/v2/prime-rate`.

## Observed behavior

Tested without a key, with PETR4 and VALE3, on both operations; both returned data.

- **Envelope.** Results are an array with one entry per ticker: the requested symbol, the
  symbol actually used, a flag saying they differ (renamed tickers), and the data.
  Unknown tickers are left out; if none is known the response is a 404.
- **Authentication.** The key goes in an Authorization bearer header. Without a key only
  PETR4, MGLU3, VALE3 and ITUB4 work, limited to 20 requests a minute per IP; any other
  ticker, HGLG11 included, is a 401 with the code MISSING_TOKEN. A 403 means the plan lacks
  the feature, a 429 means a limit is used up, and its Retry-After header gives the wait.
- **Concurrency.** The response headers show a concurrency limit of one request at a time.
  Calls should be sequential.
- **Numbers are JSON floats.** Prices and volumes arrive as JSON numbers. The project rule is
  that money travels as exact decimal text, so the client must read them in a way that
  keeps the original digits, and never through float64.
- **Dates.** History dates are Unix seconds at midnight in the São Paulo time zone, which is
  03:00 UTC. A quote carries a timestamp and no trading date, so the trading date is derived
  in São Paulo time.
- **Nulls.** Open, high, low, close, volume and adjusted close are all nullable in the
  schema, so a bar with a null is rejected as the whole fetch fails on one bad row, in
  line with the Tiingo client.
- **Adjusted prices.** The documentation says daily open, high, low and close may already be
  adjusted for dividends, splits and reverse splits, and that the original prices come
  only with a Pro-only option. A valuation needs the real traded price. This matters for
  any ticker that pays distributions or splits; whether IMAB11 is affected is unverified.
  No second source for IMAB11 was found to cross-check; the operator's lot prices are one
  check, since each should fall inside that day's range.
- **Deprecation.** The responses carry a Link header pointing to the versioning page. The
  Deprecation and Sunset headers, which are the actual signal, were absent.
- **Environment variable.** The server reads BRAPI_API_KEY, the name brapi's own llms.txt
  uses, supplied on deployment from the LGA stack's investments environment file.

## Measured on the free plan

With the real token, on 2026-11-29.

- **Quota.** 15000 requests in a rolling 30 days, one ticker per request, one request at a
  time, data delayed up to 1800 seconds. A daily quote for a handful of tickers is far
  below the quota.
- **Window.** The relative range accepts only 1d, 5d, 1mo and 3mo. A custom window can be
  at most 90 days, but its start date can be years back, so history can be fetched in
  consecutive 90 day chunks. The chunks come back newest first unless sorted ascending.
- **IMAB11 coverage is incomplete.** Daily bars exist from at least 2019-07 to 2022-03-08,
  nothing from 2022-03-09 to 2025-06-30 (every window is a 404), and bars again from
  2025-07-01. Pagination of the scan found no other holes. The cause is not known; one
  hypothesis is a ticker or fund registration change around the 2025 rule change.
- **IMAB11 open is null from 2025-07-01.** Every bar since then has a null open, while
  earlier bars have one. High, low, close and volume are present.
- **Consequence.** brapi covers the dates that matter for the holding, which are after the
  gap. The gap matters only for history before 2025-07.
  The B3 historical quotes file was checked as a way to fill it and does not carry IMAB11.

## Open points

- Adjusted prices: settled for the daily close. The operator's purchase prices for the holding
  fall inside the high and low of their days, so the close, not the adjusted close, is the figure
  to use; the adjusted close stays unused.
- The cause of the 2022 to 2025 gap, and whether it affects other tickers.

## Refs

- spec: 2026-11-29-brazil-portfolio
- Source: https://brapi.dev/llms.txt
- Source: https://brapi.dev/openapi.json
