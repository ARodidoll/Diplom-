ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS remote_auth_type VARCHAR(20) NOT NULL DEFAULT 'password',
    ADD COLUMN IF NOT EXISTS remote_private_key TEXT,
    ADD COLUMN IF NOT EXISTS remote_key_passphrase TEXT;

UPDATE projects
SET remote_auth_type = 'password'
WHERE remote_auth_type IS NULL OR remote_auth_type = '';
