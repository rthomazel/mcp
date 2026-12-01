# Vars

## version = "local"

Set at build time through linker flags.

# Functions

## main()

Run run() with serve.Main: on error print the fatal message to stderr and exit with status 1.

## run() error

1. Set up logging with serve.SetupLogging, which logs that "investments-br-mcp" is starting with its version.
2. Load the configuration with config.Load.
3. Open the store with postgres.Open and defer its cleanup.
4. Apply pending migrations with migrate.
5. Serve over stdio with serve.Stdio as "investments-br-mcp" with version, registering no tools yet and logging that at info level; the tools come with the MCP surface stage.

#### Errors

- **2.** if loading fails, return the wrapped error.
- **3.** if opening fails, return the wrapped error.
- **4.** if migrating fails, return the wrapped error.

---

## migrate(store) error

Apply the pending up migrations embedded from db/migrations over the store's own connection with pgdb.Migrate.
