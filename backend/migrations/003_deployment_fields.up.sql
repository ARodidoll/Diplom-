ALTER TABLE deployments
    ADD COLUMN IF NOT EXISTS image_tag TEXT,
    ADD COLUMN IF NOT EXISTS namespace VARCHAR(255),
    ADD COLUMN IF NOT EXISTS url TEXT,
    ADD COLUMN IF NOT EXISTS health_status VARCHAR(50),
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMP,
    ADD COLUMN IF NOT EXISTS gitops_commit VARCHAR(255),
    ADD COLUMN IF NOT EXISTS argocd_app VARCHAR(255);

CREATE INDEX IF NOT EXISTS idx_deployments_project_created_at ON deployments(project_id, created_at DESC);
