---
id: 2026-11-29-brazil-portfolio-plan
type: plan
summary: Delivery stages for the Brazil portfolio MCP, starting with a schema-first overlap study against the USD server.
author: Thom
created: 2026-11-29
agents: claude
---

# Brazil portfolio plan

Stages follow the spec 2026-11-29-brazil-portfolio. Each stage is reviewed through its
models before code. Technical design lives in the models, not here. This plan is a draft
for discussion.

## Approach

Model the Brazil database on its own first, without reusing the USD schema, then measure
how much of it ends up the same. The overlap decides what is copied as a pattern, what is
extracted into a shared package, and what stays separate. The two servers keep separate
databases and separate tool sets. Shared code goes into a shared module; shared tables are not
an option.

Holdings differ by class, so the model starts from a classification: listed instrument,
bank fixed income, credit security (CRA, debenture), investment fund, pension plan, structured
note, and liability. The class decides the terms recorded, the valuation method and the
tax rules. The tool surface mirrors the USD one so the agent works the same way, with extra
tools for rates, terms and for writing prices and values it found on the web.

## Layout

Top level directories hold servers. The existing server is renamed to the US server, the new
one is the Brazil server, and a shared module holds the common packages, flat and named for
what they do. Each is its own module. The rename carries the released package and the
workflows, and is a separate change before any Brazil code.

## Stages

0. **Rename.** The existing server becomes the US server, with its module path, workflows,
   release and package names following. No behavior change. Its own change, ahead of
   everything else.
1. **Overlap study.** Draft the Brazil domain and schema models next to the USD ones and
   write the comparison: concepts that are identical, similar or new. Decide the shared
   and separate boundary. Output is models and a short findings section, no code.
2. **Shared plumbing (done).** Extract the packages stage 1 marked as shared from the US server into
   the shared module, in dependency order, one reviewed change per package. The US server
   imports them and its tests prove nothing changed. Done before any Brazil code, so the Brazil
   server starts on them.
3. **Foundations (done).** Server skeleton in the mcp repository on the shared plumbing, its
   constitution, config, migrations and the instrument registry with classes and per-class terms.
4. **Ledger (done).** Events per class (purchase, sale, coupon, amortization, redemption, quota
   cut, tax), lots, and liabilities as negative holdings with dated repayments.
5. **Rates (done).** CDI and IPCA series from BCB, stored with ingestion and gap checks.
6. **Valuation (done, gross).** Marked, accrual and manual methods, curve and market pairs, coupons,
   gross and net values. Accrual growth is computed in Go in exact decimals; tests reproduce the verified figures.
7. **Market data (done).** brapi client for the ETF and CVM daily quota files for funds, behind
   the provider boundary.
8. **Tax (done).** Regressive table, IOF, per-lot fund rules, come-cotas, pension layers and the
   exemptions, with documented gaps.
9. **Snapshots and ingestion (done).** Daily job, idempotent snapshots, rebuilds, updates log.
10. **Events and monitors (in progress).** The Brazil monitors over the shared outbox and monitor framework,
    and notification messages in reais. Three pull requests: infrastructure, market monitors, holding
    monitors. TODO later: a tool to handle a split by hand, since closes are unadjusted.
11. **MCP surface (done).** Tools mirroring the USD server plus rate, terms and price and value
    writing tools; registration in LiteLLM.
12. **Hardening and rollout.** Tests, logging, image, LGA stack, then the read-only
    combined view as a separate later piece.

## Thin slice

After stage 4 a thin end-to-end slice proves the architecture before the rest is built:
the listed ETF priced from brapi plus one manual holding, snapshotted daily and readable
through the tools. Stages 5 to 9 then add each valuation method behind that same path.

## Open decisions

- Which packages are extracted: proposed in the overlap study (2026-12-01-brazil-overlap-study),
  confirmed as the first stage's scope when it starts.
- Decided: the tables that shared code owns, the outbox and the updates log, are created by a copy
  of the migration in each server. The shared module provides code only.
- Decided: images are built from the repository root, with a dockerignore per server so a build
  holds only that server and the shared module. Servers require the shared module and replace it
  with the local directory, so no release of the shared module is needed.
- Whether the release and package names change with the rename, and how the deployment that
  pulls them follows.
- Whether the terms of each class live in typed tables or one flexible column. The
  recommendation is typed tables, since amounts and dates must stay exact and calculations
  must be exact.
