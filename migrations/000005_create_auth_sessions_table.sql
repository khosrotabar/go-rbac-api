-- +migrate Up
CREATE TABLE IF NOT EXISTS auth_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id),

    session_hash TEXT NOT NULL,
    access_token_hash TEXT NOT NULL,
    refresh_token_hash TEXT NOT NULL,

    access_jti VARCHAR(255) NOT NULL,
    refresh_jti VARCHAR(255) NOT NULL,

    access_expires_at TIMESTAMPTZ NOT NULL,
    refresh_expires_at TIMESTAMPTZ NOT NULL,

    revoked_at TIMESTAMPTZ,
    replaced_by_session_id UUID REFERENCES auth_sessions(id),

    last_used_at TIMESTAMPTZ,

    ip_address VARCHAR(100),
    user_agent TEXT,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_auth_sessions_session_hash_unique
ON auth_sessions(session_hash)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_auth_sessions_user_id
ON auth_sessions(user_id);

CREATE INDEX IF NOT EXISTS idx_auth_sessions_access_jti
ON auth_sessions(access_jti);

CREATE INDEX IF NOT EXISTS idx_auth_sessions_refresh_jti
ON auth_sessions(refresh_jti);

CREATE INDEX IF NOT EXISTS idx_auth_sessions_access_expires_at
ON auth_sessions(access_expires_at);

CREATE INDEX IF NOT EXISTS idx_auth_sessions_refresh_expires_at
ON auth_sessions(refresh_expires_at);

CREATE INDEX IF NOT EXISTS idx_auth_sessions_revoked_at
ON auth_sessions(revoked_at);

CREATE INDEX IF NOT EXISTS idx_auth_sessions_deleted_at
ON auth_sessions(deleted_at);

CREATE INDEX IF NOT EXISTS idx_auth_sessions_metadata
ON auth_sessions USING GIN (metadata);

-- +migrate Down
DROP TABLE IF EXISTS auth_sessions;
