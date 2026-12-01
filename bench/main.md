# Server entry point

The package wires the configuration, the tool server, and the stdio transport.

# Types

# Functions

## run() error

1. Install a text slog handler on stderr at info level, and log at info level that "bench-mcp" is starting with its version.
2. Load the configuration, and log at info level that it is loaded with its timeouts.
3. Prepend the mise shims and home bin to the PATH.
4. Install a panic recovery that logs and exits.
5. Diff the PATH snapshot.
6. Construct the handler and defer its close.
7. Build the server, registering every tool. Register file_insert with Handler.HandleFileInsert and file_delete with Handler.HandleFileDelete. Both require string path, integer line (minimum 1), and string anchor; optional boolean dry_run defaults to false. file_insert additionally requires string content (empty allowed); file_delete requires integer count (minimum 1). Descriptions explain first literal line-scoped anchor matching, empty-anchor start-of-line, unified diffs, and dry-run. Deletion description explicitly states Unicode code-point counting, cross-line deletion, EOF truncation, and successful EOF no-ops. Runtime parsing repeats schema validation.
8. Serve over stdio with the configured worker pool.

## shellCommandToolOptions(cfg, description) []mcp.ToolOption

1. Describe the command escaping rules.
2. Register the canonical commands parameter.
3. Register each configured alias.

#### Rationale

- The PATH prepends let agents discover mise-managed and ad-hoc tools without reinstalling.
- The worker pool size controls whether tool calls complete in submission order.
