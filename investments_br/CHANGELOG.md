# CHANGELOG

## Unreleased

### feat

- **(server)** skeleton of the server on the shared `pkg` module: configuration from the environment, the migrations of the draft schema and an instrument registry that holds every class of holding (listed, bank fixed income, credit security, fund, pension plan, structured note, liability) with its valuation method, tax category and, for accrual holdings, its contract terms. No MCP tools yet.
- **(ledger)** events (purchase, sale, redemption, amortization, quota cut, coupon, tax, borrowing and repayment) recorded against instruments, each purchase or borrowing opening a tax lot that later events name. Events are checked against the class, valuation method and terms of the instrument, units are zero unless the instrument is marked, no lot can hold fewer than zero units, and writers of an instrument are serialized. Events and lots are listed.
