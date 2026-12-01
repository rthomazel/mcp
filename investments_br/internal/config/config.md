# Types

## Config

1. DSN string
2. MarketTimezone string, the IANA zone of the B3 trading day, used to name today's date

Every tunable has a default, so only the DSN is required. The defaults live here and nowhere else; the packages that use a value take it as a parameter and hold no default. Later stages add their settings here.

# Functions

## Defaults() Config

Return the configuration with every default and no required value: MarketTimezone America/Sao_Paulo. Tests use it to get the same values the server runs with.

## Load() (\*Config, error)

1. Start from Defaults.
2. Read INVESTMENTS_BR_MCP_DSN.
3. Read INVESTMENTS_BR_MCP_MARKET_TIMEZONE, optional.
4. Check the timezone is known.

#### Errors

- **2.** if the DSN is empty, return an error naming the variable.
- **4.** if the timezone is unknown, return the wrapped error naming the variable.
