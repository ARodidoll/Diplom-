ALTER TABLE projects
    DROP COLUMN IF EXISTS production_url,
    DROP COLUMN IF EXISTS image_tag;
