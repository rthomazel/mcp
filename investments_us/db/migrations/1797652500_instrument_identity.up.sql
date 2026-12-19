-- Dated legal identities of an instrument: a merger or rename changes the name
-- and security identifiers while the holding, cost and price series carry on.
-- Identities form an append-only chain per instrument; the open one (valid_to
-- NULL) is the current identity.
CREATE TABLE instrument_identities (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    instrument_id INTEGER NOT NULL REFERENCES instruments (id) ON DELETE RESTRICT,
    name          TEXT NOT NULL,
    valid_from    DATE NOT NULL,
    -- Inclusive last day. NULL while current.
    valid_to      DATE NULL,
    note          TEXT NULL,
    CONSTRAINT instrument_identities_name CHECK (name <> ''),
    CONSTRAINT instrument_identities_period CHECK (valid_to IS NULL OR valid_to >= valid_from),
    -- With the single open identity below, this keeps one instrument's
    -- identities from overlapping: each is closed the day before the next opens.
    CONSTRAINT instrument_identities_start_key UNIQUE (instrument_id, valid_from)
);

CREATE UNIQUE INDEX instrument_identities_current_key
    ON instrument_identities (instrument_id) WHERE valid_to IS NULL;

CREATE TABLE instrument_identifiers (
    identity_id BIGINT NOT NULL REFERENCES instrument_identities (id) ON DELETE CASCADE,
    id_type     TEXT NOT NULL,
    value       TEXT NOT NULL,
    PRIMARY KEY (identity_id, id_type),
    -- Mirrors the Go normalization, to backstop manual inserts.
    CONSTRAINT instrument_identifiers_type CHECK (id_type IN ('CUSIP', 'ISIN', 'FIGI', 'SEDOL')),
    CONSTRAINT instrument_identifiers_value CHECK (value <> '' AND value = upper(btrim(value)))
);

-- Resolves a source identifier to its instrument and date. That one identifier
-- never belongs to two instruments in overlapping periods is checked by the
-- application under an advisory lock: an exclusion constraint would need the
-- btree_gist extension.
CREATE INDEX instrument_identifiers_lookup ON instrument_identifiers (id_type, value);
