# CHANGELOG

<!--
  FORMAT GUIDE (for agents and humans)

  Entry heading:
    ## [version](PR URL) type: brief title
    - PR URL: run `git log --oneline` and look for "Merge pull request #N" or "(#N)" in the
      merge commit message, then use https://github.com/rthomazel/mcp/pull/N
    - type follows conventional commits:
      build | ci | docs | feat | fix | misc | perf | refactor | revert | style | test

  Section headings (only include sections that have entries):
    ### build | ci | docs | feat | fix | misc | perf | refactor | revert | style | test

  Bullets:
    - [`shortHash`](https://github.com/rthomazel/mcp/commit/shortHash) **(scope)** short label — longer description.
    - scope is the file, package, or area changed e.g. (config), (proxy), (secrets).
    - Em dash (—) separates the short label from the explanation.
-->

## [0.1.6](https://github.com/rthomazel/mcp/releases/tag/keys/v0.1.6) fix: log the version first at startup

### fix

- **(logging)** the server logs `keys starting` with its `version` as the first line, before the configuration and the secrets are loaded, so a start that fails still names the version. The tools and secrets are logged as `config loaded`.

## [0.1.5](https://github.com/rthomazel/mcp/releases/tag/keys/v0.1.5) fix: pin mcp-proxy and allow the service Host header

### fix

- **(container)** pin `mcp-proxy` to 0.15.0 and allow the `mcpkeys` Host header (`KEYS_MCP_ALLOWED_HOST` to override); mcp-proxy 0.15 rejects unknown Host headers, so LiteLLM health checks failed with "Invalid Host header".

### build

- **(container)** add OCI image labels (`org.opencontainers.image.title`, `source`, `version`, `revision`) to the runtime image. The release workflow passes `VERSION` and `REVISION` (commit SHA) as build args, so `docker image inspect` shows which release is running; local builds report `local` / `unknown`.

## [0.1.4](https://github.com/rthomazel/mcp/releases/tag/keys/v0.1.4) build: Go 1.27.4 and weekly dependency update

### build

- [`c8b52ee`](https://github.com/rthomazel/mcp/commit/c8b52ee) **(go.mod)** Go 1.26.5 -> 1.27.4, with `.tool-versions` and the `golang:` builder image in the Dockerfile — no source changes required.
- [`c8b52ee`](https://github.com/rthomazel/mcp/commit/c8b52ee) **(go.mod)** `github.com/mark3labs/mcp-go` v0.58.0 -> v1.5.0 — a major version bump; no source changes were needed, build, tests and lint pass.
- [`c8b52ee`](https://github.com/rthomazel/mcp/commit/c8b52ee) **(go.mod)** `github.com/stretchr/testify` v1.12.0 -> v1.12.1, `go.yaml.in/yaml/v3` v3.0.5 -> v3.0.6 — patch bumps.

### misc

- **(dev)** remove `./run lint`; golangci-lint runs in CI only, pinned in the PR workflow and bumped by the weekly Go update.

## [0.1.3](https://github.com/rthomazel/mcp/pull/60) docs: document current implementation under spc/

### docs

- **(spc)** add documentation of the current implementation: architecture, config, http-tool, secrets. Written from the code; where it differs from `doc/design.md` (`response_headers` parameter, `base_url` path prefixes, no per-call logging) the new docs follow the code.

## [0.1.2](https://github.com/rthomazel/mcp/pull/44) fix: pin mcp SDK below 2.0; follow same-origin redirects

### fix

- **(Dockerfile)** pin `"mcp<2.0.0"` alongside `mcpo`/`mcp-proxy` in the `pip3 install` line — mirrors the fix already applied to `bench/Dockerfile` in #39, which this Dockerfile was missed by. `mcp` 2.0.0 (published 2026-07-28) removed/renamed lowlevel server internals (`request_ctx`) that `mcp-proxy` still imports directly, so any fresh image build without the pin crashes on startup under `mcp-proxy` transport with `ImportError: cannot import name 'request_ctx' from 'mcp.server.lowlevel.server'`. Reported by operator after merging #43 and rebuilding the `keys` image.
- [#43](https://github.com/rthomazel/mcp/pull/43) **(proxy)** follow same-origin redirects automatically (up to 5 hops) — previously every redirect (`CheckRedirect` returning `http.ErrUseLastResponse`) was returned to the agent as-is, so a trailing-slash 301 like vast.ai's `/bundles` → `/bundles/` required the agent to reissue the call itself, without credentials, defeating the point of the proxy. Cross-origin redirects are still never followed, since Go's client copies injected secret headers onto any request it follows and a cross-host hop would leak credentials outside the tool's configured `base_url`.

## [0.1.1](https://github.com/rthomazel/mcp/pull/34) build: weekly Go dependency update

### build

- [`dfbaf99`](https://github.com/rthomazel/mcp/commit/dfbaf99) **(go.mod)** `github.com/mark3labs/mcp-go` v0.54.1 -> v0.57.0 — no source changes required. `CallToolParams.Arguments` widened from `map[string]any` to `any` in this range, but `main.go` already reads it via a type assertion rather than direct indexing.
- [`dfbaf99`](https://github.com/rthomazel/mcp/commit/dfbaf99) **(go.mod)** `go.yaml.in/yaml/v3` v3.0.4 -> v3.0.5 — patch bump, config parsing unaffected.

## [0.1.0](https://github.com/rthomazel/mcp/pull/23) feat: keys server

### feat

- [`0dd4558`](https://github.com/rthomazel/mcp/commit/0dd4558) **(keys)** new `keys` MCP server — config-driven HTTP proxy that holds API credentials and injects them at call time. Secret values are loaded from Docker Secrets and never surfaced to the model.
- [`0dd4558`](https://github.com/rthomazel/mcp/commit/0dd4558) **(config)** YAML config — `mcp_tools:` block defines tools with `name`, `description`, `base_url`, `auth`, and optional `method`/`headers` overrides; `secrets:` block maps logical secret names to Docker Secret file paths.
- [`0dd4558`](https://github.com/rthomazel/mcp/commit/0dd4558) **(proxy)** HTTP proxy — validates and joins paths, strips hop-by-hop headers, injects credentials from secrets, redacts secret values from response bodies, enforces request/response size limits. Redirects disabled.
