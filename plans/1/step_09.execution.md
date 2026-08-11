# Step 09 Execution Log: Database Layer

Status: **Complete** — Date: 2026-08-10

## Why This Step Exists

Recent files and user settings (§13, §25) need durable storage, and §42 step 4–5 puts PostgreSQL connection + migrations in the startup path. This step delivers the storage layer that HTTP handlers will depend on via a `Store` interface (§23), with strict separation: PostgreSQL holds *application* state only, never filesystem contents (§25). Migrations must be idempotent (restart-safe), recent-file reopens must upsert rather than duplicate (§13), and connection failure must surface as a clean error — not a hang.

## What Changed (see git log for the diff)

- `go.mod`/`go.sum`: added `github.com/jackc/pgx/v5` (+ transitive `pgpassfile`, `pgservicefile`, `golang.org/x/text`, `golang.org/x/sync`).
- `src/server/database/migrations/0001_init.sql` (new): `recent_files`, `user_settings` schema.
- `src/server/database/database.go` (new): `Store` interface, `PostgresStore`, `Connect` (DSN building, pool, bounded retry, clean error), `Migrate`/`applyMigration` (embedded, versioned, transactional), `Option` set.
- `src/server/database/recent.go` (new): `RecentFile`, `AddRecent` (upsert), `ListRecent` (newest-first, bounded), `PruneRecent`.
- `src/server/database/settings.go` (new): `SetSetting`/`GetSetting` as JSON.
- `src/server/database/database_test.go` (new): 9 test functions (3 unit + 6 live integration).

## The WHY Behind Each Decision

1. **pgx/v5 + pgxpool, not `database/sql`.** pgx is the actively maintained standard driver and ships `pgxpool` with native context cancellation and connection health. Using it avoids layering pgx's care with `database/sql`'s (pgx's own docs advise either pgx native or stdlib, not both). One driver, per the task.

2. **DSN is built with `net/url`, never string-concatenated.** `url.UserPassword` percent-encodes the password correctly (tested with `p@ss:/word`); `net.JoinHostPort` handles IPv6 hosts. A hand-built `user:pass@host:port` string is one special-character away from a broken or misparsed DSN.

3. **Bounded retry with a per-attempt ping and a clean terminal error.** `Connect` tries at most `attempts` times (default 3, `WithRetryAttempts(1)` for fast-fail tests), sleeping 500ms×attempt between tries, pinging with `ConnectTimeout`. After exhausting attempts it returns `connect to postgres: <cause>` — never a hang, never a leaked pool (closed pools on each failed attempt). This matches §42 step 4 where a dead DB should fail startup loudly but clearly.

4. **Migrations are embedded, numbered, and tracked in `schema_migrations`.** `//go:embed migrations/*.sql` bakes SQL into the binary (no runtime path dependency), `fs.Glob` + `sort` gives deterministic order, and a version table records what applied so restarts are no-ops. Each migration runs in its own transaction; the version row commits atomically with the DDL.

5. **Migration SQL executes via the *simple protocol*** (`tx.Conn().PgConn().Exec(...).ReadAll()`). pgx's extended protocol rejects multiple statements in one `Exec`; a `0001_init.sql` with two `CREATE TABLE`s would fail silently as a parser quirk. `PgConn().Exec` is pgx's documented simple-protocol path for multi-statement scripts and needs no fragile `;`-splitting.

6. **`ON CONFLICT (path) DO UPDATE` implements the §13 reopen rule.** `recent_files` carries a `UNIQUE (path)` constraint; `AddRecent` bumps `opened_at = now()` and refreshes `file_type` on conflict, so reopening a file never creates a second row (`TestRecentUpsertNoDuplicates`). The `id BIGSERIAL` primary key also gives a stable tie-breaker for ordering.

7. **Listing is newest-first with a hard limit; pruning is explicit.** `ORDER BY opened_at DESC, id DESC LIMIT n` (the `id DESC` tie-break matters when two inserts share a timestamp — `TestRecentOrderAndPrune` proves newest-id-first). Default cap is 50 (`defaultRecentLimit`), `limit <= 0` means default. `PruneRecent` trims to the newest N and is a separate method rather than a hidden side effect of every `AddRecent`, keeping each operation predictable; the API can call both.

8. **Settings are a key→JSONB store.** `SetSetting(key, value any)` marshals client-side and upserts; `GetSetting` returns `json.RawMessage` + a `found bool` so the API can distinguish "unset" from `null`. `pgx.ErrNoRows` is the only sentinel used, in `settings.go` where the import belongs (each file carries its own imports — package-per-file style keeps `database.go` free of `pgx`'s value API).

9. **`Store` is the handler contract (§23); `PostgresStore` satisfies it with a compile-time assertion.** Handlers will depend on `Store`, so tests can swap in fakes later. `PostgresStore` is unexported-pooled; `Close()` is the only lifecycle leak.

10. **Tests against the real container, skipping cleanly elsewhere.** The container exposes `os_browser`/`osbrowser1user` (pre-created per §1) and the `.env` credentials connect. `testStore` loads config from the repo-root `.env` (found via `runtime.Caller`, since `go test` runs with the package dir as CWD), connects with `WithMigrations(false)`, applies migrations once, truncates the two tables, and skips the whole test with a clear message if Postgres is unreachable — so CI without a DB is green, and a live DB exercises the full path.

## Verification

- `go vet ./...` — clean.
- `go test ./src/server/database/` — 9 tests pass (3 unit, 6 live integration): unreachable-DB clean error, embedded migration content, DSN password round-trip, migrate idempotency (second run no-op, exactly 1 row in `schema_migrations`), upsert no-duplicates, order + prune, list limit, settings round-trip, settings overwrite.
- Full `go test ./src/server/...` — pass (config 7, disk 9, filesystem 27, git 11, network 11, database 9).
- Live check in the container: `recent_files`, `user_settings`, `schema_migrations` tables exist, owned by `osbrowser1user`, `schema_migrations` contains exactly `0001_init.sql`.
- `go build ./...` — pass; `server.exe` removed after build.

## Notes for Next Steps

- Assembly (step 11, §42): `Connect` with `WithRetryAttempts(3)` in `main`, then `Migrate` — or rely on `Connect`'s default migrations=true. The `Store` instance feeds the recent-files and settings HTTP handlers (step 10).
- The API should call `PruneRecent` alongside `AddRecent` when recording an open, or expose a combined handler.
- `WithConnectTimeout`/`WithMaxConns` exist but defaults are used by the server; they're there for tests and future tuning.
- The `.env` password is never logged — `config` already omits it; `databaseURL` only ever produces a URL that may be logged with the password visible, so the server must not log the DSN (it currently does not).
