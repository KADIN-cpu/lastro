-- Self-service access requests and external identity providers (AD, Entra ID).
-- Existing users stay active local accounts.

ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;

ALTER TABLE users
    ADD COLUMN status      TEXT NOT NULL DEFAULT 'active'
                           CHECK (status IN ('pending', 'active', 'rejected')),
    ADD COLUMN provider    TEXT NOT NULL DEFAULT 'local'
                           CHECK (provider IN ('local', 'ldap', 'entra')),
    ADD COLUMN external_id TEXT,
    ADD COLUMN access_note TEXT NOT NULL DEFAULT '',
    ADD COLUMN reviewed_by BIGINT REFERENCES users (id),
    ADD COLUMN reviewed_at TIMESTAMPTZ;

CREATE UNIQUE INDEX users_external_identity_idx ON users (provider, external_id)
    WHERE external_id IS NOT NULL;
CREATE INDEX users_pending_idx ON users (created_at) WHERE status = 'pending';
