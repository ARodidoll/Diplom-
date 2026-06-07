DROP INDEX IF EXISTS idx_deployments_project_created_at;

ALTER TABLE deployments
    DROP COLUMN IF EXISTS argocd_app,
    DROP COLUMN IF EXISTS gitops_commit,
    DROP COLUMN IF EXISTS completed_at,
    DROP COLUMN IF EXISTS health_status,
    DROP COLUMN IF EXISTS url,
    DROP COLUMN IF EXISTS namespace,
    DROP COLUMN IF EXISTS image_tag;
