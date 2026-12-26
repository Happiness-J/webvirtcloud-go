-- Record a logical backup/restore rehearsal against an isolated database.
-- This is metadata only; disk images and production roles stay untouched.
CREATE TABLE IF NOT EXISTS backup_restore_marks (
    id          TEXT PRIMARY KEY,
    source_ref  TEXT NOT NULL,
    row_digest  TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (char_length(source_ref) BETWEEN 1 AND 200),
    CHECK (char_length(row_digest) = 64)
);
