ALTER TABLE projects
    DROP COLUMN IF EXISTS remote_password,
    DROP COLUMN IF EXISTS remote_user,
    DROP COLUMN IF EXISTS remote_port,
    DROP COLUMN IF EXISTS remote_host,
    DROP COLUMN IF EXISTS deploy_mode;
