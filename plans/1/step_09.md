# Step 09: Database Layer

## Objective

Implement the PostgreSQL database layer: connection, migrations, recent files, and user settings.

## References

- plan.md: §25 (Database), §13 (Recent Files), §42 (Initial Application Flow)

## Prerequisites

- plans/step_01.md, plans/step_02.md

## Tasks

1. Connection in `src/server/database/database.go`:
   - Connect to PostgreSQL using `DATABASE_*` config (host/port/name/user/password from config, never hard-coded).
   - Use the `pgx` library (or `database/sql` + `lib/pq`) — pick the lighter of the two for the team; keep one driver.
   - Pool settings; connection retry with bounded attempts; clean error if DB unreachable.
   - Do NOT create the database or user (plan.md §1) — assume `os_browser` and `osbrowser1user` already exist.

2. Migrations:
   - Simple embedded/executed SQL migrations in `migrations/` (e.g., numbered `0001_init.sql`).
   - Apply on startup (plan.md §42 step 5).
   - Tables: `user_settings`, `recent_files` (plan.md §25).
     - `recent_files`: `id`, `path`, `opened_at`, `file_type`, with a uniqueness constraint on `path` (re-open updates `opened_at`).
     - `user_settings`: `key`, `value` (json/jsonb for the value) — for UI/application settings.

3. `src/server/database/recent.go`:
   - `AddRecent(path, fileType)` upserts; `ListRecent(limit)` returns most recent first.
   - Configurable limit (default e.g. 50) enforced when pruning/listing.

4. `src/server/database/settings.go`:
   - Get/Set key-value settings as JSON.

5. Define `Store` interface that HTTP handlers will depend on (plan.md §23).

## Acceptance Criteria

- Server connects to PostgreSQL using `.env` credentials.
- Migrations run idempotently on startup.
- Recent files upsert (no duplicate rows) and list newest-first with a bounded count.
- Settings persist as JSON.
- No filesystem contents are ever stored (plan.md §25).
