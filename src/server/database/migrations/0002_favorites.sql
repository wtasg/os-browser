CREATE TABLE IF NOT EXISTS favorites (
    id           BIGSERIAL PRIMARY KEY,
    path         TEXT NOT NULL,
    name         TEXT NOT NULL,
    file_type    TEXT NOT NULL DEFAULT '',
    favorited_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT favorites_path_unique UNIQUE (path)
);
