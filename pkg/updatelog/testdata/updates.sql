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
        CHECK (data_type <> ''),
    CONSTRAINT updates_status
        CHECK (status IN ('running', 'completed', 'incomplete', 'failed')),
    CONSTRAINT updates_rebuild_logged CHECK (
        data_type <> 'snapshot_rebuild'
        OR (date_from IS NOT NULL AND date_to IS NOT NULL AND reason IS NOT NULL)
    )
);
