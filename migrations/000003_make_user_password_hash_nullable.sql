-- +migrate Up
ALTER TABLE users
ALTER COLUMN password_hash DROP NOT NULL;

-- +migrate Down
UPDATE users
SET password_hash = 'external_identity_placeholder'
WHERE password_hash IS NULL;

ALTER TABLE users
ALTER COLUMN password_hash SET NOT NULL;
