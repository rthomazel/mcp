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
2. **Foundations.** Server skeleton in the mcp repository, its constitution, config,
   migrations and the instrument registry with classes and per-class terms.
3. **Ledger.** Events per class (purchase, sale, coupon, amortization, redemption, quota
   cut, tax), lots, and liabilities as negative holdings with dated repayments.
4. **Rates.** CDI and IPCA series from BCB, stored with ingestion and gap checks.
5. **Valuation.** Marked, accrual and manual methods, curve and market pairs, coupons,
   gross and net values. Calculations run in SQL; tests reproduce the verified figures.
6. **Market data.** brapi client for the ETF and CVM daily quota files for funds, behind
   the provider boundary.
7. **Tax.** Regressive table, IOF, per-lot fund rules, come-cotas, pension layers and the
   exemptions, with documented gaps.
8. **Snapshots and ingestion.** Daily job, idempotent snapshots, rebuilds, updates log.
9. **MCP surface.** Tools mirroring the USD server plus rate, terms and price and value
   writing tools; registration in LiteLLM.
10. **Shared module.** After the thin slice, extract the packages stage 1 marked as shared into
    the shared module. Both servers import it and the US server's tests prove nothing changed.
11. **Hardening and rollout.** Tests, logging, image, LGA stack, then the read-only
    combined view as a separate later piece.

## Thin slice

After stage 3 a thin end-to-end slice proves the architecture before the rest is built:
the listed ETF priced from brapi plus one manual holding, snapshotted daily and readable
through the tools. Stages 4 to 8 then add each valuation method behind that same path.

## Open decisions

- Which packages are extracted, decided at the end of stage 1 from the overlap study.
- Whether the release and package names change with the rename, and how the deployment that
  pulls them follows.
- Whether the terms of each class live in typed tables or one flexible column. The
  recommendation is typed tables, since amounts and dates must stay exact and calculations
  run in SQL.
