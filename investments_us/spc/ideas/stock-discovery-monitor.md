---
id: 2026-12-30-stock-discovery-monitor
type: idea
summary: Daily scan of the whole US equity universe that ranks promising companies the operator does not own, from momentum, relative strength, volume, 52-week highs and catalysts, fed by bulk end-of-day files.
author: Thom
created: 2026-12-30
agents: claude
---

# Stock discovery monitor

## Status

Idea only. Decided so far:

- It is a separate server in this repository, not part of the Investments MCP, working name investments_market (the other two are investments_us and investments_br).
- The international (US) core comes first.
- A Brazil component, funds first, is a follow-up to the US core. Whatever its home, it has its own tables and its own data process.
  Whether it joins investments_market or becomes a separate Brazil project is undecided and still to be discussed, see the Brazil component.

Everything else below is to be decided.

## Idea

A monitor that scans the US equity universe every trading day and surfaces companies the operator does not currently hold that look promising.
It looks for improving momentum, relative strength, unusual volume, 52-week highs and catalyst-driven moves, not a list of the day's top gainers.
The output is a ranked discovery feed: the operator reviews unfamiliar names and decides which deserve research.

The LLM analysis of a company and its news is done by the agent, not by the server: the server ranks and reports, the agent reads and digs into the names that look interesting.
The server therefore holds no model credential and the core works without any LLM.

## How it differs from the existing server

- The Investments MCP tracks what is owned: its price refresh covers held instruments only.
  Discovery needs the whole market, roughly 20,000 listed stocks, and exists precisely for names the operator does not know.
- The technical indicators idea computes indicators for holdings.
  Discovery needs a similar set across the universe and then ranks by it, so the two should share definitions, not code paths that drift apart.
- The base spec leaves broad market research to a separate workflow.
  Discovery is that edge, which argues for it being its own bounded area.

## Data approach

Pull bulk end-of-day files, one per trading day, instead of one request per ticker.
Ingestion adds about 20,000 rows per trading day, about 5 million a year, which is a modest load for PostgreSQL.

Candidates discussed:

- **Massive (formerly Polygon.io):** downloadable daily US stock aggregates.
- **Nasdaq Data Link, including Sharadar:** bulk datasets, with a quality reputation for adjusted history and delisted names.
- **Tiingo:** already the provider for held instruments; useful as a supplement, for example to enrich a shortlist.

Whether Tiingo offers a bulk daily file on the current plan has not been checked.

## Storage

PostgreSQL holding four things: the stock universe, historical daily prices, calculated indicators and discovery history.
Discovery history is what makes the feed reviewable over time: when a name first appeared, how it ranked, and what the operator decided.

## Signals

Rank on a combination, not a single filter:

- Momentum that is improving, not just high.
- Relative strength against the market or a benchmark.
- Volume well above the stock's own recent norm.
- Proximity to or a break of the 52-week high.
- Catalyst-driven movement: a large move on abnormal volume, as opposed to drift.

## Agent tools

The server exposes MCP tools, like the portfolio servers, for the agent to browse and act on the feed.
Names and shapes are to be designed; the kinds of thing the agent needs:

- Read the ranked feed for a date and market, with the signals that put each name there.
- Look at one candidate in detail: recent price and volume history, the indicators, and when and how it ranked before.
- Record the operator's decision on a name: dismissed, watching, research, bought.
- List past decisions and what is being watched.
- Read the daily report, below.
- Report the status of the data: the last ingested day, failed runs and gaps, as the portfolio servers do.

## Daily report

After each ingestion and ranking run the server writes a report for the day: the ranked feed in a form the agent can read in one call, with what changed since yesterday, such as new entrants, names that dropped out and names still on the list.
The agent reads it to answer what is interesting today and to decide which names to research.
Reports are kept, so a past day can be read again.
Whether the report is structured data, text or both is to be decided.

## Telegram notifications

A scheduled digest of what is moving in the market, sent to the operator over Telegram.
It reuses what the portfolio servers already have: the event outbox, scheduled monitors and the Telegram channel with categories, through the shared packages, with a market category of its own so it can be routed apart from the portfolio and system chats.
A monitor reads the day's ranking after the run and records one event, which becomes the message.

- The schedule and what qualifies, such as the top few names or only those above a score, live in a versioned configuration file like the monitors configuration, changeable without a restart.
- The data is end of day, so the digest says what moved at the last close and is not real time.
  Something is popping now would need intraday data, which is a separate idea.
- Brazil, when it arrives, can be its own section or its own message.

## Brazil component

Follow-up work, after the US core exists. Separate tables and a separate ingestion process.
Open: one server for both markets, with the Brazil side as a distinct area, or a separate Brazil project, as the portfolio side has investments_us and investments_br.
The leaning toward one server is only that the agent tools, the report and the Telegram digest would be shared; nothing is decided, and the hub idea's rule applies, to consolidate only if the shared core does not bend.
Discover a limited set of Brazilian instruments, starting with investment funds, in the same feed.
The Brazil portfolio server already reads fund quotas from the CVM daily files, one zip per month with a quota per fund class or subclass per day, so the source is known and free.
Listed Brazilian stocks, with prices from brapi, are a possible later addition, not part of the first cut.

Funds are not stocks, so the signals differ:

- No volume and no intraday move. The quota is published after the next business day.
- Momentum and drawdown recovery on the quota, and consistency of returns, measured against a benchmark such as the CDI rate, since most Brazilian funds are judged against it.
- Fund-specific signals, if the daily file or the CVM registry carries them: net inflows and redemptions, net assets and number of shareholders. Not verified here.
- A far larger and messier universe than the stock one: many classes and subclasses, closed or exclusive funds, funds of funds, and funds with minimums or lock-ups the operator cannot buy. Eligibility filters matter more than ranking.

Brazil prices and returns are in BRL and the US ones in USD, so the feed ranks within a market and does not mix the two scales into one score.
The held set to exclude comes from the Brazil portfolio server for this half.

## Access to the portfolio servers

The market server needs to know what is held, and it reads that from the portfolio servers' own APIs, never from their tables.
Once the servers run in the cluster, a caller proves who it is with a Kubernetes service account token, and the callee decides what that caller may do.
Chosen over a static key per pair of servers, which never expires and has to be rotated by hand, and over mutual TLS, which needs a certificate authority and renewal the cluster does not provide.
Encrypting traffic inside the cluster is a separate decision.

Caller:

- Its deployment runs under its own service account and mounts a projected token whose audience is the callee and which expires in about 10 minutes; the kubelet refreshes the file, so nothing is rotated by hand.
- The HTTP client reads the token file on every request and sends it as a bearer token, never keeping it for the life of the process.

Callee, in a middleware in front of every internal route:

1. A missing or malformed header is a 401.
2. The token is looked up in a cache keyed by the token. A hit is used as it is.
3. A miss goes to the cluster's token review API with the callee's own name as the audience, which checks the signature, the expiry, the audience and that the pod still exists. Concurrent misses for the same token make one call.
4. A token that is not authenticated is a 401. The identity of one that is, which includes its namespace, goes to the authorization check.
5. The check compares the identity with a table of what each caller may do, a setting of the callee, one row per caller. Not allowed is a 403.

Notes:

- A cache entry lives about 30 seconds and never past the token's expiry, which is also how long a deleted pod can still call. A rejected token is cached a few seconds so a bad client cannot turn every request into a cluster call.
- If the cluster API cannot be reached, a cached token keeps working until its entry expires and an uncached one is refused with a 503, never let through.
- The identity includes the namespace, so a QA caller is never accepted by prod.
- A caller not in the table can call nothing. The market server would hold one row, a read-only holdings permission, on each portfolio server.
- The review sits behind an interface so tests use a fake. Outside a cluster a setting makes every caller one fixed identity and logs a warning, and without it or a cluster the server refuses to start, so a broken setup never leaves the API open. The cluster manifests never set it.
- Tokens are never logged; the log line carries the identity and the route.
- The implementation is a small package shared by the servers: the middleware, the cache and the client transport. It belongs in the shared packages of this repository.

## Deployment

Once on K3s, the market server follows the layout the stack is moving to:

- Two namespaces, qa and prod, each with its own database and login role, so QA never holds production credentials.
- A deployment for the tools, and a CronJob for the daily ingestion and ranking run, with concurrency forbidden and finished jobs cleaned up after a few hours. A run can also be started by hand from the CronJob.
- Manifests as a base with an overlay per environment.
- Secrets in the secret manager, one folder per server, synced into Kubernetes secrets; a changed secret restarts the pods through a rolling update.
- Settings that are not secret, such as the schedule, the thresholds and the table of allowed callers, live in the manifests and change with a release.
- A merge deploys to QA; a commit promotes to prod after it has run healthy in QA, and a deploy that does not become ready is undone automatically.

There are no event streams: the data arrives as daily files, so PostgreSQL is the only store.

## Gaps to resolve

- **Universe hygiene.** The universe includes penny stocks, thin issues, ETFs, funds, warrants and preferred shares.
  Without liquidity and price floors and a security-type filter the feed fills with noise.
- **Adjusted history.** Splits and dividends distort raw closes, so momentum and 52-week highs need adjusted prices.
  A bulk daily file gives that day's raw bar, so splits have to be detected and history repaired, as the split-check feature already worries about for holdings.
- **Survivorship.** A backtest or a history of past rankings is misleading if delisted names are missing from the data.
- **Excluding what is owned.** The held set lives in the Investments MCP database.
  A separate server needs a way to learn it: a periodic export, a read-only call, or a configured list.
- **Ranking is opinionated.** Weights and thresholds will need tuning against what the operator actually finds useful.
  Recording the operator's decisions in discovery history gives the data to tune against.
- **Catalyst detection without news.** Abnormal volume with a gap is a proxy; knowing why needs news, which is the optional LLM layer.
- **Provider licensing.** Redistribution is not a concern for a personal system, but terms for bulk files and commercial versus personal plans should be checked.

## To be decided

- Which shared packages the new server reuses (scheduling, notification outbox, MCP plumbing).
  It has its own database, as the other servers do.
- How investments_market reads what is held from the two portfolio servers, which own that data and have separate databases:
  a read-only tool call through the gateway, a read-only database role, a periodic export, or a configured list.
  The choice sets how fresh the exclusion is and how tightly the servers depend on each other.
  Leaning: direct calls inside the cluster with Kubernetes service account tokens, see Access to the portfolio servers.
  It depends on the servers running in the cluster: today the investments servers run under Compose on LGA,
  until the move of the stack to K3s, which is on the roadmap. Until then a configured list or a periodic export is the fallback.
- Whether the discovery history keeps a link to a position once a discovered name is bought, or stops at the decision.
- Which provider for the bulk files, after checking coverage, history depth, delisted names, adjusted prices and cost.
- Which signals ship first, and whether the ranking is a weighted score or a set of named screens.
- Whether the report is structured data, text or both, and how much of it the Telegram digest repeats.
- How decisions are recorded: dismissed, watching, promoted to research, bought.
- Whether to store computed indicators or compute them on request; at this scale, storing the latest day's indicators for the universe is likely worth it.
- Whether the agent's analysis of a name is saved back to the server, for example as a note on the candidate, so it is not redone.

## Related

- 2026-11-15-technical-indicators
- 2026-11-21-notifications
- 2026-11-22-monitors-configuration
- 2026-11-13-financial-automation-hub
- 2026-12-01-brazil-prices
