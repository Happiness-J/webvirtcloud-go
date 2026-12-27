-- One successful authenticator step may be used once.
-- Recovery codes are intentionally absent.
CREATE TABLE IF NOT EXISTS totp_uses (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    step    BIGINT NOT NULL,
    used_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, step)
);
