# investments-br-mcp

Brazilian portfolio MCP server in reais: instrument registry for listed instruments, bank and credit fixed income, funds, pension plans, structured notes and liabilities, backed by its own PostgreSQL database. Go. Not released yet: the ledger, valuation, tax and the MCP tools arrive in later stages.

Specification and plan: [`../investments_us/spc/brazil-portfolio/`](../investments_us/spc/brazil-portfolio/spec.md); this stage: [`spc/foundations/spec.md`](./spc/foundations/spec.md). Models sit next to the code they describe.

## Develop

```bash
investments_br/run dev     # reads .env, see .env.example
investments_br/run test    # set PKG_TEST_DSN to include the database tests
```

`PKG_TEST_DSN` is an admin DSN, for example `postgres://user:pass@localhost:5432/postgres`. Each test creates and drops its own database, so the role needs `CREATEDB`.
