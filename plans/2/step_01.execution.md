# Step 01 Execution Log

Status: **Complete** — Date: 2026-08-11

## Objective

Add the Favorites feature to the Go backend: the `favorites` table migration, the four database store methods, the REST endpoints, the application-path (`~/`) representation, and the migration of the path-bearing filesystem endpoints (`list`/`search`/`text-search`) to POST with JSON request bodies (plan.md §3, §14, §15, §16).

## Files

### Created

| Path | Purpose |
| --- | --- |
| `src/server/database/migrations/0002_favorites.sql` | `favorites` table (BIGSERIAL id, path UNIQUE, name, file_type, favorited_at). Embedded via `//go:embed` and applied automatically by `Migrate()` (recorded in `schema_migrations`). |
| `src/server/database/favorites.go` | `Favorite` model + `PostgresStore` methods: `AddFavorite` (upsert on path via `ON CONFLICT ... DO UPDATE` incl. `favorited_at = now()`), `RemoveFavorite` (by DB id, no-op when missing), `ListFavorites` (`favorited_at DESC`), `IsFavorite`. |
| `src/server/api/favorites.go` | Handlers: `handleFavoritesList` (GET, newest first), `handleFavoriteAdd` (POST, validates via `fs.Stat`, stores `~/` form, 201 + single favorite), `handleFavoriteRemove` (DELETE body `{id}`, returns updated list), plus the `GET /api/favorites/names` helper added for the toolbar dropdown (proactively — not part of the step_01 spec). |
| `src/server/api/favorites_test.go` | API tests: lifecycle (add → list → names → delete), client-supplied name/file_type honored, out-of-root rejection, missing path, bad id, store-unavailable 503. |
| `src/client/stores/favorites.ts` | Frontend favorites store (add/remove/list, `isFavoritePath` via app-path lookup, `fromAppPath` navigation). |
| `src/client/components/FavoritesDropdown.tsx` | Toolbar dropdown of favorite filenames, click-to-navigate. |

### Modified

| Path | Change |
| --- | --- |
| `src/server/database/database.go` | `Store` interface extended with the four favorites methods. |
| `src/server/filesystem/path.go` | Added `AppToLogical` / `LogicalToApp` (application ↔ logical conversion, no symlink resolution), `ErrUnsupportedOperation`. |
| `src/server/api/filesystem.go` | `handleList`, `parseSearch`/`handleSearch`, `handleTextSearch` migrated from GET+query params to POST+JSON bodies. |
| `src/server/api/server.go` | Routes: `POST /api/filesystem/{list,search,text-search}`, `GET/POST/DELETE /api/favorites`. CORS `Access-Control-Allow-Methods` now includes `DELETE`. |
| `src/server/api/errors.go` | `ErrUnsupportedOperation` → 501 `unsupported`. |
| `src/server/api/api_test.go`, `safety_test.go`, `providers_test.go` | List/search tests moved to POST bodies; safety tests rewritten for the new verb contract; `fakeStore` extended with favorites + upsert semantics. |
| `src/server/database/database_test.go` | `testStore` truncates `favorites`; added `TestFavoriteAddUpsertNoDuplicates`, `TestFavoriteOrderingAndRemove`. |
| `src/server/api/README.md` | Route registry updated for the new verbs and favorites endpoints. |
| `src/client/services/api.ts` | `fsList`/`fsSearch`/`fsTextSearch` → POST; added `favoritesList`, `favoriteAdd` (sends `appPath` `~/...`), `favoriteRemove` (DELETE body `{id}` → updated list), `favoriteNames`. |
| `src/client/types/index.ts`, `utils/path.ts` | `Favorite` type; `fromAppPath` helper. |
| `src/client/components/DetailsPanel.tsx`, `NavigationBar.tsx`, `index.css` | Star toggle in the details header; favorites dropdown mounted in the nav bar (preemptive frontend work for the later steps). |

## Key Design Points

- **Application path form** (`AppToLogical`/`LogicalToApp`): DB records and API payloads use `~/...` (root = `~`). The handler converts the client path → logical → validates via `s.fs.Stat` (read-only) → stores `~/...`. Absolute paths outside the root are rejected (`invalid_path`); symlinks are stored superficially, never resolved (§3).
- **DELETE by id, never by path** (`favoriteRemoveRequest{ id }`). Re-favoriting a path upserts the single row and bumps `favorited_at` to the top of the list.
- **POST body** accepts `{ path, name, file_type }`; `name`/`file_type` are honored when present, otherwise derived from the validated stat.
- **No filesystem writes** — favorites handlers only `fs.Stat`. The safety suite enforces the read-only contract.

## Challenges

1. **Spec deviation caught at review.** Initial implementation used `DELETE /api/favorites/{id}` (path param) and a POST body of only `{path}`; the CORS allow-list lacked `DELETE`. Compared against plan.md §3/step_01 acceptance criteria and realigned to `DELETE /api/favorites` body `{id}`, `{ path, name, file_type }`, and CORS `GET, POST, PUT, DELETE, OPTIONS`.
2. **Safety tests conflicted with the new verb design.** `TestNoDestructiveFilesystemRoutes`/`TestReadOnlyVerbsOnly` asserted POST was rejected on *every* filesystem route. Rewrote them to assert the real invariant: no verb mutates the tree — write-intent verbs (PUT/PATCH/DELETE) rejected; POST served only on body-carrying read endpoints, with a post-request tree-unchanged check.
3. **Go `ServeMux` 405 vs the catch-all.** Method mismatches return a plain-text 405; the `/` catch-all intercepts unmatched GET paths, so `GET /api/filesystem/list` falls through to the structured 404. Test expectations adjusted accordingly.
4. **URL-decoding asymmetry.** Query params are percent-decoded by net/http; JSON bodies are not. `{"path":"..%2f.."}` is a literal filename, not a traversal — traversal tests use raw `../..` in bodies.
5. **Client `request<T>` JSON-parses all 2xx bodies**, so a 204 DELETE would throw. Resolved by having DELETE return the full updated list (200), which the spec permits ("updated list or success response") and which lets the store update without a refetch.
6. **`fakeStore` needed upsert semantics** (replace-by-path, keep id) to mirror the DB `ON CONFLICT` so the idempotent re-add test holds.

## Verification Results

- `go build ./...` — passes
- `go vet ./src/server/...` — passes
- `go test ./src/server/...` — passes (all packages)
- `gofmt -l src/server/` — clean
- `npm run typecheck` — passes
- `npm run build` — passes (dist generated)

Note: `database` integration tests (incl. the new favorites store tests) require a reachable Postgres via `.env` and skip otherwise — the same pattern as the baseline.

## Notes for the Next Step (Frontend)

- The client API layer is already wired: `favoritesList`, `favoriteAdd` (sends `~/...` app form), `favoriteRemove` (DELETE `{id}`, returns the updated list consumed directly by the store), `favoriteNames`, `fsList`/`fsSearch`/`fsTextSearch` via POST. Step_02 should build on it rather than re-derive the wire shape.
- **Preemptive work to re-scope against step_02:** `stores/favorites.ts`, `FavoritesDropdown.tsx`, the `DetailsPanel` star, and the `/api/favorites/names` endpoint were added ahead of the frontend step. plan.md §8 wants a full **sidebar Favorites section** with `[Open Favorites]` → `FavoritesView`, plus `isFavorite` O(1) checks via a `Set` loaded at init — the toolbar dropdown is not a substitute. Decide whether to keep `/api/favorites/names` or drop it if unused.
- **`page` vs `cursor`:** plan.md §14's example shows the list body as `{ path, page, page_size }`, but the implementation uses `{ path, page_size, cursor }` — the pre-existing cursor-pagination subsystem (§31), kept per §46 (do not rewrite). The frontend's "Load More" must send `cursor`/`next_cursor`, not page numbers.
- **POST validation is authoritative:** `name`/`file_type` come from the server stat when the client sends only `path` (recommended — §13 do not trust the client).
- **Ordering/upsert semantics to reflect in UI:** re-favoriting a path moves it to the top (`favorited_at` refreshed); removal is by numeric id, so the UI must track ids, not paths.
- **Symlinks:** favorites store the superficial path (§3) — the frontend must not attempt to canonicalize favorite paths before navigation; `fromAppPath` only strips `~/`.
