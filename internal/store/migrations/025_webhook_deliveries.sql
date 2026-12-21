-- Durable webhook delivery log. The body is not stored; payload_sha256 is a
-- digest of the JSON that was posted. Secrets never belong in this table.
CREATE TABLE IF NOT EXISTS webhook_deliveries (
    id              TEXT PRIMARY KEY,
    action          TEXT NOT NULL,
    target_host     TEXT NOT NULL DEFAULT '',
    payload_sha256  TEXT NOT NULL DEFAULT '',
    status          TEXT NOT NULL,
    status_code     INTEGER NOT NULL DEFAULT 0,
    error_class     TEXT NOT NULL DEFAULT '',
    attempts        INTEGER NOT NULL DEFAULT 0,
    occurred_at     TIMESTAMPTZ NOT NULL,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS webhook_deliveries_recent_idx
    ON webhook_deliveries (created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS webhook_deliveries_pending_idx
    ON webhook_deliveries (next_attempt_at, id)
    WHERE status = 'pending';
