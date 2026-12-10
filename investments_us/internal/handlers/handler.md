# Constants

longTimeout = 3 minutes, the deadline for tools that call the provider, rewrite many rows or run a monitor: add_instrument, refresh_prices, rebuild_snapshots and run_monitor.
internalErrorText = "internal error, see the server logs".

# Types

## Handler

1. store domain.GenericStore, the generic store, taken from stores
2. stores domain.Stores
3. refresher *marketdata.PriceRefresher
4. queryTimeout Duration, from the configuration, the deadline for every other tool
5. monitors monitortool.Runner, nil until SetMonitorRunner

The MCP tool layer. It holds no state beyond its dependencies and depends on the domain stores, never on the Postgres implementation.

# Functions

## New(stores domain.Stores, refresher *marketdata.PriceRefresher, queryTimeout Duration) *Handler

Build a Handler.

## Handler.SetMonitorRunner(runner monitortool.Runner)

Keep the runner of monitors on demand, the monitor package's Trigger. A setter, like the sibling server's, so New and the existing callers do not change.

## Handler.Register(server *MCPServer)

Add the tools to server, each with the description, parameters and hints its model gives, bound to its handler method. Descriptions follow the sibling bench server: plain dense sentences without markdown that lead with exactly what the tool does, state the return shape, say which failures leave nothing written, and point to the related tool for the next step. Parameter descriptions give the format and what absence means, start with Optional when they are, and use schema constraints such as enums and minimums instead of prose. Read tools, including list_updates, list_cash_transactions, get_cash, get_status and get_value_history, carry the read-only hint; rebuild_snapshots and remove_event carry the destructive hint; refresh_prices and rebuild_snapshots carry the idempotent hint. When a monitor runner was set, add run_monitor from pkg/monitortool, its enum the runner's names, handled with longTimeout: not read-only, not destructive, idempotent. Without a runner the tool is not registered.

## Handler.resolveInstrument(ctx Context, symbol string, exchange string) (domain.Instrument, error)

1. List the instruments through store.ListInstruments.
2. Keep those whose symbol equals the normalized symbol, and whose exchange equals the normalized exchange when one is given.
3. if exactly one remains, return it.

#### Errors

- **1.** return the wrapped error.

---

- **3.** if none remain, return ErrInstrumentNotFound naming the symbol.
- **3.1.** if several remain, return ErrInvalidInput naming the exchanges and asking for one.

The registry is small, so resolving in memory avoids a new store method. Callers refer to instruments by symbol, never by internal id.

## findInstrument(instruments []domain.Instrument, symbol string, exchange string) (domain.Instrument, error)

Match the normalized symbol, and the normalized exchange when one is given, among instruments, as in steps 2 and 3 of resolveInstrument.

## optionalInstrumentID(instruments []domain.Instrument, symbol string, exchange string) (*int, error)

Return nil when symbol is empty, otherwise the id of findInstrument. Used by the list tools, where the instrument is a filter and the instruments are already listed.

## indexInstruments(instruments []domain.Instrument) map[int]domain.Instrument

Index the instruments by id, so views can name an id's symbol, name and type.

## requireString, parseDate, requireDate, optionalDate, parseTimestamp, jsonResult

Delegate to RequireString, ParseDate, RequireDate, OptionalDate, ParseTimestamp and JSONResult in pkg/mcptool; see its model. internalErrorText and dateFormat are its InternalErrorText and DateFormat.

## Handler.failure(ctx Context, tool string, err error) *CallToolResult

Return mcptool.Failure with isCallerError as the extra predicate: the caller's to act on and not logged are, beyond the shared errors, ErrInstrumentNotFound, ErrInstrumentExists, a negative balance, ErrSnapshotIncomplete, ErrSnapshotExists, ErrSymbolNotFound and ErrRateLimited.

Tool errors are results with the error flag set, not Go errors, so the agent sees and can react to them. Messages never carry the provider credential: it travels only in a request header and no error built from a response includes request headers.

## Handler.withTimeout(ctx Context, long bool) (Context, CancelFunc)

Derive ctx with longTimeout when long, queryTimeout otherwise.
