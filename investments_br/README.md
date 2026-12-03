# investments-br-mcp

Brazilian portfolio MCP server in BRL: instrument registry and ledger for listed instruments, bank and credit fixed income, funds, pension plans, structured notes and liabilities, backed by its own PostgreSQL database. Go. Index rates (CDI, SELIC, IPCA) come from the Central Bank, and prices come from brapi (listed instruments) and the CVM daily files (funds), and holdings are valued gross by marked price, accrual or reported value. Net values come from tax rules held as configuration, and a daily job saves snapshots of every holding. The tools read and write all of it: registry, ledger, reported values, prices and rates, the valuation of the portfolio on a date, snapshots and the log of the jobs. Monitors notify through an outbox over Telegram, with amounts in BRL and an optional USD or EUR display. Market monitors watch price targets, volatility, drawdowns, highs, performance against an index or another holding, the movement of the portfolio and the drift of its allocation. Holding monitors remind of maturities, coupons that were not recorded and reports gone stale.

Specification and plan: [`../investments_us/spc/brazil-portfolio/`](../investments_us/spc/brazil-portfolio/spec.md); the core: [`spc/core/spec.md`](./spc/core/spec.md). Models sit next to the code they describe.

## Develop

```bash
investments_br/run dev     # reads .env, see .env.example
investments_br/run test    # set PKG_TEST_DSN to include the database tests
```

`PKG_TEST_DSN` is an admin DSN, for example `postgres://user:pass@localhost:5432/postgres`. Each test creates and drops its own database, so the role needs `CREATEDB`.
