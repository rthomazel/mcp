# Vars

## version = "local"

Set at build time through linker flags.

# Functions

## main()

Run run() with serve.Main: on error print the fatal message to stderr and exit with status 1.

## run() error

1. Set up logging with serve.SetupLogging, which logs that "investments-br-mcp" is starting with its version.
2. Load the configuration with config.Load.
3. Load the tax rules with loadTaxRules, then open the store with postgres.Open, passing the stale limits, the tax rules and the outbox policy, and defer its cleanup.
4. Apply pending migrations with migrate.
5. Build the Central Bank client and the rates job over the store, its updates log, the client, the history start and the market timezone; build the brapi client with the configured token, the CVM client and the price job over the store, its updates log, the two clients and the market timezone; build the snapshot job over the store (as valuations and snapshots), its updates log, the lookback and the market timezone.
6. Build the Tiingo client when there is a key, and the foreign currency source over it; build the monitors, snapshot incomplete, data run failed, price target, price volatility, instrument drawdown, recovery and all-time high, instrument performance, portfolio movement, portfolio drawdown, recovery and all-time high, and allocation drift, holding maturity, holding coupon due, report stale and tax band step, and the loader of the monitors file. Build a scheduler in the market timezone with the rates, price and snapshot tasks at their configured run times and one task per monitor at the monitors run time; start it in a goroutine that stops when the process shuts down. Build the renderers once, and the notification source over the notifications file, the renderers and the Telegram token, and the outbox worker over the store's events; start it the same way. Log at info level that each job, the monitors and the foreign currency are enabled.
7. Build the trigger of the monitors over the monitors file and the renderers, and the tool layer with handlers.New over the store as every domain store, the updates log, the rates and price jobs, the snapshot job and the trigger, the market timezone and the query timeout; serve over stdio with serve.Stdio as "investments-br-mcp" with version, registering its tools.

#### Errors

- **2.** if loading fails, return the wrapped error.
- **3.** if the tax rules cannot be loaded or opening fails, return the wrapped error.
- **4.** if migrating fails, return the wrapped error.
- **5, 6.** if the timezone does not load, the brapi client cannot be built or the scheduler cannot be built, return the wrapped error.

---

## migrate(store) error

Apply the pending up migrations embedded from db/migrations over the store's own connection with pgdb.Migrate.

---

## loadTaxRules(path string) (TaxRules, error)

Return the default tax rules when no path is named; otherwise open the file and parse it with domain.ParseTaxRules.

#### Errors

- return the wrapped error when the file cannot be opened, or the parse error.
