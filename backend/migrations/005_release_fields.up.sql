ALTER TABLE deployments
    ADD COLUMN IF NOT EXISTS version VARCHAR(120),
    ADD COLUMN IF NOT EXISTS commit_sha VARCHAR(80),
    ADD COLUMN IF NOT EXISTS rollback_of_id UUID,
    ADD COLUMN IF NOT EXISTS rollback_reason TEXT,
    ADD COLUMN IF NOT EXISTS auto_rollback BOOLEAN DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS idx_deployments_project_created_status ON deployments(project_id, created_at DESC, status);
