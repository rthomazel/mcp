# Constants

longTimeout = 3 minutes, the deadline for the tools that call a provider or rewrite many rows: refresh_rates, refresh_prices, rebuild_snapshots and run_monitor.
dateDescription, limitText and instrumentText, the texts the parameter descriptions share.

# Types

## Stores

1. Instruments InstrumentStore
2. Ledger LedgerStore
3. Valuations ValuationStore
4. Prices PriceStore
5. Rates RateStore
6. Snapshots SnapshotStore
7. Updates updatelog.Store
8. Events Events

The stores the tools use, each the domain interface; the Postgres store implements the first six, and the updates log and the events outbox are their own.

## Events

GivenUp(ctx, limit), Expired(ctx, limit) and Remove(ctx, id): the part of the outbox the tools use, the events that need the operator and removing them.

## Runner

Run(ctx) error, a job that runs on demand: the rates job and the price job.

## Rebuilder

Rebuild(ctx, from, to) error, the snapshot job's rebuild.

## MonitorRunner

1. Names() []string
2. Run(ctx Context, name string, given Params, dryRun bool) (MonitorRun, error)

Runs a monitor on demand, the monitor package's Trigger. Names are the monitors the server has, sorted. A nil given means the caller gave no settings.

## Jobs

1. Rates Runner
2. Prices Runner
3. Snapshots Rebuilder
4. Monitors MonitorRunner

The jobs the tools start. The scheduler runs the same jobs at their times; each logs its own update.

## Handler

1. stores Stores
2. jobs Jobs
3. location Location, the market timezone, which names today's date
4. queryTimeout Duration, from the configuration, the deadline for every tool that is not long
5. clock func() Time, time.Now, replaced in tests
6. foreign ForeignRates, the rates of the foreign currency; none until SetForeignRates, and the tools answer in BRL alone

The MCP tool layer. It holds no state beyond its dependencies and depends on the domain interfaces, never on the Postgres implementation. Instruments are named by id in every tool.

# Functions

## New(stores Stores, jobs Jobs, location Location, queryTimeout Duration) \*Handler

Build a Handler.

## Handler.SetForeignRates(rates ForeignRates)

Give the tools the rates of the foreign currency (foreign.md).

## Handler.Register(server \*MCPServer)

Add the tools to server with the description, parameters and hints of the tools spec: registry and ledger (add_instrument, list_instruments, add_transaction, list_transactions, list_lots), values (get_portfolio, record_value, get_snapshots, rebuild_snapshots), market data (get_prices, record_price, get_rates, record_rate, refresh_rates, refresh_prices) and operations (list_updates, get_status, remove_event, and run_monitor when the jobs have a MonitorRunner). Descriptions follow the US server: plain dense sentences without markdown that lead with what the tool does, state the return shape, say which failures leave nothing written and point to the related tool for the next step. Parameter descriptions give the format and what absence means, start with Optional when they are, and use enums and minimums instead of prose. Reads carry the read-only hint; rebuild_snapshots and remove_event carry the destructive hint, remove_event not the idempotent one; the refreshes, the rebuild, run_monitor and the record tools for values, prices and rates carry the idempotent hint.

## Handler.today() Date

The current date in the market timezone, at midnight UTC.

## Handler.withTimeout(ctx Context, long bool) (Context, CancelFunc)

Derive ctx with the long timeout when long, the query timeout otherwise.

## Handler.failure(ctx Context, tool string, err error) \*CallToolResult

Turn an error into a tool error with mcptool.Failure: invalid input, an unknown instrument, a taken ticker or fund key and a lot that would go negative, an event that does not exist or cannot be removed carry their message and are not logged; a timeout is reported without detail; anything else is logged and hidden behind the internal error text.

## instrumentID(req) (int, error)

Read the required instrument_id, 1 or more.

#### Errors

- ErrInvalidInput, naming the parameter.

## optionalInstrumentID(req) (\*int, error)

Read an optional instrument_id, nil when absent.

#### Errors

- ErrInvalidInput, for a negative id.

## text(req, name) string

Read an optional string, trimmed.

## decimalText(req, name) Decimal

Read an optional decimal parameter, trimmed. Clients send a decimal as text or as a JSON number, and a number is written in plain notation, never with an exponent.

## requireDecimal(req, name) (Decimal, error)

decimalText, and ErrInvalidInput naming the parameter when it is empty.

## requireString, requireDate, optionalDate, jsonResult

Delegate to RequireString, RequireDate, OptionalDate and JSONResult in pkg/mcptool; see its model.
