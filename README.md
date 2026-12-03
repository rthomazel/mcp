# mcp

A collection of MCP servers.

[![License: BSD3](https://img.shields.io/badge/license-BSD3-green)](./LICENSE)

## Servers

| Directory | Image | Description |
| --------- | ----- | ----------- |
| [`bench/`](./bench/) | [![Docker](https://img.shields.io/badge/docker-ghcr.io%2Frthomazel%2Fbench--mcp-blue?logo=docker)](https://ghcr.io/rthomazel/mcp/bench) | Give your AI agent a real workbench — shell, file editing, background jobs, environment discovery, all inside Docker. |
| [`keys/`](./keys/) | [![Docker](https://img.shields.io/badge/docker-ghcr.io%2Frthomazel%2Fmcp%2Fkeys-blue?logo=docker)](https://ghcr.io/rthomazel/mcp/keys) | Configuration-driven MCP server that holds API credentials and exposes authenticated HTTP tools — secret values are injected server-side, never surfaced to the model. |
| [`postgres/`](./postgres/) | [![Docker](https://img.shields.io/badge/docker-ghcr.io%2Frthomazel%2Fmcp%2Fpostgres-blue?logo=docker)](https://ghcr.io/rthomazel/mcp/postgres) | Give your AI agent safe, structured access to a PostgreSQL database — schema introspection, read-only queries, guarded mutations, dry-run, and diagnostics. |
| [`investments_us/`](./investments_us/) | [![Docker](https://img.shields.io/badge/docker-ghcr.io%2Frthomazel%2Fmcp%2Finvestments_us-blue?logo=docker)](https://ghcr.io/rthomazel/mcp/investments_us) | Personal investment monitoring for an AI agent, backed by its own PostgreSQL. Keeps a ledger of instruments, trades and cash, then reports positions, average-cost P&L, allocation and portfolio valuation. Pulls daily prices from Tiingo, writes daily valuation snapshots and serves value history. A status check flags stale prices and failed runs, and an outbox with scheduled monitors sends Telegram notifications, for example when a daily snapshot is missing. |
| [`investments_br/`](./investments_br/) | [![Docker](https://img.shields.io/badge/docker-ghcr.io%2Frthomazel%2Fmcp%2Finvestments_br-blue?logo=docker)](https://ghcr.io/rthomazel/mcp/investments_br) | Brazilian portfolio server in BRL for an AI agent, backed by its own PostgreSQL. Keeps an instrument registry and ledger for listed instruments, bank and credit fixed income, funds, pension plans, structured notes and liabilities, and values them gross and net of tax by marked price, accrual or reported value. Rates come from the Central Bank, prices from brapi and the CVM, and daily snapshots are saved. Monitors notify over Telegram, with an optional USD or EUR display. |

