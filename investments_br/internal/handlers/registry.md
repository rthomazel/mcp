# Functions

## Handler.HandleAddInstrument(ctx Context, req CallToolRequest) (\*CallToolResult, error)

1. Read class, name, valuation_method and tax_category, required, and tax_basis, ticker, cnpj, subclass, maturity_class, reference and against_instrument_id, optional, with parseInstrument.
2. Read the contract terms with parseTerms.
3. Register the instrument with RegisterInstrument, under the query timeout.
4. Return the instrument as a view, with its id.

#### Errors

- **1, 2.** return the failure, for a missing required parameter, a negative against_instrument_id or a date that is not YYYY-MM-DD.
- **3.** return the failure, for ErrInvalidInput, ErrInstrumentExists or anything else.

Nothing is fetched: the prices of a marked holding are loaded by the price job or by refresh_prices.

## parseTerms(req) (\*AccrualTerms, error)

Read index_name, index_percent, spread_rate, issue_date, maturity_date, face_value, coupon_frequency, coupon_day and amortization. Return nil when none is given, so an instrument with no terms is registered with none. The rest of the terms, their defaults and their rules, are the domain's.

## Handler.HandleListInstruments(ctx Context, req CallToolRequest) (\*CallToolResult, error)

List the instruments with ListInstruments and return them as views, each with its terms.
