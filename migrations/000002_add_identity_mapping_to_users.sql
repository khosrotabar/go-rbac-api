-- +migrate Up
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS identity_provider VARCHAR(100) NOT NULL DEFAULT 'local',
    ADD COLUMN IF NOT EXISTS external_subject VARCHAR(255);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_identity_provider_external_subject_unique
ON users(identity_provider, external_subject)
WHERE external_subject IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_users_identity_provider
ON users(identity_provider);

CREATE INDEX IF NOT EXISTS idx_users_external_subject
ON users(external_subject);

-- +migrate Down
DROP INDEX IF EXISTS idx_users_external_subject;
DROP INDEX IF EXISTS idx_users_identity_provider;
DROP INDEX IF EXISTS idx_users_identity_provider_external_subject_unique;

ALTER TABLE users
    DROP COLUMN IF EXISTS external_subject,
    DROP COLUMN IF EXISTS identity_provider;

