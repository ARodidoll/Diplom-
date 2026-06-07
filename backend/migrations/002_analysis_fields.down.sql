ALTER TABLE projects
    DROP COLUMN IF EXISTS dockerfile_pr_url,
    DROP COLUMN IF EXISTS analysis_completed_at,
    DROP COLUMN IF EXISTS has_dockerfile,
    DROP COLUMN IF EXISTS detected_port,
    DROP COLUMN IF EXISTS project_type,
    DROP COLUMN IF EXISTS language;
