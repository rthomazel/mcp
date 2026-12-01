# CHANGELOG

## Unreleased

### feat

- **(server)** skeleton of the server on the shared `pkg` module: configuration from the environment, the migrations of the draft schema and an instrument registry that holds every class of holding (listed, bank fixed income, credit security, fund, pension plan, structured note, liability) with its valuation method, tax category and, for accrual holdings, its contract terms. No MCP tools yet.
- **(ledger)** events (purchase, sale, redemption, amortization, quota cut, coupon, tax, borrowing and repayment) recorded against instruments, each purchase or borrowing opening a tax lot that later events name. Events are checked against the class, valuation method and terms of the instrument, units are zero unless the instrument is marked, no lot can hold fewer than zero units, and writers of an instrument are serialized. Events and lots are listed.
- **(rates)** CDI, SELIC and IPCA history from the Central Bank's open time series, kept current by a daily job and logged in the updates log, with the business calendar of the national fixed income market and a gap check of the stored series against it.
- **(prices)** daily prices of the held marked instruments: closes of listed instruments from brapi and fund quotas, by CNPJ and subclass, from the CVM daily files, loaded by a daily job from each instrument's first lot and logged in the updates log, with repeated quotas flagged as carried forward.
- **(valuation)** gross value of every holding on a date: marked (units times the latest price or quota), accrual against CDI, SELIC, IPCA or a fixed rate over business days, with coupons, amortizations, redemptions and the yield at purchase, and manual from reported values, with a curve check and market value beside a reported pair. A value that is stale, carried forward or missing a rate says so.
