package database

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
)

// SetSetting stores an arbitrary JSON value under key.
func (s *PostgresStore) SetSetting(ctx context.Context, key string, value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO user_settings (key, value, updated_at)
		VALUES ($1, $2::jsonb, now())
		ON CONFLICT (key) DO UPDATE
			SET value = EXCLUDED.value, updated_at = now()`,
		key, encoded)
	return err
}

// GetSetting returns the stored JSON value; the bool reports whether the key
// exists at all.
func (s *PostgresStore) GetSetting(ctx context.Context, key string) (json.RawMessage, bool, error) {
	var raw []byte
	err := s.pool.QueryRow(ctx,
		`SELECT value FROM user_settings WHERE key = $1`, key).Scan(&raw)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	return json.RawMessage(raw), true, nil
}

// ListSettings returns every stored setting as raw JSON values keyed by name.
func (s *PostgresStore) ListSettings(ctx context.Context) (map[string]json.RawMessage, error) {
	rows, err := s.pool.Query(ctx, `SELECT key, value FROM user_settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	settings := map[string]json.RawMessage{}
	for rows.Next() {
		var key string
		var raw []byte
		if err := rows.Scan(&key, &raw); err != nil {
			return nil, err
		}
		settings[key] = json.RawMessage(raw)
	}
	return settings, rows.Err()
}
