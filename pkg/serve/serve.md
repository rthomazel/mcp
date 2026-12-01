# Functions

## SetupLogging(name string, version string)

Install a text slog handler on stderr at info level, then log at info level that name is starting, with the version. Called first, before the configuration is loaded, so a startup failure is always preceded by the version.

## Stdio(name string, version string, register func(*MCPServer)) error

1. Build the MCP server of the name and version.
2. Let register add its tools.
3. Serve over stdio.

#### Errors

- **3.** if serving fails, return the wrapped error.

## Main(run func() error)

Run run; on error print the fatal message to stderr and exit with status 1.
