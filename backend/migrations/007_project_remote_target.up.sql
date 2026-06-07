ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS deploy_mode VARCHAR(20) NOT NULL DEFAULT 'local_k8s',
    ADD COLUMN IF NOT EXISTS remote_host TEXT,
    ADD COLUMN IF NOT EXISTS remote_port INTEGER,
    ADD COLUMN IF NOT EXISTS remote_user TEXT,
    ADD COLUMN IF NOT EXISTS remote_password TEXT;

UPDATE projects
SET remote_port = 22
WHERE remote_port IS NULL;
