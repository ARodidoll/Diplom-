ALTER TABLE projects
    DROP COLUMN IF EXISTS remote_key_passphrase,
    DROP COLUMN IF EXISTS remote_private_key,
    DROP COLUMN IF EXISTS remote_auth_type;
