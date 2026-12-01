# Vars

## version = "local"

Set at build time through linker flags.

# Functions

## main()

Run run() with serve.Main: on error print the fatal message to stderr and exit with status 1.

## run() error

1. Set up logging with serve.SetupLogging, which logs that "investments-br-mcp" is starting with its version.
2. Load the configuration with config.Load.
3. Open the store with postgres.Open, passing the stale limits of the configuration, and defer its cleanup.
4. Apply pending migrations with migrate.
5. Build the Central Bank client, the rates job over the store, its updates log, the client, the history start and the market timezone, and a scheduler in that timezone with the rates task at the configured run times; start the scheduler in a goroutine that stops when the process shuts down, and log at info level that the rates job is enabled.
6. Serve over stdio with serve.Stdio as "investments-br-mcp" with version, registering no tools yet and logging that at info level; the tools come with the MCP surface stage.

#### Errors

- **2.** if loading fails, return the wrapped error.
- **3.** if opening fails, return the wrapped error.
- **4.** if migrating fails, return the wrapped error.
- **5.** if the timezone does not load or the scheduler cannot be built, return the wrapped error.

---

## migrate(store) error

Apply the pending up migrations embedded from db/migrations over the store's own connection with pgdb.Migrate.
