CREATE TABLE IF NOT EXISTS outbox_events (
    id             BIGSERIAL    PRIMARY KEY,
    aggregate_type VARCHAR(50)  NOT NULL,
    aggregate_id   VARCHAR(50)  NOT NULL,
    event_type     VARCHAR(100) NOT NULL,
    payload        JSONB        NOT NULL,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    published_at   TIMESTAMPTZ
);

-- Partial index for the outbox relay: only scans unpublished rows
CREATE INDEX IF NOT EXISTS idx_outbox_unpublished
    ON outbox_events (id) WHERE published_at IS NULL;
