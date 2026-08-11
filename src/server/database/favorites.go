package database

import (
	"context"
	"time"
)

// Favorite is the persisted application-state record for a favorited file or
// directory (plan.md §3). Path uses the application representation ("~/..."
// under the user's home, full absolute path otherwise). The filesystem remains
// the source of truth for stat/preview; no file contents are stored here.
type Favorite struct {
	ID          int64     `json:"id"`
	Path        string    `json:"path"`
	Name        string    `json:"name"`
	FileType    string    `json:"file_type"`
	FavoritedAt time.Time `json:"favorited_at"`
}

// AddFavorite inserts a favorite, or refreshes it when the path is already
// favorited (re-favoriting a path keeps a single row). The created/updated
// record is returned with its database ID.
func (s *PostgresStore) AddFavorite(ctx context.Context, path, name, fileType string) (*Favorite, error) {
	fav := &Favorite{}
	err := s.pool.QueryRow(ctx, `
		INSERT INTO favorites (path, name, file_type)
		VALUES ($1, $2, $3)
		ON CONFLICT (path) DO UPDATE
			SET name = EXCLUDED.name,
			    file_type = EXCLUDED.file_type,
			    favorited_at = now()
		RETURNING id, path, name, file_type, favorited_at`,
		path, name, fileType).Scan(&fav.ID, &fav.Path, &fav.Name, &fav.FileType, &fav.FavoritedAt)
	if err != nil {
		return nil, err
	}
	return fav, nil
}

// RemoveFavorite deletes a favorite by its database ID — never by path
// (plan.md §3). It reports no error when the ID does not exist.
func (s *PostgresStore) RemoveFavorite(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM favorites WHERE id = $1`, id)
	return err
}

// ListFavorites returns all favorites, newest first. Always returns a
// non-nil slice so the API marshals `[]` rather than `null`.
func (s *PostgresStore) ListFavorites(ctx context.Context) ([]Favorite, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, path, name, file_type, favorited_at
		FROM favorites
		ORDER BY favorited_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	favorites := []Favorite{}
	for rows.Next() {
		var f Favorite
		if err := rows.Scan(&f.ID, &f.Path, &f.Name, &f.FileType, &f.FavoritedAt); err != nil {
			return nil, err
		}
		favorites = append(favorites, f)
	}
	return favorites, rows.Err()
}

// IsFavorite reports whether the application path is currently favorited.
func (s *PostgresStore) IsFavorite(ctx context.Context, path string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM favorites WHERE path = $1)`, path).Scan(&exists)
	return exists, err
}
