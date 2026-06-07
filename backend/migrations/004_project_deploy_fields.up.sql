ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS image_tag TEXT,
    ADD COLUMN IF NOT EXISTS production_url TEXT;
