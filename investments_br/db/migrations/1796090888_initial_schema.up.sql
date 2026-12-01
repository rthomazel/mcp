-- Initial schema for the Investments BR MCP, a BRL only sibling of the US server.
-- See investments_us/spc/brazil-portfolio/spec.md. DRAFT for the overlap study:
-- modelled on its own, then compared with the US schema in overlap.spec.md.
--
-- Conventions, shared with the US server:
--   * Money, quantities and rates are NUMERIC without precision limits.
--   * Event types, classes and methods are TEXT with CHECK constraints rather than
--     Postgres enums, so they can change in a migration without type surgery.
--   * Migrations are versioned with a UNIX timestamp.
-- Different from the US server:
--   * One currency, BRL, so there is no currency column.
--   * Tax rules are configuration, not schema: tax_category only names the rule.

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
    against_instrument_id INTEGER NULL REFERENCES instruments (id) ON DELETE RESTRICT,
    CONSTRAINT instruments_class CHECK (class IN (
        'LISTED', 'BANK_FIXED', 'CREDIT_SECURITY', 'FUND',
        'PENSION_PLAN', 'STRUCTURED_NOTE', 'LIABILITY')),
    CONSTRAINT instruments_method CHECK (valuation_method IN ('MARKED', 'ACCRUAL', 'MANUAL')),
    -- Which methods each class may use.
    CONSTRAINT instruments_class_method CHECK (
        (class = 'LISTED'          AND valuation_method = 'MARKED') OR
        (class = 'FUND'            AND valuation_method = 'MARKED') OR
        (class = 'PENSION_PLAN'    AND valuation_method IN ('MARKED', 'MANUAL')) OR
        (class IN ('BANK_FIXED', 'CREDIT_SECURITY')
                                   AND valuation_method IN ('ACCRUAL', 'MANUAL')) OR
        (class = 'STRUCTURED_NOTE' AND valuation_method = 'MANUAL') OR
        (class = 'LIABILITY'       AND valuation_method = 'ACCRUAL')
    ),
    CONSTRAINT instruments_name CHECK (btrim(name) <> ''),
    CONSTRAINT instruments_tax_category CHECK (tax_category ~ '^[a-z][a-z0-9_]*$'),
    CONSTRAINT instruments_tax_basis CHECK (tax_basis IN ('READ', 'ASSUMED', 'UNKNOWN')),
    CONSTRAINT instruments_ticker CHECK (
        (class = 'LISTED') = (ticker IS NOT NULL)
        AND (ticker IS NULL OR (ticker <> '' AND ticker = upper(btrim(ticker))))
    ),
    CONSTRAINT instruments_cnpj CHECK (
        (cnpj IS NULL OR (cnpj ~ '^[0-9]{14}$' AND class IN ('FUND', 'PENSION_PLAN')))
        AND (class <> 'FUND' OR cnpj IS NOT NULL)
        AND (subclass IS NULL OR (cnpj IS NOT NULL AND btrim(subclass) <> ''))
    ),
    CONSTRAINT instruments_maturity_class CHECK (
        maturity_class IS NULL
        OR (class = 'FUND' AND maturity_class IN ('SHORT_TERM', 'LONG_TERM'))
    ),
    CONSTRAINT instruments_against CHECK (
        against_instrument_id IS NULL OR class = 'LIABILITY'
    )
);

CREATE UNIQUE INDEX instruments_ticker_key ON instruments (ticker) WHERE ticker IS NOT NULL;
-- A fund appears once, per subclass. Pension plans may hold the same fund, so they are
-- not covered.
CREATE UNIQUE INDEX instruments_fund_key
    ON instruments (cnpj, COALESCE(subclass, '')) WHERE class = 'FUND';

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
    CONSTRAINT accrual_terms_index CHECK (index_name IN ('CDI', 'SELIC', 'IPCA', 'FIXED')),
    CONSTRAINT accrual_terms_percent CHECK (index_percent > 0),
    CONSTRAINT accrual_terms_spread CHECK (
        spread_rate >= 0 AND (index_name <> 'FIXED' OR spread_rate > 0)
    ),
    CONSTRAINT accrual_terms_dates CHECK (maturity_date IS NULL OR maturity_date > issue_date),
    CONSTRAINT accrual_terms_face CHECK (face_value IS NULL OR face_value > 0),
    CONSTRAINT accrual_terms_coupon CHECK (
        coupon_frequency IN ('NONE', 'MONTHLY', 'SEMIANNUAL', 'ANNUAL')
        AND ((coupon_frequency = 'NONE') = (coupon_day IS NULL))
        AND (coupon_day IS NULL OR coupon_day BETWEEN 1 AND 31)
    ),
    CONSTRAINT accrual_terms_amortization CHECK (amortization IN ('BULLET', 'AMORTIZING'))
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
    -- Sign rules per event type. Mirrors the Go validation on purpose, to backstop
    -- manual administrative inserts. Unknown event types match no branch and are rejected.
    -- PURCHASE and BORROW open a lot; the events that act on one must name it.
    CONSTRAINT transactions_event_signs CHECK (
        (event_type = 'PURCHASE'     AND quantity_change >= 0 AND cash_amount < 0
                                     AND lot_id IS NULL) OR
        (event_type = 'SALE'         AND quantity_change < 0  AND cash_amount > 0
                                     AND lot_id IS NOT NULL) OR
        (event_type = 'REDEMPTION'   AND quantity_change <= 0 AND cash_amount > 0
                                     AND lot_id IS NOT NULL) OR
        (event_type = 'AMORTIZATION' AND quantity_change = 0  AND cash_amount > 0
                                     AND lot_id IS NOT NULL) OR
        -- Advance withholding on a fund: units fall, no cash moves.
        (event_type = 'QUOTA_CUT'    AND quantity_change < 0  AND cash_amount = 0
                                     AND lot_id IS NOT NULL) OR
        (event_type = 'COUPON'       AND quantity_change = 0  AND cash_amount > 0) OR
        (event_type = 'TAX'          AND quantity_change = 0  AND cash_amount < 0) OR
        -- A liability: BORROW opens a lot of debt, REPAYMENT reduces it.
        (event_type = 'BORROW'       AND quantity_change = 0  AND cash_amount > 0
                                     AND lot_id IS NULL) OR
        (event_type = 'REPAYMENT'    AND quantity_change = 0  AND cash_amount < 0
                                     AND lot_id IS NOT NULL)
    ),
    CONSTRAINT transactions_fee CHECK (
        fee >= 0
        AND (fee = 0 OR (event_type IN ('PURCHASE', 'SALE', 'REDEMPTION')
                         AND fee <= abs(cash_amount)))
    )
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
    PRIMARY KEY (index_name, date),
    CONSTRAINT index_rates_index CHECK (index_name IN ('CDI', 'SELIC', 'IPCA')),
    CONSTRAINT index_rates_ipca_month CHECK (
        index_name <> 'IPCA' OR date = date_trunc('month', date)::date
    )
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
    CONSTRAINT snapshots_method CHECK (valuation_method IN ('MARKED', 'ACCRUAL', 'MANUAL')),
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
    reason          TEXT NULL,
    CONSTRAINT updates_data_type
        CHECK (data_type IN ('prices', 'rates', 'snapshots', 'snapshot_rebuild')),
    CONSTRAINT updates_status
        CHECK (status IN ('running', 'completed', 'incomplete', 'failed')),
    CONSTRAINT updates_rebuild_logged CHECK (
        data_type <> 'snapshot_rebuild'
        OR (date_from IS NOT NULL AND date_to IS NOT NULL AND reason IS NOT NULL)
    )
);

-- Serves the idempotency marker lookup for completed snapshot runs.
CREATE INDEX updates_completed_snapshots
    ON updates (date_from, date_to)
    WHERE data_type = 'snapshots' AND status = 'completed';
