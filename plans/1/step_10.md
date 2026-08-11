# Step 10: REST API (Filesystem)

## Objective

Implement the filesystem REST endpoints with structured JSON errors and strict validation.

## References

- plan.md: §21 (REST API), §30 (Error Handling), §33 (Path Representation), §11 (Large Directories)

## Prerequisites

- plans/step_03.md, plans/step_05.md, plans/step_02.md

## Tasks

1. Error model in `src/server/api/errors.go`:
   ```json
   { "error": { "code": "...", "message": "...", "path": "/..." } }
   ```
   Codes for: `invalid_path`, `permission_denied`, `not_found`, `too_large`, `unsupported`, `internal`, `bad_request`. Map Go errors (os.IsNotExist, os.IsPermission, etc.) to these.

2. Handlers in `src/server/api/filesystem.go`:
   - `GET /api/health` (plan.md §41) — include `status`, optional `database`/`filesystem` checks; must not fail for optional subsystems.
   - `GET /api/filesystem/root` → `{ "root": "/" }` plus resolved absolute root info.
   - `GET /api/filesystem/list?path=...&page=&page_size=&cursor=` → complete listing for normal dirs, paginated for large dirs; response shape per plan.md §11:
     ```json
     { "items": [], "next_cursor": "...", "has_more": true }
     ```
   - `GET /api/filesystem/stat?path=...`
   - `GET /api/filesystem/read?path=...` → returns file content; must be bounded (plan.md §32) and support large-file truncation headers/limits.
   - `GET /api/filesystem/search?query=...&root=...`
   - `GET /api/filesystem/text-search?query=...&root=...`

3. Route wiring + CORS (plan.md §28): allow `http://localhost:25002` origin. Handlers depend on the `filesystem.Filesystem` interface, not the Linux implementation.

4. All paths from the client pass through the validated safe-path function before any OS access.

## Acceptance Criteria

- All endpoints return structured JSON (success or error).
- Every filesystem endpoint is read-only.
- Traversal attempts return `invalid_path` errors.
- Large listings paginate with `next_cursor`/`has_more`.
- Handlers are unit-testable against a fake/interface-backed filesystem.
