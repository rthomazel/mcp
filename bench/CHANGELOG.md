# CHANGELOG

## [0.12.2](https://github.com/rthomazel/mcp/releases/tag/bench/v0.12.2) fix: log the version first at startup

### build

- **(container)** add OCI image labels (`org.opencontainers.image.title`, `source`, `version`, `revision`) to the runtime image. The release workflow passes `VERSION` and `REVISION` (commit SHA) as build args, so `docker image inspect` shows which release is running; local builds report `local` / `unknown`.

### fix

- **(logging)** the server logs `bench-mcp starting` with its `version` as the first line, before the configuration is loaded, so a start that fails still names the version that failed. The configured timeouts are logged as `config loaded`.

## [0.12.1](https://github.com/rthomazel/mcp/releases/tag/bench/v0.12.1) fix: ubuntu 26.04 LTS base image; Go 1.27.4 and dependency update

### build

- [`2d24925`](https://github.com/rthomazel/mcp/commit/2d24925) **(go.mod)** Go 1.26.5 -> 1.27.4, with `.tool-versions` and the `golang:` builder image in the Dockerfile — no source changes required.
- [`2d24925`](https://github.com/rthomazel/mcp/commit/2d24925) **(go.mod)** `github.com/mark3labs/mcp-go` v0.58.0 -> v1.5.0 — a major version bump; no source changes were needed, build, tests and lint pass.
- [`2d24925`](https://github.com/rthomazel/mcp/commit/2d24925) **(go.mod)** `github.com/golang-migrate/migrate/v4` v4.19.1 -> v4.20.1.
- [`2d24925`](https://github.com/rthomazel/mcp/commit/2d24925) **(go.mod)** `modernc.org/sqlite` v1.56.0 -> v1.62.0.

### fix

- **(container)** base the runtime image on `ubuntu:26.04` (LTS), up from `ubuntu:24.04` in 0.12.0. Dependabot first moved it to `ubuntu:25.10` (#85), an interim release that reached end of life on 2026-07-09 and was moved off the main apt archive, which the image's `apt-get update` depends on.

## [0.12.0](https://github.com/rthomazel/mcp/releases/tag/bench/v0.12.0) build: mise from the official image; remove jj and local lint

### build

- **(container)** take `mise` from the official `ghcr.io/jdx/mise` image (`COPY --from`) instead of downloading the release binary with `ARG MISE_VERSION`, so Dependabot can bump it. v2026.3.6 -> 2026.11.8: the version tags before 2026.9.11 are a different, source-built image.

### fix

- **(container)** pin `mcp-proxy` to 0.15.0 and allow the `mcpbench` Host header (`BENCH_MCP_ALLOWED_HOST` to override); mcp-proxy 0.15 rejects unknown Host headers.

### misc

- **(dev)** remove `./run lint`; golangci-lint runs in CI only, pinned in the PR workflow and bumped by the weekly Go update.
- **(go.mod)** drop the `golangci-lint` tool dependency, and the `go install godotenv` CI step, since `./run test` already uses the `godotenv` tool from `go.mod`.
- **(container)** remove the `jj` (Jujutsu) binary from the image; agents use `git`, and nothing in bench called `jj`. The `context` tool no longer reports a `jujutsu` version.

## [0.11.2](https://github.com/rthomazel/mcp/pull/62) fix: stats keep running with a blank encryption key; redact base64

### fix

- **(stats)** a blank or whitespace-only `bench_mcp_stats_encryption_key_v1` secret file now only disables full command storage, as documented; previously it disabled stats entirely. A key that is present but malformed still disables stats.
- **(stats)** `base_cmd` now skips the values of wrapper flags such as `sudo -u root` and `nice -n 10`, so those commands are labeled `bash` and `go` instead of `root` and `10`. Rows already stored keep their old label.

### feat

- **(stats)** redact base64 strings of 24 or more characters as `[BASE64 NB]`. A candidate must mix upper case, lower case, and digits and must not start with `/`, so paths and identifiers are kept. Bumps `NormalizerVersion` to 2, so earlier rows are excluded from the top-commands table.

### docs

- **(spc/stats)** document base64 redaction, blank-key behavior, `--flag value` and anywhere-in-command redaction, retained IP ranges, inline-script and heredoc handling, and the wrapper-flag handling in `base_cmd`.

## [0.11.1](https://github.com/rthomazel/mcp/pull/60) docs: document remaining tools and fix stale spc docs

### docs

- **(spc)** add docs for `shell`, `shell_background`, `status`, and `context`, promoted from the handler models and checked against the code.
- **(spc/file-replace)** promote the deferred ideas to `loose-matching.spec.md` and `nearest-candidate.spec.md`; document that a `find` matching more than once is `not_matched` with previews; add Status, Changelog, and Refs sections.
- **(spc/file-insert, spc/file-delete)** state that insertion content has no newline limit and that each tool does not create files.
- **(spc/architecture, spc/config, spc/file-create)** fix stale content: full handler and internal package layout, current handler names, no default command aliases, path-snapshot-based detection, `BENCH_MCP_MAX_CANDIDATES` and `BENCH_MCP_STATS_REDACT_PATTERNS`, and remove the nonexistent newline limit from `file_create`.
- **(spc)** move `doc/` markdown into `spc/`: `volume-mounting` (documentation) and the draft design notes `job-runner`, `log-analysis`, `log-tools`, `resource-management`, `ideas` (specs marked draft). README link updated.
- **(spc/stats)** fix stale content: `overwrite` column, file tools in the write and pass-1 tables, migration and shutdown behavior, key-file failure behavior, output format, and broken links.

## [0.11.0](https://github.com/rthomazel/mcp/pull/57) feat: anchored file_insert and file_delete

### feat

- [PR #57](https://github.com/rthomazel/mcp/pull/57) implements the contracts and models approved in #55: shared line-scoped cursors, verbatim insertion, Unicode code-point deletion across line boundaries, EOF truncation, unified diffs, dry-run previews, and explicit no-ops.
- Reuses file locks, checksum guards, and atomic writes; preserves symlinks, file modes, and remaining newline bytes. Validates inputs and records success/error telemetry without edit payloads.

### models

- [PR #55](https://github.com/rthomazel/mcp/pull/55) **(handlers/file_insert, handlers/file_delete, handlers/file_cursor, handlers/file_edit, internal/file, main)** models thin insertion/deletion handlers sharing cursor parsing, edit lifecycle, no-op reporting, and telemetry; adds cursor resolution, Unicode traversal primitives, and tool registration. Implemented by #57.

### docs

- [PR #55](https://github.com/rthomazel/mcp/pull/55) **(spc/file-insert, spc/file-delete)** specifies dedicated insertion and deletion tools with first-literal-match line-scoped anchors, unified diffs, and dry-run support. Deletion counts Unicode code points, crosses line boundaries, stops at EOF, and explicitly reports EOF no-ops. Implemented by #57.

### test

- [PR #57](https://github.com/rthomazel/mcp/pull/57) adds cursor, handler, validation, safety, and telemetry tests covering Unicode, CRLF, line bounds, first-match anchors, EOF, previews/no-ops, bounded diagnostics, symlink/mode preservation, and external-change detection.

## [0.10.0](https://github.com/rthomazel/mcp/pull/58) feat: implement forgiving file_replace

### feat

- [PR #58](https://github.com/rthomazel/mcp/pull/58) implements the forgiving `file_replace` specification approved in #54: independent hunks, region targeting, deterministic overlap dropping, candidate previews, and explicit dry-run outcomes. Replaces `line_number` with `start_line`/`end_line`; loose matching and automatic application remain deferred.
- Consolidates the obsolete file-replace documentation into its specification, documents implementation helpers, and adds acceptance-focused validation, preview, region, overlap, and safety tests. Ready for operator QA after automated verification; not deployed.

### models

- [PR #54](https://github.com/rthomazel/mcp/pull/54) **(handlers/file_replace, internal/file)** models independent hunk resolution, region-scoped exact matching, invalid-region rejection without unrestricted fallback, deterministic overlap dropping, candidate diff previews, and explicit dry-run outcomes.

### docs

- [PR #54](https://github.com/rthomazel/mcp/pull/54) **(spc/file-replace)** aligns the specification and acceptance criteria with the models; defers loose matching and automatic nearest-candidate application. Implemented by [PR #58](https://github.com/rthomazel/mcp/pull/58) in this release.

## [0.9.1](https://github.com/rthomazel/mcp/pull/53) docs: convert docs to spec-driven development

### docs

- [`c627747`](https://github.com/rthomazel/mcp/commit/c627747) **(spc, doc)** promotes current-behavior docs under `spc/<feature>/doc.md` (config, setup, stats, architecture) and moves unimplemented design plans plus the open-ideas brainstorm into `doc/ideas/` with draft frontmatter, completing the repo's move to spec-driven development. The legacy `doc/file_tools_design.md` was consolidated under `spc/` and removed.
- [`0da0533`](https://github.com/rthomazel/mcp/commit/0da0533) **(spc/file-replace)** adds the `FileReplace` spec describing forgiving edits for non-deterministic models.
- [`b41612a`](https://github.com/rthomazel/mcp/commit/b41612a) **(spc)** consolidates the file-tool docs under `spc/` and deletes the legacy `doc/file_tools_design.md`.

### models

- [`db6cdcf`](https://github.com/rthomazel/mcp/commit/db6cdcf) **(handlers/file_replace)** adds the software model for the `file_replace` handler.

## [0.9.0](https://github.com/rthomazel/mcp/pull/51) feat: allow file_create to overwrite existing files

### feat

- [`f6f9136`](https://github.com/rthomazel/mcp/commit/f6f9136) **(handlers/file_create, main)** `file_create` gains an optional `overwrite` boolean. Creating over an existing non-empty regular file is refused unless `overwrite=true`, in which case the file is atomically replaced (a missing file, or an existing empty one, is unaffected); directories, devices, and other non-regular targets are always rejected.

### misc

- [`f6f9136`](https://github.com/rthomazel/mcp/commit/f6f9136) **(internal/stats, db/migrations)** stats now record the `overwrite` flag (`overwrite` column + `ToolCall.Overwrite`) so intentional overwrites can be separated from rejected attempts; also repairs the stats INSERT that emitted 22 placeholders for 21 columns and failed every insert.

### docs

- [`f6f9136`](https://github.com/rthomazel/mcp/commit/f6f9136) **(doc/file_tools_design, README, main)** documents the `overwrite` parameter on the `file_create` tool.

### test

- [`f6f9136`](https://github.com/rthomazel/mcp/commit/f6f9136) **(handlers/file_create_test)** covers overwriting an existing non-empty file, rejection without `overwrite`, and the handler-level argument path.

## [0.8.0](https://github.com/rthomazel/mcp/pull/47) feat: file_create tool, deprioritized background jobs

### feat

- [`5a2d674`](https://github.com/rthomazel/mcp/commit/5a2d674) **(handlers/file_create, handlers/file_edit, main)** new standalone `file_create` tool — writes `content` to `path`, creating any missing parent directories, overwriting only an empty file (a non-empty file is refused), and returns a short one-line message on success or a unified diff on `dry_run`. Symlink resolution, per-file locking, and atomic writes are shared with `file_replace` via the moved `resolveTarget` helper (now defined in `file_edit.go`).
- [`d85148a`](https://github.com/rthomazel/mcp/commit/d85148a) **(handlers/shell_background, handlers/handler, config)** `shell_background` jobs are now deprioritized via `nice -n <level> bash -c <cmd>` (level from `BENCH_MCP_BACKGROUND_NICE`, default 10, range 0–20, `0` disables the wrapper) so a heavy background job cannot starve foreground `shell` commands. `setup` jobs are intentionally left at default priority.

### docs

- [`5a2d674`](https://github.com/rthomazel/mcp/commit/5a2d674) **(doc/file_tools_design, README, main)** documents the `file_create` tool schema, updates the `file_replace` description to note the file must already exist, and adds `file_create` to the tool table and editing instructions.

### test

- [`5a2d674`](https://github.com/rthomazel/mcp/commit/5a2d674) **(handlers/file_create_test)** covers the new `file_create` path (missing, empty, dry-run, non-empty refusal, directory rejection, invalid UTF-8, null bytes, non-absolute path, deep parent creation, symlink parent, handler-level content-arg guard) plus `resolveTarget`.
- [`14f7e88`](https://github.com/rthomazel/mcp/commit/14f7e88) **(handlers/file_create_test)** adds `os.MkdirAll`/`WriteFile`/`Symlink` error checks to the test setup.
- [`d85148a`](https://github.com/rthomazel/mcp/commit/d85148a) **(handlers/handler_test, internal/config_test)** covers `buildJobCommand` nice wrapping and `BENCH_MCP_BACKGROUND_NICE` parsing.

<!--
  FORMAT GUIDE (for agents and humans)

  Entry heading:
    ## [version](PR URL) type: brief title
    - PR URL: run `git log --oneline` and look for "Merge pull request #N" or "(#N)" in the
      merge commit message, then use https://github.com/rthomazel/bench-mcp/pull/N
    - type follows conventional commits:
      build | ci | docs | feat | fix | misc | perf | refactor | revert | style | test

  Section headings (only include sections that have entries):
    ### build | ci | docs | feat | fix | misc | perf | refactor | revert | style | test

  Bullets:
    - [`shortHash`](https://github.com/rthomazel/bench-mcp/commit/shortHash) **(scope)** short label — longer description.
    - scope is the file, package, or area changed e.g. (config), (bin/setup), (workflows).
    - Em dash (—) separates the short label from the explanation.
-->

## [0.7.1](https://github.com/rthomazel/mcp/pull/49) docs: clarify shell command JSON escaping and shell command aliases

### docs

- **(main)** shell and shell background descriptions now clarify that command values are JSON strings and backslashes must be JSON-escaped before sending shell commands.

## [0.7.1](https://github.com/rthomazel/mcp/pull/48) feat: accept shell command parameter aliases

### feat

- [`8ace7aa`](https://github.com/rthomazel/mcp/commit/8ace7aa) **(shell, shell_background, config)** `shell` and `shell_background` now accept configured aliases for the `commands` parameter, while preserving the canonical parameter and rejecting conflicting non-empty parameters.

### docs

- [`8ace7aa`](https://github.com/rthomazel/mcp/commit/8ace7aa) **(main, doc/config)** documents shell command aliases and their configuration.

## [0.7.0](https://github.com/rthomazel/mcp/pull/46) feat: make shell command expansion configurable

### feat

- [`f29541d`](https://github.com/rthomazel/mcp/commit/f29541d) **(config, handlers/shell)** `BENCH_MCP_SHELL_EXPAND_COMMANDS` (default `true`) — makes `shell`'s leading `cd PATH &&` parsing and unquoted `&&` chain splitting optional. Set it to `false` to preserve normal Bash semantics, including `&&` short-circuiting and execution within a single shell invocation.

### docs

- [`f29541d`](https://github.com/rthomazel/mcp/commit/f29541d) **(config, main)** documents the new setting and updates the `shell` tool description.

### test

- [`f29541d`](https://github.com/rthomazel/mcp/commit/f29541d) **(internal/config_test.go)** adds coverage for the default and explicit configuration values.

## [0.6.4](https://github.com/rthomazel/mcp/pull/39) fix: pin mcp SDK below 2.0 in Docker image

### fix

- **(Dockerfile)** `pip install mcpo mcp-proxy` had no upper bound on the transitive `mcp` (Model Context Protocol Python SDK) dependency. `mcp-proxy`/`mcpo` both declare `mcp>=1.17.0`; `mcp` published a breaking `2.0.0` release (2026-07-28) that removed/renamed lowlevel server internals (`mcp.server.lowlevel.server.request_ctx`) that the pinned `mcp-proxy==0.12.0` still imports directly. The 0.6.2 image had resolved `mcp==1.28.1` at build time and worked; rebuilding for 0.6.3 with the exact same Dockerfile silently resolved `mcp==2.0.0` and crashed on startup with `ImportError: cannot import name 'request_ctx' from 'mcp.server.lowlevel.server'` — a floating pip dependency changing under an unrelated release, not a regression in bench's own code. Fixed by pinning `"mcp<2.0.0"` explicitly in the `pip install` line. This pin is temporary: `mcp-proxy` itself is not version-capped by us, it's just that upstream (`sparfenyuk/mcp-proxy`) hasn't released a version compatible with `mcp` 2.x yet. TODO left in the Dockerfile to drop the pin once that happens.

## [0.6.3](https://github.com/rthomazel/mcp/pull/38) fix: serialize stdio tool call dispatch to preserve submission order

### fix

- **(config, main)** `BENCH_MCP_TOOL_CALL_WORKERS` (default `1`), wired to `mcp-go`'s `server.WithWorkerPoolSize` — `mcp-go`'s `StdioServer` dispatches `tools/call` requests onto a worker pool that defaults to 5 concurrent workers; workers dequeue in arrival order but execute and write responses independently, so completion order was not guaranteed to match submission order once more than one call was in flight (e.g. a `shell` call running `git push` could complete before a preceding `shell` call running `git commit` had finished, silently pushing stale state). Defaulting the pool to a single worker restores strict FIFO ordering; the var is left configurable for workloads that want concurrent throughput and have no cross-call ordering dependency. No sampling/elicitation usage exists anywhere in `bench`'s handlers, so serializing carries no deadlock risk.

### test

- **(ordering_test.go)** end-to-end regression test driving the real `server.StdioServer` over an in-memory pipe with hand-rolled JSON-RPC (bypassing the `mcp-go` client SDK to get a true happens-before guarantee on submission order) — asserts strict FIFO completion with a single worker and reproduces the out-of-order hazard with the previous default pool size of 5.

## [0.6.2](https://github.com/rthomazel/mcp/pull/32) fix: migrate to mcp-go v0.57.0 argument accessor

### fix

- **(handlers)** `req.GetArguments()` replaces `req.Params.Arguments` at every tool call site — `mcp-go` changed `CallToolParams.Arguments` from `map[string]any` to `any` (to support `RawArguments` and avoid integer precision loss above 2^53), so the field is no longer directly indexable. `GetArguments()` type-asserts back to `map[string]any` and returns nil when the payload is not a map. Affects `file_replace`, `file_replace_all`, `setup`, `shell`, `shell_background`, `stats`, and `status`. Behavior is unchanged: every read already used the comma-ok form, which degrades identically against a nil map.

### build

- **(go.mod)** `github.com/mark3labs/mcp-go` v0.18.0 -> v0.57.0, `modernc.org/sqlite` v1.50.1 -> v1.54.0, plus transitive bumps — via the weekly `update-dependencies-go` workflow.

## [0.6.1](https://github.com/rthomazel/mcp/pull/29) fix: shell command expansion — cd-prefix parsing, && chain splitting

### fix

- [`f5dd701`](https://github.com/rthomazel/mcp/commit/f5dd701) **(handlers/shell)** `expandCommands` pipeline — new pre-execution pass applied to every `shell` call. Two transformations compose in order: (1) `parseCWD` strips a leading `cd PATH &&` prefix and uses the path as `cmd.Dir` when no explicit `cwd` was given; (2) `splitOnAndAnd` breaks unquoted `&&` chains into independent commands, each producing its own `<command index="N">` block with a separate exit code, stdout, and stderr. Both are behavioral changes: chains previously short-circuited on failure now always run to completion.
- [`e563e44`](https://github.com/rthomazel/mcp/commit/e563e44) **(handlers/shell)** subshell and backtick safety in `splitOnAndAnd` — `$( ... )` subshells (tracked by depth counter) and backtick regions are treated as opaque; `&&` inside them is never a split point.
- [`f5dd701`](https://github.com/rthomazel/mcp/commit/f5dd701) **(handlers/shell)** `hint` field in metadata — when either transformation fires, a `hint:` line is appended to the `<metadata>` block nudging the agent toward using `cwd=` and array items on subsequent calls.

### docs

- [`f5dd701`](https://github.com/rthomazel/mcp/commit/f5dd701) **(main)** tool description updates — `shell` description and both parameter descriptions are now prescriptive: prefer separate array items over `&&` chains; use `cwd=` instead of embedding `cd /path &&`; notes that `&&` chains are auto-split.

### test

- [`f5dd701`](https://github.com/rthomazel/mcp/commit/f5dd701) **(handlers/shell)** `shell_test.go` — 15 table-driven cases covering `parseCWD` (plain prefix, multi-segment chain, no-op, quoted and spaced paths) and `splitOnAndAnd` (two- and three-part chains, `2>&1` redirects, single/double-quoted protection, escaped quotes, subshell and backtick passthrough, empty input, single `&`).

## [0.6.0](https://github.com/rthomazel/bench-mcp/pull/21) feat: tool-call statistics

### feat

- [`714cd85`](https://github.com/rthomazel/bench-mcp/commit/714cd85) **(stats)** `stats` tool — new MCP tool returning a formatted summary of tool-call history from a local SQLite database. Accepts an optional `days` parameter (default 30, `0` = all time). Output includes per-tool call counts, avg and p95 durations, and a top-commands table. Commands with p95 > `BENCH_MCP_TIMEOUT × 0.5` are flagged with `← consider shell_background`.
- [`714cd85`](https://github.com/rthomazel/bench-mcp/commit/714cd85) **(internal/stats)** command processing pipeline — raw shell commands are passed through four destructive passes before storage: redaction (env var assignments, flag values, URL credentials, Bearer tokens, JWTs, PEM blocks, UUIDs, long hex strings, emails, public IPs, user-defined patterns), structural normalization (heredocs, herestrings, inline scripts, Python blocks, subshells, process substitutions), long-token normalization (tokens > 80B), and base_cmd extraction. SHA-256 hash computed post-pipeline; same command with different secret values hashes identically.
- [`714cd85`](https://github.com/rthomazel/bench-mcp/commit/714cd85) **(internal/stats)** AES-256-GCM encrypted command storage — when the `bench_mcp_stats_encryption_key_v1` Docker Secret is present, the post-pipeline redacted command is encrypted and stored in `cmd_encrypted` using a per-row random nonce. Envelope format: `v1:<b64nonce>:<b64ct+tag>`. Absent key = hash-only mode.
- [`714cd85`](https://github.com/rthomazel/bench-mcp/commit/714cd85) **(internal/stats)** user-defined redaction patterns — `BENCH_MCP_STATS_REDACT_PATTERNS` env var accepts newline-separated Go regexes. Matches emit `[USER REDACTED]`, distinct from built-in redactions.
- [`714cd85`](https://github.com/rthomazel/bench-mcp/commit/714cd85) **(internal/stats)** async write queue — all DB inserts are fire-and-forget via a buffered channel (cap 256) drained by a single goroutine. Dropped records are logged. `Handler.Close()` drains up to 1 minute on shutdown.

### refactor

- [`714cd85`](https://github.com/rthomazel/bench-mcp/commit/714cd85) **(handlers)** `Handler.Close()` — new shutdown method flushes the stats write queue and closes the SQLite connection. Called via `defer` in `main`.
- [`714cd85`](https://github.com/rthomazel/bench-mcp/commit/714cd85) **(handlers)** stats recording on all tool calls — every handler records a `ToolCall` row: `shell`/`shell_background`/`setup` record command, exit code, cwd, job ID; `file_replace`/`file_replace_all` record path, replacement count, per-item byte counts; `context`/`status`/`stats` record duration only.

### build

- [`714cd85`](https://github.com/rthomazel/bench-mcp/commit/714cd85) **(go.mod)** new dependencies — `modernc.org/sqlite` (pure-Go SQLite, no CGo), `golang-migrate/migrate/v4` (schema migrations), `google/uuid` (row IDs).

### docs

- [`ad39308`](https://github.com/rthomazel/bench-mcp/commit/ad39308) **(doc)** `doc/stats-design.md` — full design document covering schema, pipeline passes, redaction rules, encryption, configuration, and example queries. `doc/ideas.md` gains a `stats table storage optimization` entry.

## [0.5.0](https://github.com/rthomazel/bench-mcp/pull/18) refactor: rebrand to bench-mcp, rename shell tools

### refactor

- [`12a6992`](https://github.com/rthomazel/bench-mcp/commit/12a6992) **(project)** renamed jail-mcp → bench-mcp — module path, binary name, env vars (`JAIL_MCP_*` → `BENCH_MCP_*`), Docker image, named volumes, path snapshot file, and all internal strings updated throughout.
- [`dbe0b4f`](https://github.com/rthomazel/bench-mcp/commit/dbe0b4f) **(handlers)** `exec_sync` → `shell`, `exec_background` → `shell_background` — tool names, handler method names (`HandleExec` → `HandleShell`, `HandleExecBackground` → `HandleShellBackground`), source files (`exec_sync.go` → `shell.go`, `exec_background.go` → `shell_background.go`), and all doc references updated. Fixes stale `exec_status` reference in `shell_background` tool description.
- [`3fcea7d`](https://github.com/rthomazel/bench-mcp/commit/3fcea7d) **(go.mod)** Go 1.25 → 1.26.3 — `go.mod`, Dockerfile builder stage, and `.tool-versions` all updated.

### docs

- [`f93e7b0`](https://github.com/rthomazel/bench-mcp/commit/f93e7b0) **(README)** full overhaul — tagline updated to "Give your AI agent a real workbench"; `file_replace` and `file_replace_all` added to tools table; setup section rewritten to cover mise, dependencies, and custom scripts separately; agent prompt example updated to use `shell`/`shell_background` and `file_replace`; persistence section simplified; license corrected to BSD-3.

### misc

- [`2ec8ac9`](https://github.com/rthomazel/bench-mcp/commit/2ec8ac9) **(internal)** copy corrections — `doc.go` package comments corrected (`fileops` → `file`, `xmlutil` → `xml`); `partialMatchDiagnostic` error message improved to "check unusual characters and encoding"; `strings.SplitSeq` replaces `strings.Split` in `FirstNonEmptyLine` to avoid allocating the full slice; `max`/`min` builtins replace manual clamp patterns in `Excerpt`/`ExcerptRange`.
- [`926fbf8`](https://github.com/rthomazel/bench-mcp/commit/926fbf8) **(internal/file)** gofumpt — spacing around arithmetic operators in `max`/`min` calls.

## [0.4.0](https://github.com/rthomazel/bench-mcp/pull/20) feat: file_replace and file_replace_all tools

### feat

- [`1c31132`](https://github.com/rthomazel/bench-mcp/commit/1c31132) **(handlers)** `file_replace` — find and replace unique substrings in a file; accepts a batch of find/replace pairs; fail-fast pre-pass validates all items against original content before any write; rich diagnostics for zero and multi-match cases including partial first-line hints, char positions, and line context; `line_number` narrows ambiguous matches; overlap detection across items; returns unified diff.
- [`1c31132`](https://github.com/rthomazel/bench-mcp/commit/1c31132) **(handlers)** `file_replace_all` — replace every occurrence of a substring; optional `start_line`/`end_line` scope with full-containment semantics; same diagnostic quality as `file_replace`; returns unified diff.
- [`1c31132`](https://github.com/rthomazel/bench-mcp/commit/1c31132) **(config)** `BENCH_MCP_EDIT_MAX_LINES` and `BENCH_MCP_MAX_CANDIDATES` — configurable replace line-limit (default 50) and diagnostic candidate cap (default 5).

### refactor

- [`c0afc90`](https://github.com/rthomazel/bench-mcp/commit/c0afc90) **(internal/file)** shared file-editing helpers — `Match`, `FindMatches`, `CountLines`, `CountNewlines`, `FirstNonEmptyLine`, `Excerpt`, `ExcerptRange`, `ComputeDiff` (Myers diff via hexops/gotextdiff), `AtomicWrite`, `AcquireLock`/`ReleaseLock` (ref-counted per-file mutex).
- [`c0afc90`](https://github.com/rthomazel/bench-mcp/commit/c0afc90) **(internal/xml)** `Builder`, `OpenTag`/`CloseTag`/`Tag` moved from `handlers/xml.go` to `internal/xml`; `ParseStringSlice` moved to `internal/params.go`. Handlers package now contains only handler files.
- [`fb5df0d`](https://github.com/rthomazel/bench-mcp/commit/fb5df0d) **(handlers)** `file_edit.go` — `openFileForEdit`, `(*editedFile).commit`, `validateFindReplace`, `partialMatchDiagnostic`, `zeroMatchError`, `multiMatchError` extracted as shared helpers used by both handlers; eliminates ~130 lines of duplication.

## [0.3.5] feat: signed commits

### feat

- [`ab4e457`](https://github.com/rthomazel/bench-mcp/commit/ab4e457) **(bin/setup)** GPG signing — `setup_gpg_signing` imports the key from `$GPG_PRIVATE_KEY` (base64-encoded), configures `commit.gpgsign`, `user.signingkey`, and optionally wraps `gpg` with a passphrase for non-interactive signing.
- [`a584364`](https://github.com/rthomazel/bench-mcp/commit/a584364) **(bin/jailmcphttp)** `--pass-environment` — mcp-proxy now forwards its full environment to the bench-mcp subprocess, allowing secrets promoted by the entrypoint to reach agent-run scripts.

### misc

- [`4828461`](https://github.com/rthomazel/bench-mcp/commit/4828461) **(bin/setup)** removed GITHUB_TOKEN / toolchain / prettier logic — bench-mcp has no private dependencies, so the agent/human branch split is unnecessary. setup now only configures GPG signing.

## [0.3.4](https://github.com/rthomazel/bench-mcp/pull/10) fix: array items schema and arm64 build

### fix

- [`5e1a8f5`](https://github.com/rthomazel/bench-mcp/commit/5e1a8f5) **(main)** array `items` schema — all array-typed tool parameters (`commands`, `job_ids`, `paths`) were missing an `items` field in their JSON Schema definition. OpenAI and Google Gemini reject tool schemas without it, returning a 400. Added `mcp.Items` with `{"type": "string"}` to each.
- [`5e1a8f5`](https://github.com/rthomazel/bench-mcp/commit/5e1a8f5) **(workflows)** arm64 docker build — release workflow was missing `docker/setup-qemu-action` before buildx. Without QEMU binfmt handlers, arm64 images built on amd64 CI hosts may fail at the first `RUN` instruction with `exec /bin/sh: no such file or directory`.

### refactor

- [`5e1a8f5`](https://github.com/rthomazel/bench-mcp/commit/5e1a8f5) **(run)** build commands — `build` renamed to `build:go`; `build:docker` removed and replaced with `build:amd64` and `build:arm64` for explicit single-arch local builds. Shared logic extracted to a `build_arch()` helper.

## [0.3.3](https://github.com/rthomazel/bench-mcp/pull/9) feat: configurable home and mise directories

### feat

- [`3dfdb19`](https://github.com/rthomazel/bench-mcp/commit/3dfdb19) **(config)** `BENCH_MCP_HOME` — new env variable controlling the base directory for the path snapshot file and the persistent-install note in context output. Defaults to `$HOME` via `os.UserHomeDir()`, so root users are unaffected. Non-root users or custom setups can override without touching the image.
- [`546d8f3`](https://github.com/rthomazel/bench-mcp/commit/546d8f3) **(config)** `BENCH_MCP_MISE_DIR` — new env variable for the mise mount directory. Defaults to `/mise`. Used to derive the shims path prepended to `$PATH` on startup and to identify the mise volume as persistent in context output. `snapshotFile` restored as a package-level const in `pathsnapshot`.

## [0.3.2](https://github.com/rthomazel/bench-mcp/pull/8) feat: SSE mode with mcp-proxy wrapper

### feat

- [`07feac8`](https://github.com/rthomazel/bench-mcp/commit/07feac8) **(docker)** mcp-proxy transport — `mcp-proxy` added to the image alongside `mcpo`. `bin/jailmcphttp` now dispatches across three modes via `BENCH_MCP_TRANSPORT`: `mcpo` (OpenAI-compatible REST), `mcp-proxy` (native MCP/SSE), and stdio (default). `BENCH_MCP_HTTP=true` remains supported as a legacy alias for `mcpo`. sample compose file updated to default to `mcp-proxy`.

### docs

- [`07feac8`](https://github.com/rthomazel/bench-mcp/commit/07feac8) `BENCH_MCP_TRANSPORT` added to config reference — documents the new variable and its accepted values. README updated with setup overview and refined known client bug instructions.

### misc

- [`07feac8`](https://github.com/rthomazel/bench-mcp/commit/07feac8) **(run)** `format:others` command — runs prettier on non-Go files (JSON, YAML, Markdown).

## [0.3.1](https://github.com/rthomazel/bench-mcp/pull/7) fix: arm64 release support

### fix

- [`79b82fa`](https://github.com/rthomazel/bench-mcp/commit/79b82fa) **(workflows)** arm64 release — release workflow gains `docker/setup-buildx-action` and `platforms: linux/amd64,linux/arm64`. local `build:docker` command updated to use `docker buildx build` with the same platform flags.

## [0.3](https://github.com/rthomazel/bench-mcp/pull/6) feat: volumes, multi-command, and context improvements

### feat

- [`e7c0c03`](https://github.com/rthomazel/bench-mcp/commit/e7c0c03) **(internal/pathsnapshot)** auto-detect binaries in path — context now diffs PATH entries and reports tools discovered at runtime, so agents see what's available without manual inspection.
- [`f0c3ede`](https://github.com/rthomazel/bench-mcp/commit/f0c3ede) **(handlers)** multiple commands in exec and background — `exec_sync` and `exec_background` now accept an array of commands, running each in sequence and returning per-command results.
- [`e77006a`](https://github.com/rthomazel/bench-mcp/commit/e77006a) **(handlers)** multiple jobs in status — `status` accepts an array of job IDs and returns results for all of them in one call.
- [`eab80dc`](https://github.com/rthomazel/bench-mcp/commit/eab80dc) **(docker)** volumes — compose configuration gains named volume support for persisting data across container restarts.

### refactor

- [`00226b6`](https://github.com/rthomazel/bench-mcp/commit/00226b6) **(handlers/context)** remove mise shims — dedicated mise shims block removed from context output; shims are already covered by the auto-detected path entries.
- [`a2a9ca1`](https://github.com/rthomazel/bench-mcp/commit/a2a9ca1) **(handlers/context)** show persistent volumes — volumes backed by persistent mounts are now labeled `persistent` in context output instead of `rw`.

### docs

- [`64c9e5e`](https://github.com/rthomazel/bench-mcp/commit/64c9e5e) update volume persistence instructions — clarified how to persist tools and files across ephemeral container sessions.

### misc

- [`984c37b`](https://github.com/rthomazel/bench-mcp/commit/984c37b) short curl version — curl version string trimmed to `curl x.x.x` to reduce noise in context output.
- [`cb0e14b`](https://github.com/rthomazel/bench-mcp/commit/cb0e14b) **(docker)** update volume docs.
- [`8346e8b`](https://github.com/rthomazel/bench-mcp/commit/8346e8b) **(run)** remove publish command.

## [0.2.2](https://github.com/rthomazel/bench-mcp/pull/5) feat: hidden paths & context improvements

### feat

- [`8861fe9`](https://github.com/rthomazel/bench-mcp/commit/8861fe9) **(docker)** hidden paths — volume mounts can shadow files or directories inside a project to hide them from the agent. mount `/dev/null` over a file or an empty host directory over a subdirectory; mount order in the compose file determines precedence.
- [`2acf59e`](https://github.com/rthomazel/bench-mcp/commit/2acf59e) **(run)** add publish script — `run` gains a `publish` command for tagging and pushing new builds.
- [`e651fc1`](https://github.com/rthomazel/bench-mcp/commit/e651fc1) **(handlers/context)** mise shims block, path — `context` now reports the mise shims directory and includes it in the returned `path`, so agents can verify tool availability without manual inspection.

### fix

- [`89528dd`](https://github.com/rthomazel/bench-mcp/commit/89528dd) **(mise)** add shims to path at server start — mise shims are injected into `PATH` when the server starts, making agent-installed tools immediately available to all commands.

### refactor

- [`b58eeec`](https://github.com/rthomazel/bench-mcp/commit/b58eeec) **(handlers)** builder WriteString — handler output construction switched to `WriteString` for consistency.
- [`c32f73c`](https://github.com/rthomazel/bench-mcp/commit/c32f73c) **(handlers)** plain text output — handlers emit plain text instead of structured markup, simplifying agent parsing.

### build

- [`e8d40bc`](https://github.com/rthomazel/bench-mcp/commit/e8d40bc) improve version string — version now embeds commit hash and build timestamp for clearer traceability.

### docs

- [`7e709ad`](https://github.com/rthomazel/bench-mcp/commit/7e709ad) update docs — README updated with hidden mounts documentation and known bugs section covering tool discovery failure after server update.
- [`571cae0`](https://github.com/rthomazel/bench-mcp/commit/571cae0) update ideas.

### misc

- [`0c1faf9`](https://github.com/rthomazel/bench-mcp/commit/0c1faf9) change module name.
- [`cb7a321`](https://github.com/rthomazel/bench-mcp/commit/cb7a321) **(context)** remove go and node from response — trimmed unused fields to reduce noise.

## [0.2.1](https://github.com/rthomazel/bench-mcp/pull/4) feat: http mode & runtime improvements

### features

- **http mode** — new optional HTTP/SSE transport alongside stdio. `bin/jailmcphttp` helper script and `docker-compose-http-sample.yml` added for running the server over HTTP.
- **jujutsu in container** — `jj` binary installed in the runtime image, enabling agents to use jj commands inside the container.
- **setup script support** — `setup` tool now discovers and sources a `setup.sh` (or equivalent at `setup`, `bin/setup`, `script/setup`, `scripts/setup`, `scripts/setup.sh`) before running manifest install commands.
- **version in context** — `context` tool now returns the server build version.

### fixes

- **dockerfile** — fixed jj archive extraction (member path is `./jj`, requires `--strip-components=1`).
- **setup race** — fixed a race condition between concurrent setup jobs sharing output buffers.
- **setup tag & command** — corrected `go install tool` invocation and run script image tagging.

### improvements

- **tool descriptions** — updated `exec_sync` and `exec_background` descriptions to better guide agents on when to use each.
- **CI** — added `release.yml` workflow to push the image to `ghcr.io` on tag push.
- **compose sample** — renamed `docker-compose.sample.yml` → `docker-compose-sample.yml` for consistency; updated to reference the locally built image.
- **docs** — added `doc/architecture.md`, `doc/config.md`; updated `CLAUDE.md` to be agent-directives-only.

## [0.2.0](https://github.com/rthomazel/bench-mcp/pull/3) feat(handlers): setup

### features

- **`setup`** — new tool that installs dependencies for given project paths in parallel. detects supported manifests (`.tool-versions`, `go.mod`, `yarn.lock`, `package.json`, `requirements.txt`, `pyproject.toml`, `Gemfile`, `Cargo.toml`, `mix.exs`) and runs the appropriate install commands.

### improvements

- **Go tool directive** — migrated from `tools.go` pattern to Go 1.24 `tool` directive in `go.mod`. tools are now declared with `go get -tool` and run via `go tool`. `tools.go` removed.
- **`go install tool`** — setup appends `go install tool` to the `go mod download` step. safe when no tools are declared (exits 0 with a warning).

## [0.1.0](https://github.com/rthomazel/bench-mcp/pull/2) feat(handlers): add exec background and status

### features

- **`exec_background`** — run long-running commands without blocking. returns a `job_id` immediately. background jobs have a separate timeout (`BENCH_MCP_BACKGROUND_TIMEOUT`, default 5m).
- **`exec_status`** — poll a background job for state, stdout, stderr, exit code, and duration.
- **`exec_sync`** — renamed from `shell_exec`.
- **context** — returns `shell_exec_timeout` so agents know the sync timeout upfront.

### improvements

- **dynamic mounts** — `context` no longer hardcodes `/projects`. reads `/proc/mounts` and reports all user-mounted volumes regardless of mount location.
- **Go tools** — `godotenv` and `gofumpt` pinned in `tools.go` and installed from the module graph at docker build time. tool versions stay in sync with the project.
- **Go runtime** — container installs Go 1.25 from upstream instead of the stale apt package.
- **CI** — `pr.yml` workflow runs build, test, lint, and go mod tidy check on every PR to main.

### fixes

- logs go to stderr only; removed log file path from context output.
- fixed dockerfile GOPATH for alpine builder stage (`/go/bin` not `/root/go/bin`).

### docs

- `doc/ideas.md` — planned features: setup tool, language version management, concurrent context, per-command timeout, command stats.
- `doc/tools.md` — documents the `tools.go` pattern; projects bring their own tool versions, container picks them up at build time.
- `changelog.md` — this file.
