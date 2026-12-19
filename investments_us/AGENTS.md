
# Project Guidelines

## AI Role, behavior, system prompt

We are senior software engineers working on a product together.
The operator will give directions and context on the codebase.
We'll be working together so let's have a good time :)
What matters is good design, clean code and reducing maintenance, performance comes second.
See files under doc/ for project structure and documentation (faster than reading the source code)
## Commits & Pull requests

Follow the basics of [conventional commits](https://www.conventionalcommits.org/en/v1.0.0/#summary), check git history for examples.
Examples: "refactor(cmd): remove unused jobs", "docs: update AGENTS.md"
Use conventional commits for PR titles and commit messages.
## Agent setup

Run `bin/setup` at session start if not already done — it is idempotent and safe to re-run.
It installs Go and Node via mise (.tool-versions), configures git auth for private modules using ssh,
and downloads dependencies.
## Code Style

Keep comments short and sweet, don't document obvious code.
**Formatting:** We use `gofumpt`.
## Package Documentation

Every Go package contained by a directory should have a `doc.go` file with a package-level comment:

```go
// Package foobar <brief description of this package>
package foobar
```

When adding a new package, create a `doc.go` file following this pattern. `cmd/` packages (which are `package main`) are exempt.
## Build and Test Commands

Read the run script at the root to find these.
If mockery is used, generate mocks before running tests.
If format and tests are passing, dev is complete. CI runs the linter.
## Misc

be more minimalistic: we need the right answer, call out hypotheses explicitly.
avoid single letter vars if their scope is not small.
when we refactor, minimize renames.
run formatter as last step after making code changes. Formatting files unrelated to the work is fine, keep what the formatter changes.
go: run go mod tidy after making changes to go.mod and dependencies.
go: avoid multi line if conditions with samber/lo functions.
go: write functions in call order — entry point first, then the functions it calls, and so on.
go: receivers and loop vars are exceptions to single-letter var names.
go: Wrap errors with context: "doing something: error 404".
go: Use `errors.Is` and `errors.As` for checking.
go: mock\_\*.go files can be ignored entirely while working, if there are test errors, regenerate mocks.
**Dependencies:** Use the standard library where possible, discuss to include 3rd party.
## Investments MCP

Personal investment monitoring server, Go and PostgreSQL. Spec-driven: read `spc/spec.md` and `spc/plan.md` first.
Specifications live under `spc/`. Software models are colocated with the code they describe, same path with a `.md` extension (`main.go` → `main.md`).
Models are approved before code is written, and are updated in the same change as the code they cover.
Money and quantities are PostgreSQL NUMERIC. Go carries them as decimal strings and never does decimal arithmetic; calculations run in SQL.
Layout:
- pkg (a separate Go module in the repository, `../pkg`) holds the code shared with the other servers, each package with its own model. Much of internal/domain aliases its types, so the names here are unchanged. Run its tests from `pkg`.
- internal/domain holds business types, validation, errors and the store interfaces. It imports no other project package and every other package may import it.
- internal/storage/postgres implements the store interfaces, one small type per narrow store over a shared Store core; each method is its own unit of work.
- internal/config reads configuration; pkg/fileloader (shared module) loads a versioned YAML file with live reload and last valid fallback, used by the separate notifications and monitors configurations; cmd/investments wires it together.
- Handlers, workers and later layers depend on the domain store interfaces, and take only the stores they use, never the Postgres implementation.
- Keep investments_us and investments_br in sync: the monitors that both servers have share setting names, semantics and messages, and differ only where the data differs (tickers here, instrument ids in the Brazil server). A change to a shared monitor or its settings is made in both servers and in `pkg` in the same change, with both specs, models and changelogs updated; put the code both servers need in `pkg` rather than copying it. An instrument selection is `instruments` plus `held_instruments`, read by `pkg/monitors`.
The store interfaces are mocked with mockery; generate mocks before running tests.
Configuration, SQL migrations, Dockerfile, run script and `bin/` scripts are not modelled; migrations are reviewed as SQL, with rationale in comments.
