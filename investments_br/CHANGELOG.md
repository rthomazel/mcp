# CHANGELOG

## Unreleased

### feat

- **(server)** skeleton of the server on the shared `pkg` module: configuration from `INVESTMENTS_BR_MCP_*`, the migrations of the draft schema and an instrument registry that holds every class of holding (listed, bank fixed income, credit security, fund, pension plan, structured note, liability) with its valuation method, tax category and, for accrual holdings, its contract terms. No MCP tools yet.
