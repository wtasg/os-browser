# Server Database Package (`src/server/database/`)

This package manages PostgreSQL database persistence for recent file access history and application settings.

---

## Store Specification (`database.go`)

```go
type Store interface {
    Ping(ctx context.Context) error
    ListRecent(ctx context.Context, limit int) ([]models.RecentFile, error)
    AddRecent(ctx context.Context, path, fileType string) ([]models.RecentFile, error)
    GetSettings(ctx context.Context) (map[string]string, error)
    PutSettings(ctx context.Context, settings map[string]string) (map[string]string, error)
    Close() error
}
```

---

## Package Files

- **`database.go`**: Database connection pool initialization (`Open()`) and health checking (`Ping()`). Runs SQL automigrations creating `recent_files` and `user_settings` tables if absent.
- **`recent.go`**: Implements recent files persistence (`ListRecent`, `AddRecent`). Executes SQL upserts (`ON CONFLICT (path) DO UPDATE SET opened_at = NOW()`), updating file access timestamps without duplicating rows.
- **`settings.go`**: Implements application key-value settings storage (`GetSettings`, `PutSettings`).
