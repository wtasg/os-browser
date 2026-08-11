# Step 23 Execution Log: Search UI

Status: **Complete** — Date: 2026-08-11

## What Was Built

Filename/path search (`find`-like) and text search (`grep`-like) are now usable from the UI (plan.md §12, §30, §31). A `SearchBar` (mode toggle Text/Filename, whole-home vs current-folder scope, submit) drives the existing search store, and `SearchView` renders filename results as Path/Name/Type/Size/Modified rows and text results as `path:line` snippets. Results navigate: single-click on a file row goes to its containing directory, double-click/Enter opens (directories navigate, files open in the preview); a text result opens the file in the preview. Running, error, no-matches, and truncated states are surfaced, and the query box resets to the idle hint when cleared.

## New/Changed Files

- `client/components/SearchBar.tsx` — (new) mode toggle (Text ↔ Filename), query input, scope toggle (All files ↔ Current folder), submit; mode/scope changes re-run an in-flight-able search when the query is non-empty; inline "Searching…" status (§30).
- `client/views/SearchView.tsx` — (new) results renderer: filename rows with the five §12 columns, text rows with `path:line` + snippet; single-click → containing dir, double-click/Enter → open; running/error/empty/truncated states (§30, §31); clearing the query resets to the idle hint.
- `client/stores/search.ts` — race-guarded `run()` (only the latest request may commit results or clear `running`); `truncated` flag set when the backend returns the result cap; `clear()` invalidates in-flight requests and resets `running`; `SEARCH_MAX_RESULTS` export (200).
- `client/services/api.ts` — **bug fixes**: `fsSearch`/`fsTextSearch` now unwrap the backend's `{"results": [...]}` envelope (they previously treated the object as a bare array, breaking at runtime); `maxResults` is mapped to the wire param `max_results` (previously sent as `maxResults`, which the backend ignored so the cap never applied); `recentAdd` now applies the single `wirePath` boundary conversion (previously a leading-slash path like `/hello.txt` from a search result made `POST /api/recent` return 400).
- `client/App.tsx` — `search` page renders `<SearchView />` (was a "lands in a later step" stub).
- `client/components/Sidebar.tsx` — "Search" nav item.
- `client/index.css` — search view, toolbar/scope buttons, filename result grid, text result rows, partial-note styles.

## Design Decisions & WHY

1. **Submit-triggered, not debounced.** §12 gives no latency requirement; a submit button plus auto-rerun on mode/scope change is predictable and keeps debounce timer lifecycle out of the store.
2. **Race-guard in the store, mirroring `details.ts`.** Mode/scope toggles fire searches back-to-back; a stale slow response must not overwrite a newer fast one. The `requestId` guard (bumped on every `run()` and `clear()`) ensures only the latest request commits, and `clear()` also resets `running` so the UI can't get stuck on "Searching…".
3. **`truncated` = result count at cap.** The backend's search response is just `{results}`; the client infers partial state from `len >= SEARCH_MAX_RESULTS` and surfaces the §31 caveat ("results are capped… narrow your query") instead of claiming global completeness.
4. **Scope persistence across modes.** Mode and scope live in one global store; toggling Text↔Filename keeps the chosen scope, so "Current folder" means the same place in both modes. The E2E exercises this.
5. **Path normalization at the API boundary only.** `recentAdd` was the one path-taking call missing `wirePath`; opening a file from SearchView (results can carry a leading slash) 400'd the recents call. Everything path-shaped now converts exactly once, at the boundary (§33).

## Bugs Found & Fixed While Completing

1. `fsSearch`/`fsTextSearch` parsed the backend envelope as a bare array → `results.map is not a function`. Fixed by unwrapping `SearchResponse`.
2. `maxResults` was sent as `maxResults=` (camelCase) but the backend reads `max_results` → the 200-result cap never applied (205 rows rendered). Fixed the param mapping.
3. `recentAdd` omitted `wirePath` → `POST /api/recent` 400 for leading-slash paths from search results. Fixed.
4. Search store was not race-guarded (the repo pattern since step 21). Fixed with `requestId`.
5. After clearing the query, stale results lingered under the idle hint. Fixed with a query-empty → `clear()` effect in `SearchView`.

## Verification

- `npx tsc --noEmit` and `npm run build` — pass (dist `index-aLsI-ibl.js` 52.94 kB).
- `go test -count=1 ./src/server/...` — all 10 packages pass; `go vet ./...` clean.
- Store-level SSR test (`/tmp/opencode/search_store_test.mjs`) against the live backend + mock clients — all assertions pass: empty-query no-op; filename search returns 3 results; text search returns `path:line` snippets; scope root narrows to the current folder; no-match yields empty results; a bad root surfaces "Not found" without crashing; the race-guard discards a stale response that resolves after a newer one; `clear()` invalidates an in-flight request and resets `running`; exactly-cap results set `truncated=true` while below-cap sets `false`.
- Live headless E2E (real backend on 25001 with a temp filesystem root + Vite on 25002, Playwright chromium): idle hint; filename search "report" renders 3 rows with all five columns; single-click on a file row navigates to its containing directory (breadcrumbs update); All-files vs Current-folder scope narrows results; text search "search-me" renders `path:line` rows with snippets; clicking a text result opens `hello.txt` in the preview with its content; clearing the query returns to the idle hint; zero console/page errors and zero 4xx/5xx responses.
- Truncation E2E (seeded 205 matching files): exactly 200 rows render and the "Results are capped at 200" notice appears.
- Recents: opening a file from a search result records it (`POST /api/recent` 201) with the correct `file_type`; the 400 is gone.

## Notes

- No client-side JS test runner exists in the repo; verification follows the established `tsc` + build + store-level SSR + live headless pattern.
- The temp filesystem root, seeded files, and temporary E2E scripts live in `/tmp/opencode/` and are not part of the repo.
- A backend inconsistency is noted but untouched: search results report paths without a leading slash when a non-root scope is used (`reports/x` vs `/reports/x`), matching the list endpoint's wire convention; the client normalizes paths, so this is benign (§33).

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| Filename and text search both work from the UI | ✅ |
| Results are navigable (open files, go to containing directory) | ✅ |
| Search state (running, error, truncated/has_more) reflected in the UI | ✅ |
| Backend bounds respected with a truncation notice (§31) | ✅ |
| Search failures surface readable errors and never crash the app (§30) | ✅ |

## Next Steps

- Step 24: Recent Files page (list stored recent entries, click to re-open); the store/endpoints already exist.
