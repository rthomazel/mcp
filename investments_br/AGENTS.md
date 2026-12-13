# Project Guidelines

The general guidelines, commits, code style and Go conventions are the same as the `investments_us` server's: read `../investments_us/AGENTS.md` first. This file holds what is specific to the Brazil server.

## Investments BR MCP

Brazilian portfolio server in reais, Go and PostgreSQL, a sibling of the US server with its own database. Spec-driven: read `../investments_us/spc/brazil-portfolio/spec.md` and `plan.md` first, then the spec of the stage at hand under `spc/`. Software models are colocated with the code they describe, same path with a `.md` extension (`main.go` → `main.md`). Models are approved before code is written, and are updated in the same change as the code they cover.

Money, quantities and rates are PostgreSQL NUMERIC. Go carries them as decimal strings (`pkg/decimal`) and does decimal arithmetic only in the valuation and the tax (`internal/domain/accrual.go` and `tax.go`, on `shopspring/decimal`). The schema backstops numbers and logic over numbers within a row; the application owns the rules over classes, methods, event types, text formats and across tables.

Layout:

- `../pkg` (a separate Go module in the repository) holds the code shared with the other servers. Servers require it and replace it with the local directory; it has no releases. The tables that shared code owns, the outbox and the updates log, are created by this server's own copy of the migration: pkg is code only. Run its tests from `pkg`.
- `internal/domain` holds business types, validation, errors and the store interfaces. It imports no other project package and every other package may import it.
- `internal/storage/postgres` implements the store interfaces over a shared `Store` core; each method is its own unit of work. A method that changes an instrument's ledger locks the instrument row first, which serializes its writers.
- `internal/worker/monitor` holds the monitors (specs in `spc/monitors`), run daily at `MONITORS_RUN_TIME` by the scheduler and recording events in the outbox (`pkg/outbox`, table `events`); `internal/notification` renders events as text, `internal/fx` and `internal/provider/tiingo` give the foreign currency rate stored in each event, and the outbox worker delivers through `pkg/notify`. Amounts in events are BRL; the rate is kept in the event but no message shows it, and the tools show it beside BRL.
- `internal/config` reads configuration from the environment, set in the `.env` of the service directory. `cmd/investments_br` wires it together.
- `internal/handlers` is the MCP tool layer (spec `spc/tools/spec.md`): tools name instruments by id, results are views with snake_case keys, exact decimal strings and null for absent values, and totals are sums from `domain.SumValuations` that are withheld when a holding lacks the figure.
- Handlers, workers and later layers depend on the domain store interfaces and take only the stores they use.
- Keep investments_us and investments_br in sync: the monitors that both servers have share setting names, semantics and messages, and differ only where the data differs (instrument ids here, tickers in the US server). A change to a shared monitor or its settings is made in both servers and in `pkg` in the same change, with both specs, models and changelogs updated; put the code both servers need in `pkg` rather than copying it. An instrument selection is `instruments` plus `held_instruments`, read by `pkg/monitors`.

The database holds no functions: the growth of accrual holdings is `domain.Curve.Growth`, fed by queries in `internal/storage/postgres/accrual.go`. Tests compare the valuation with figures computed independently.

Test: `run test`. The database tests create a throwaway database on the server named by `PKG_TEST_DSN` (a role with `CREATEDB`) and skip when it is unset.

Configuration, SQL migrations, the run script and `bin/` scripts are not modelled; migrations are reviewed as SQL, with rationale in comments.
