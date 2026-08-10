CREATE TABLE IF NOT EXISTS recent_files (
    id        BIGSERIAL PRIMARY KEY,
    path      TEXT NOT NULL,
    opened_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    file_type TEXT NOT NULL DEFAULT '',
    CONSTRAINT recent_files_path_unique UNIQUE (path)
);

CREATE TABLE IF NOT EXISTS user_settings (
    key        TEXT PRIMARY KEY,
    value      JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
