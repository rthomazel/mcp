-- Adds the CRYPTO instrument type. See spc/crypto/spec.md.
--
-- A crypto instrument's symbol is the provider's USD pair, such as BTCUSD, and
-- its exchange is the fixed label CRYPTO, which the check below backstops for
-- manual inserts the way the Go validation does.
ALTER TABLE instruments DROP CONSTRAINT instruments_type;
ALTER TABLE instruments
    ADD CONSTRAINT instruments_type
        CHECK (instrument_type IN ('STOCK', 'ETF', 'FUND', 'OTHER', 'CRYPTO'));

ALTER TABLE instruments
    ADD CONSTRAINT instruments_crypto_exchange
        CHECK (instrument_type <> 'CRYPTO' OR exchange = 'CRYPTO');
