# Constants

InstrumentStock = "STOCK"
InstrumentETF = "ETF"
InstrumentFund = "FUND"
InstrumentOther = "OTHER"
InstrumentCrypto = "CRYPTO"

ExchangeCrypto = "CRYPTO", the exchange of every crypto instrument, which has no listing venue.

currencyUSD = "USD", the only supported currency.

# Types

## Instrument

1. ID int
2. Symbol string
3. Exchange string
4. Name string
5. Currency string
6. InstrumentType string
7. Identifiers []Identifier

Identifiers are those of the instrument's current identity (see identity.md); only ListInstruments fills them, and registration ignores them. Name always follows the current identity once one is recorded.

An Instrument also serves as a draft that is not yet saved: its ID is ignored and assigned on insert. Implementations name such variables draft.

# Functions

## Instrument.Normalize() Instrument

Trim all fields; upper-case symbol, exchange, currency and instrument type.

## Instrument.Validate() error

1. if symbol, exchange or name is empty, return ErrInvalidInput.
2. if currency is not currencyUSD, return ErrInvalidInput.
3. if instrument type is not one of the Instrument constants, return ErrInvalidInput.
4. if instrument type is InstrumentCrypto and exchange is not ExchangeCrypto, return ErrInvalidInput.
5. Return nil.

Call Normalize first; Validate does not normalize. Both ignore the ID.
A crypto instrument's symbol is the provider's USD pair, such as BTCUSD; the provider adapts its case.
