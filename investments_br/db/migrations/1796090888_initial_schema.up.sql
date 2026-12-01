-- Initial schema for the Investments BR MCP, a BRL only sibling of the US server.
-- See investments_us/spc/brazil-portfolio/spec.md. DRAFT for the overlap study:
-- modelled on its own, then compared with the US schema in overlap.doc.md.
--
-- Conventions, shared with the US server:
--   * Money, quantities and rates are NUMERIC without precision limits.
--   * Classes, methods, event types and similar are plain TEXT, with no enum lists and
--     no format checks: the application validates them. CHECK constraints are kept for
--     numbers and for logic over numbers and dates.
--   * Migrations are versioned with a UNIX timestamp.
-- Different from the US server:
--   * One currency, BRL, so there is no currency column.
--   * Tax rules are configuration, not schema: tax_category only names the rule.
--   * Rules across tables, or that depend on a class or an event type, are the
--     application's: the schema backstops numbers within a row.

-- A holding. The class decides the terms recorded, the valuation method and the tax rule.
-- Cash at a digital bank is BANK_FIXED with no maturity; a debt is a LIABILITY.
CREATE TABLE instruments (
    id                    INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    class                 TEXT NOT NULL,
    name                  TEXT NOT NULL,
    valuation_method      TEXT NOT NULL,
    -- Key of the tax rule in the tax configuration. Not constrained to a list, so a
    -- rule can be added without a migration.
    tax_category          TEXT NOT NULL,
    -- Whether the rule was read from the holding's own documents or assumed from a
    -- similar one; UNKNOWN withholds the net value.
    tax_basis             TEXT NOT NULL,
    -- Listed instruments only.
    ticker                TEXT NULL,
    -- Funds, and pension plans valued by a fund quota. A class can have subclasses with
    -- their own quotas, so a fund is keyed by CNPJ and subclass.
    cnpj                  TEXT NULL,
    subclass              TEXT NULL,
    -- Funds only: the fund's own long or short term status, which drives its advance
    -- withholding rate. Not guaranteed by the fund, so it can change.
    maturity_class        TEXT NULL,
    -- Manual holdings: the index the value tracks, for display.
    reference             TEXT NULL,
    -- Liabilities only: the asset the debt was taken against.
    against_instrument_id INTEGER NULL REFERENCES instruments (id) ON DELETE RESTRICT
);

CREATE UNIQUE INDEX instruments_ticker_key ON instruments (ticker) WHERE ticker IS NOT NULL;
-- A fund appears once, per subclass.
CREATE UNIQUE INDEX instruments_fund_key
    ON instruments (cnpj, COALESCE(subclass, '')) WHERE cnpj IS NOT NULL;

-- Contract terms of an accrual holding, kept apart from the purchase: they drive the
-- coupons and the maturity, while the purchase yield on the lot drives the curve value.
-- Required by the application for every ACCRUAL instrument. Typed columns, not one
-- flexible column, because amounts and dates must stay exact for the SQL calculations.
CREATE TABLE accrual_terms (
    instrument_id    INTEGER PRIMARY KEY REFERENCES instruments (id) ON DELETE RESTRICT,
    -- CDI and SELIC pay index_percent of the index, plus spread_rate. IPCA pays the
    -- index plus spread_rate. FIXED pays spread_rate alone, a fixed annual rate.
    index_name       TEXT NOT NULL,
    -- Percent of the index; 100 means the index itself.
    index_percent    NUMERIC NOT NULL DEFAULT 100,
    -- Annual percent over the index, or the fixed rate.
    spread_rate      NUMERIC NOT NULL DEFAULT 0,
    issue_date       DATE NOT NULL,
    -- Null for holdings with daily liquidity, such as cash at a bank.
    maturity_date    DATE NULL,
    face_value       NUMERIC NULL,
    coupon_frequency TEXT NOT NULL DEFAULT 'NONE',
    -- Day of the month a coupon is due; a due date on a non business day moves to the
    -- next business day.
    coupon_day       SMALLINT NULL,
    amortization     TEXT NOT NULL DEFAULT 'BULLET',
    CONSTRAINT accrual_terms_percent CHECK (index_percent > 0),
    CONSTRAINT accrual_terms_spread CHECK (spread_rate >= 0),
    CONSTRAINT accrual_terms_dates CHECK (maturity_date IS NULL OR maturity_date > issue_date),
    CONSTRAINT accrual_terms_face CHECK (face_value IS NULL OR face_value > 0),
    CONSTRAINT accrual_terms_coupon_day CHECK (coupon_day IS NULL OR coupon_day BETWEEN 1 AND 31)
);

-- Append-only-by-default event ledger, like the US one. Corrections are administrative:
-- delete the bad row and insert the corrected one, then rebuild affected snapshots.
-- quantity_change is units (shares, fund quotas) and stays zero for holdings valued by
-- accrual or by manual value, whose principal is the cash amount.
-- Cash is not a separate ledger here: cash at a bank is an accrual holding, and every
-- cash_amount is the amount that moved against the holding.
CREATE TABLE transactions (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    instrument_id   INTEGER NOT NULL REFERENCES instruments (id) ON DELETE RESTRICT,
    -- The tax lot the event belongs to. Null on the event that opens a lot.
    lot_id          BIGINT NULL,
    event_type      TEXT NOT NULL,
    quantity_change NUMERIC NOT NULL DEFAULT 0,
    cash_amount     NUMERIC NOT NULL DEFAULT 0,
    -- Part of cash_amount that was a fee, never in addition to it, as in the US ledger.
    fee             NUMERIC NOT NULL DEFAULT 0,
    executed_at     TIMESTAMPTZ NOT NULL,
    -- Date the event economically applies to, supplied by the caller.
    effective_date  DATE NOT NULL,
    notes           TEXT NULL,
    -- Sign rules per event type, as a backstop to the application's validation. A type
    -- not listed is not checked here. PURCHASE and BORROW open a lot; the events that act
    -- on one must name it.
    CONSTRAINT transactions_purchase CHECK (
        event_type <> 'PURCHASE' OR (quantity_change >= 0 AND cash_amount < 0 AND lot_id IS NULL)),
    CONSTRAINT transactions_sale CHECK (
        event_type <> 'SALE' OR (quantity_change < 0 AND cash_amount > 0 AND lot_id IS NOT NULL)),
    CONSTRAINT transactions_redemption CHECK (
        event_type <> 'REDEMPTION' OR (quantity_change <= 0 AND cash_amount > 0 AND lot_id IS NOT NULL)),
    CONSTRAINT transactions_amortization CHECK (
        event_type <> 'AMORTIZATION' OR (quantity_change = 0 AND cash_amount > 0 AND lot_id IS NOT NULL)),
    -- Advance withholding on a fund: units fall, no cash moves.
    CONSTRAINT transactions_quota_cut CHECK (
        event_type <> 'QUOTA_CUT' OR (quantity_change < 0 AND cash_amount = 0 AND lot_id IS NOT NULL)),
    CONSTRAINT transactions_coupon CHECK (
        event_type <> 'COUPON' OR (quantity_change = 0 AND cash_amount > 0)),
    CONSTRAINT transactions_tax CHECK (
        event_type <> 'TAX' OR (quantity_change = 0 AND cash_amount < 0)),
    -- A liability: BORROW opens a lot of debt, REPAYMENT reduces it.
    CONSTRAINT transactions_borrow CHECK (
        event_type <> 'BORROW' OR (quantity_change = 0 AND cash_amount > 0 AND lot_id IS NULL)),
    CONSTRAINT transactions_repayment CHECK (
        event_type <> 'REPAYMENT' OR (quantity_change = 0 AND cash_amount < 0 AND lot_id IS NOT NULL)),
    -- The bound against cash_amount lives only here, since Go does no decimal arithmetic.
    CONSTRAINT transactions_fee CHECK (fee >= 0 AND fee <= abs(cash_amount))
);

-- A tax lot: one purchase with its own date and amount, because tax depends on how long
-- each investment has been held. Where the US server uses average cost, this keeps every
-- purchase apart. The opening event carries the date, the amount and the units.
CREATE TABLE lots (
    id                     BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    instrument_id          INTEGER NOT NULL REFERENCES instruments (id) ON DELETE RESTRICT,
    opening_transaction_id BIGINT NOT NULL UNIQUE REFERENCES transactions (id) ON DELETE RESTRICT,
    -- Annual percent yield at purchase, for a holding bought after issue; it drives the
    -- curve value, while the contract terms drive the coupons.
    yield_at_purchase      NUMERIC NULL,
    CONSTRAINT lots_id_instrument_key UNIQUE (id, instrument_id)
);

-- The lot must belong to the same instrument as the event.
ALTER TABLE transactions
    ADD CONSTRAINT transactions_lot_fk
    FOREIGN KEY (lot_id, instrument_id) REFERENCES lots (id, instrument_id) ON DELETE RESTRICT;

-- Chronological ledger order: effective date, then execution time, then id.
CREATE INDEX transactions_ledger_order
    ON transactions (instrument_id, effective_date, executed_at, id);
CREATE INDEX transactions_lot ON transactions (lot_id) WHERE lot_id IS NOT NULL;

-- Daily prices of listed instruments and daily quotas of funds. price is the real close
-- or quota, never an adjusted figure. Nothing else is stored: the brapi open is null for
-- the holding that matters, and the validation of purchase prices against the day range
-- needs only high and low.
CREATE TABLE prices (
    instrument_id   INTEGER NOT NULL REFERENCES instruments (id),
    date            DATE NOT NULL,
    price           NUMERIC NOT NULL CHECK (price > 0),
    high            NUMERIC NULL,
    low             NUMERIC NULL,
    volume          BIGINT NULL,
    -- A fund quota repeated from the day before, flagged rather than hidden.
    carried_forward BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (instrument_id, date),
    CONSTRAINT prices_range CHECK (
        (high IS NULL OR high >= price) AND (low IS NULL OR low <= price)
    )
);

-- Index rate history, one row per index per date. CDI and SELIC are daily percent per
-- business day. IPCA is the monthly percent, dated the first day of its month.
CREATE TABLE index_rates (
    index_name TEXT NOT NULL,
    date       DATE NOT NULL,
    value      NUMERIC NOT NULL,
    PRIMARY KEY (index_name, date)
);

-- Values the operator reported, with their date, for holdings that have no source and
-- for the curve and market pair of a credit security. Latest as of a date is the value
-- in use; one older than the staleness period is shown as stale.
CREATE TABLE reported_values (
    instrument_id INTEGER NOT NULL REFERENCES instruments (id),
    as_of         DATE NOT NULL,
    -- The curve value for a credit security, the reported value for a manual holding.
    gross_value   NUMERIC NOT NULL,
    -- What a sale would fetch, for credit securities sold before maturity.
    market_value  NUMERIC NULL,
    entered_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    notes         TEXT NULL,
    PRIMARY KEY (instrument_id, as_of)
);

-- Daily valuations, one row per holding per date, preserved as they were and never
-- recalculated implicitly. A snapshot date is all-or-nothing, as in the US server.
-- Only the holding total is stored; the tax by lot is computed when asked.
CREATE TABLE snapshots (
    date             DATE NOT NULL,
    instrument_id    INTEGER NOT NULL REFERENCES instruments (id),
    -- Copied from the instrument so the row stays true if the method is changed.
    valuation_method TEXT NOT NULL,
    -- Units held, for holdings valued by quote or quota.
    units            NUMERIC NULL,
    -- Negative for a liability.
    gross_value      NUMERIC NOT NULL,
    -- Estimated tax if redeemed on the date, and the value after it. Null when the
    -- tax rule is unknown or changed: the net is withheld, never guessed.
    estimated_tax    NUMERIC NULL,
    net_value        NUMERIC NULL,
    -- Credit securities: what a sale would fetch, beside the curve value.
    market_value     NUMERIC NULL,
    -- Date of the price, quota, rate or report the value rests on.
    value_date       DATE NOT NULL,
    -- No new source value that day: the last one is kept and flagged.
    carried_forward  BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (date, instrument_id),
    CONSTRAINT snapshots_value_date CHECK (value_date <= date),
    CONSTRAINT snapshots_net CHECK ((estimated_tax IS NULL) = (net_value IS NULL))
);

-- Ingestion, snapshot and rebuild history, as in the US server, with rates added.
CREATE TABLE updates (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- Null for runs that do not call a provider.
    provider        TEXT NULL,
    data_type       TEXT NOT NULL,
    started_at      TIMESTAMPTZ NOT NULL,
    -- Null while running.
    completed_at    TIMESTAMPTZ NULL,
    status          TEXT NOT NULL,
    records_updated INTEGER NOT NULL DEFAULT 0,
    error_message   TEXT NULL,
    date_from       DATE NULL,
    date_to         DATE NULL,
    reason          TEXT NULL
);

-- Serves the idempotency marker lookup for completed snapshot runs.
CREATE INDEX updates_completed_snapshots
    ON updates (date_from, date_to)
    WHERE data_type = 'snapshots' AND status = 'completed';

-- Outbox of events, the same as the US server's. See investments_us/spc/notifications/spec.md.
--
-- A row stays pending until processed_at or given_up_at is set. handled_by names the
-- handlers that already succeeded, so a retry skips them. The type format and the
-- subject are validated by the application.
CREATE TABLE events (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    type          TEXT        NOT NULL,
    subject       TEXT,
    data          JSONB       NOT NULL DEFAULT '{}',
    failures      INTEGER     NOT NULL DEFAULT 0,
    backoff_until TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    expired_at    TIMESTAMPTZ NOT NULL,
    processed_at  TIMESTAMPTZ,
    given_up_at   TIMESTAMPTZ,
    handled_by    JSONB       NOT NULL DEFAULT '[]',
    CONSTRAINT events_data CHECK (jsonb_typeof(data) = 'object'),
    CONSTRAINT events_failures CHECK (failures >= 0)
);

-- Backs the due events query: only events still in play.
CREATE INDEX events_pending ON events (created_at, id)
    WHERE processed_at IS NULL AND given_up_at IS NULL;

-- One event per type and subject, which makes recording atomic and a monitor announce
-- each subject once.
CREATE UNIQUE INDEX events_type_subject ON events (type, subject)
    WHERE subject IS NOT NULL;
