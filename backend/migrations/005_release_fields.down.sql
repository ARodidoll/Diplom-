DROP INDEX IF EXISTS idx_deployments_project_created_status;

ALTER TABLE deployments
    DROP COLUMN IF EXISTS auto_rollback,
    DROP COLUMN IF EXISTS rollback_reason,
    DROP COLUMN IF EXISTS rollback_of_id,
    DROP COLUMN IF EXISTS commit_sha,
    DROP COLUMN IF EXISTS version;
