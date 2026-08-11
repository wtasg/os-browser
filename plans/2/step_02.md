# Step 02: Backend — Typed Settings Model & API

## Objective

Upgrade the existing generic key→value settings handling into the typed application settings model defined by the plan: explicit keys, centralized defaults, server-side validation, and typed `GET`/`PUT /api/settings` responses.

## References

- plan.md: §11 (Settings View — only expose backed settings), §12 (Settings Model & API), §14 (Wire Protocol table — `GET`/`PUT /api/settings`), §15 (Backend Abstractions — settings store methods), §44 (File Matrix — `src/server/api/settings.go`, `src/server/database/settings.go`)

## Prerequisites

- plans/2/step_01.md (database.Store extension and handler patterns in place)

## Tasks

1. **Inspect current state.** The generic layer already exists:
   - `src/server/database/settings.go` — `SetSetting`/`GetSetting`/`ListSettings` (already on `Store`). Keep these; they already satisfy the §15 interface.
   - `src/server/api/settings.go` — `handleSettingsGet` returns a raw key→value map; `handleSettingsPut` accepts arbitrary keys with **no validation**. This is what must be replaced with the typed model.
   - `src/server/api/server.go` already registers `GET`/`PUT /api/settings` (lines 98–99).

2. **Define the typed Go model and defaults** (plan.md §12). Add a settings model (e.g. in `src/server/api/settings.go` or `src/server/models`):

   ```go
   type Settings struct {
       ShowHidden        bool   `json:"show_hidden"`
       DefaultView       string `json:"default_view"`
       DefaultSearchMode string `json:"default_search_mode"`
       MaxSearchResults  int    `json:"max_search_results"`
   }
   ```

   - Defaults: `show_hidden=false`, `default_view="list"`, `default_search_mode="filename"`, `max_search_results=100`.
   - Define defaults **centrally** and use them whenever a key has not been persisted (plan.md §12).

3. **Validation.** Reject unsupported keys/values before persistence (plan.md §12):
   - `default_view` ∈ `{list, tree, directory}`
   - `default_search_mode` ∈ `{filename, text}`
   - `max_search_results` ∈ `{50, 100, 250, 500}`
   - `show_hidden` is a boolean.
   - Invalid input → `400` structured error (use `writeBadRequest`).

4. **Rewrite the handlers** in `src/server/api/settings.go`:
   - `handleSettingsGet` — merge persisted rows over the centralized defaults and return the complete typed model (all four fields always present).
   - `handleSettingsPut` — decode the full typed model (or an accepted subset), validate, persist each key with `SetSetting`, and return the resulting merged model.
   - Keep the database layer generic (individual key/value rows); the API layer owns typing and validation (plan.md §12 layering statement).

5. **Tests** in `src/server/api/providers_test.go`:
   - `GET` with no rows returns all defaults.
   - `GET` with partial rows merges defaults for missing keys.
   - `PUT` persists valid values; `GET` round-trips them.
   - `PUT` with an invalid `default_view` / `max_search_results` / `default_search_mode` → `400`.
   - `PUT` with unknown keys is rejected.

## Acceptance Criteria

- `GET /api/settings` returns the complete typed JSON object, never a partial or raw map.
- `PUT /api/settings` validates and persists; defaults are applied for unset keys.
- Database layer still stores per-key JSONB rows in `user_settings`; no schema change.
- `go test ./...` and `go vet ./...` pass.
