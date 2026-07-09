-- +migrate Up
CREATE TABLE IF NOT EXISTS service_clients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name VARCHAR(100) NOT NULL,
    display_name VARCHAR(150),
    description TEXT,

    key_prefix VARCHAR(32) NOT NULL,
    key_hash TEXT NOT NULL,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    last_used_at TIMESTAMPTZ,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_service_clients_name_unique
ON service_clients(name)
WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_service_clients_key_prefix_unique
ON service_clients(key_prefix)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_service_clients_is_active
ON service_clients(is_active);

CREATE INDEX IF NOT EXISTS idx_service_clients_deleted_at
ON service_clients(deleted_at);

CREATE INDEX IF NOT EXISTS idx_service_clients_metadata
ON service_clients USING GIN (metadata);

-- +migrate Down
DROP TABLE IF EXISTS service_clients;
