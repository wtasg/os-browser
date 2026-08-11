# Step 01: Backend — Favorites Database & API

## Objective

Add the Favorites feature to the Go backend: the `favorites` table migration, the database store methods, the REST endpoints, and the application-path (`~/`) representation for favorite paths. This is the foundation the frontend steps build on.

## References

- plan.md: §2 (Critical Safety Constraint), §3 (Favorites — data & storage, API endpoints, directories & symlinks), §14 (API Changes & Wire Protocol — path representation), §15 (Backend Abstractions & Database Store Extension), §16 (Database Migration), §44 (File Matrix — backend favorites rows), §46 (do not rewrite existing subsystems)

## Prerequisites

- None (this is the first step of this plan). Baseline must be clean: `go test ./...` and `npm run build` pass before any changes (plan.md §36).

## Tasks

1. **Baseline inspection.** Inspect the existing backend before changing anything:
   - `src/server/database/database.go` — `Store` interface and `PostgresStore` (settings store methods already exist; recent methods are the pattern to mirror).
   - `src/server/database/recent.go` — row-scanning pattern for `ListRecent`/`AddRecent`.
   - `src/server/api/recent.go`, `src/server/api/server.go`, `src/server/api/errors.go` — handler/error/CORS patterns and route registration.
   - `src/server/filesystem/path.go` — the logical-path resolver (no leading slash, `""` = root). Favorites must be validated through this same boundary.
   - Confirm the baseline: `go test ./...` and `npm run build` pass.

2. **Create migration `src/server/database/migrations/0002_favorites.sql`** (plan.md §16):

   ```sql
   CREATE TABLE IF NOT EXISTS favorites (
       id           BIGSERIAL PRIMARY KEY,
       path         TEXT NOT NULL,
       name         TEXT NOT NULL,
       file_type    TEXT NOT NULL DEFAULT '',
       favorited_at TIMESTAMPTZ NOT NULL DEFAULT now(),
       CONSTRAINT favorites_path_unique UNIQUE (path)
   );
   ```

   It is embedded via `//go:embed migrations/*.sql` and applies automatically on `Connect()`.

3. **Extend the `database.Store` interface** in `src/server/database/database.go` (plan.md §15) and add `src/server/database/favorites.go` with the `Favorite` model and `PostgresStore` implementations:

   ```go
   type Favorite struct {
       ID          int64     `json:"id"`
       Path        string    `json:"path"`
       Name        string    `json:"name"`
       FileType    string    `json:"file_type"`
       FavoritedAt time.Time `json:"favorited_at"`
   }
   ```

   - `AddFavorite(ctx, path, name, fileType string) (*Favorite, error)` — upsert-style is acceptable, but the API layer must return the single added favorite.
   - `RemoveFavorite(ctx, id int64) error` — delete **by database ID**, never by path.
   - `ListFavorites(ctx) ([]Favorite, error)` — ordered by `favorited_at DESC`.
   - `IsFavorite(ctx, path string) (bool, error)`.
   - Update the existing `fakeStore` test double in `src/server/api/providers_test.go` so it still satisfies the extended interface.

4. **Application path representation** (plan.md §3, §14). Favorites persist the application representation:
   - Path under the user's home → stored as `~/...` (e.g. `~/README.md`, `~/projects/os-browser`).
   - Path outside home → full absolute filesystem path.
   - Do **not** resolve/follow symlinks when storing; store the superficial path.
   - Add a focused conversion helper (in the favorites handler or `filesystem` package) between the `~/`/absolute form and the resolver's root-relative logical form (existing `resolve()` takes no leading slash, `""` = root). The client already normalizes with `wirePath` in `src/client/services/api.ts`.

5. **Create `src/server/api/favorites.go`** (plan.md §3 — Favorite API Endpoints):
   - `GET /api/favorites` — return JSON array of all favorites sorted by `favorited_at DESC`.
   - `POST /api/favorites` — accept `{ "path", "name", "file_type" }`; convert the `~/`/absolute path to a logical path and validate it with `s.fs.Stat(...)` (reject invalid/out-of-root per the existing resolver rules); store the application representation; return the added favorite (`201`).
   - `DELETE /api/favorites` — accept `{ "id": number }`; remove by database ID; return the updated list or a success response.
   - No filesystem mutation anywhere (§2) — validation is read-only stat only.

6. **Register routes in `src/server/api/server.go`**:

   ```go
   mux.HandleFunc("GET /api/favorites", s.handleFavoritesList)
   mux.HandleFunc("POST /api/favorites", s.handleFavoritesAdd)
   mux.HandleFunc("DELETE /api/favorites", s.handleFavoritesRemove)
   ```

   The CORS middleware must allow `DELETE` in `Access-Control-Allow-Methods` (`src/server/api/server.go:123`).

7. **Migrate path-bearing filesystem endpoints to POST with JSON bodies** (plan.md §14):
   - Update `POST /api/filesystem/list`, `POST /api/filesystem/search`, and `POST /api/filesystem/text-search` in `src/server/api/filesystem.go` and `src/server/api/server.go` to accept path/query parameters in request bodies (`{ "path": "...", "page": 1, "page_size": 50 }` and `{ "query": "...", "root": "...", "max_results": 100 }`).
   - Do not use query parameters for filesystem paths. All path-bearing requests use JSON request bodies.

8. **Tests.** Add favorites handler tests in `src/server/api/providers_test.go` (extend `fakeStore`): list ordering, add + validate path, delete by id, invalid/outside-root path rejected, symlink path stored without resolution, and POST list/search endpoints with JSON request bodies. Run `go test ./...`, `go vet ./...`.

## Acceptance Criteria

- Migration `0002_favorites.sql` exists; running `database.Connect` applies it (recorded in `schema_migrations`).
- `database.Store` includes all four favorites methods; `PostgresStore` and `fakeStore` compile.
- `/api/favorites` GET/POST/DELETE registered and behave per plan.md §3 (validation on POST, deletion by ID, `favorited_at DESC` ordering, `~/` storage form).
- No filesystem write operation introduced (§2) — verified by a destructive-action scan.
- `go test ./...` and `go vet ./...` pass; baseline `npm run build` still passes.
