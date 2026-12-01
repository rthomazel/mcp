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
5. Build the Central Bank client and the rates job over the store, its updates log, the client, the history start and the market timezone; build the brapi client with the configured token, the CVM client and the price job over the store, its updates log, the two clients and the market timezone.
6. Build a scheduler in the market timezone with the rates task and the price task at their configured run times; start it in a goroutine that stops when the process shuts down, and log at info level that each job is enabled.
7. Serve over stdio with serve.Stdio as "investments-br-mcp" with version, registering no tools yet and logging that at info level; the tools come with the MCP surface stage.

#### Errors

- **2.** if loading fails, return the wrapped error.
- **3.** if opening fails, return the wrapped error.
- **4.** if migrating fails, return the wrapped error.
- **5, 6.** if the timezone does not load, the brapi client cannot be built or the scheduler cannot be built, return the wrapped error.

---

## migrate(store) error

Apply the pending up migrations embedded from db/migrations over the store's own connection with pgdb.Migrate.
