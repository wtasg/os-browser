package database

import (
	"context"
	"time"
)

type RecentFile struct {
	Path     string    `json:"path"`
	OpenedAt time.Time `json:"opened_at"`
	FileType string    `json:"file_type"`
}

// AddRecent upserts a recent-file entry; reopening a path updates its
// timestamp instead of creating a duplicate row.
func (s *PostgresStore) AddRecent(ctx context.Context, path, fileType string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO recent_files (path, opened_at, file_type)
		VALUES ($1, now(), $2)
		ON CONFLICT (path) DO UPDATE
			SET opened_at = now(), file_type = EXCLUDED.file_type`,
		path, fileType)
	return err
}

// ListRecent returns the most recent entries first, capped at limit
// (0 or negative means the default).
func (s *PostgresStore) ListRecent(ctx context.Context, limit int) ([]RecentFile, error) {
	if limit <= 0 {
		limit = defaultRecentLimit
	}
	rows, err := s.pool.Query(ctx, `
		SELECT path, opened_at, file_type
		FROM recent_files
		ORDER BY opened_at DESC, id DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := []RecentFile{}
	for rows.Next() {
		var f RecentFile
		if err := rows.Scan(&f.Path, &f.OpenedAt, &f.FileType); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

// PruneRecent deletes entries beyond the newest limit (0 or negative means
// the default).
func (s *PostgresStore) PruneRecent(ctx context.Context, limit int) error {
	if limit <= 0 {
		limit = defaultRecentLimit
	}
	_, err := s.pool.Exec(ctx, `
		DELETE FROM recent_files
		WHERE id NOT IN (
			SELECT id FROM recent_files
			ORDER BY opened_at DESC, id DESC
			LIMIT $1
		)`, limit)
	return err
}
