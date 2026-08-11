# Step 24 Execution Log: Recent Files View

Status: **Complete** — Date: 2026-08-11

## What Was Built

The Recent Files view (plan.md §13) lists PostgreSQL-backed recent-file records newest-first. It loads `GET /api/recent` on view entry, renders Name / Path / File type / Opened at columns, and follows the app's cross-directory list convention: single-click shows the containing directory, double-click/Enter opens the file in the preview and re-records its timestamp server-side (the upsert moves it to the top without duplicates). Empty, error, and "showing latest N" capped states are handled. While completing it, a latent interaction bug shared with the Search view was found and fixed.

## New/Changed Files

- `client/views/RecentFilesView.tsx` — (new) recent-file table: header columns Name, Path, File type, Opened at; rows show `basename`, full path, a `FILE_TYPE_LABELS` mapping (text/markdown/pdf/image; unknown types fall back to the raw string), and `formatTime(opened_at)`; Loading / "No recent files." / error / capped-note states; reloads on view entry.
- `client/utils/delayedClick.ts` — (new) `createDelayedOpen()`: disambiguates single-click navigation from double-click open by deferring the single-click action briefly and cancelling it when a second click arrives.
- `client/views/SearchView.tsx` — file rows now use `createDelayedOpen()` (single-click still shows the containing dir, double-click now actually opens; previously the second click never landed).
- `client/stores/recent.ts` — exports `RECENT_LIMIT = 50` and adds a `truncated` flag (true when the returned list is at the cap); `load()`/`add()` are race-guarded with `requestId`; `add()` returns the fresh list from the server response.
- `client/App.tsx` — `recent` page renders `<RecentFilesView />` (was a "lands in a later step" stub).
- `client/index.css` — recent view grid + row styles.

## Design Decisions & WHY

1. **Load on view entry.** A `createEffect` reloads `GET /api/recent` whenever the page becomes `recent`, so opens recorded anywhere (filesystem, search, preview) are reflected without a global event bus (§13).
2. **`truncated` mirrors the server cap.** The server keeps only the newest `defaultRecentLimit` (50); the client sets `truncated` when `items.length >= RECENT_LIMIT` and shows "Showing the latest 50 — older entries are not kept (§13)" instead of implying the list is complete.
3. **`add()` returns the fresh list.** `POST /api/recent` responds with the updated list; `add()` swaps it in directly (no second fetch). Race-guarded so an in-flight `load()` can't overwrite the newer `add()` result.
4. **File-type label map.** Recents store a mode string (`text`/`markdown`/`pdf`/`image`); the view maps to human labels and falls back to the raw value for unknown/legacy types.
5. **Single vs double click — fixed with a shared util, not a redesign.** Rows navigate on single-click, so the view unmounts before a second click can fire `dblclick`. The standard fix (defer the single-click ~250ms, cancel on the second click) is implemented once in `utils/delayedClick.ts` and reused by SearchView, which had the identical latent bug.

## Bugs Found & Fixed While Completing

1. **Double-click never opened recent files (nor search file rows).** Single-click navigated to the containing directory and unmounted the view; the second click of a double-click then landed on a detached element. Reproduced for SearchView too (its step-23 E2E had only exercised single-click). Fixed with `createDelayedOpen()` in both views.
2. **Recent store `add()` didn't reflect the server response.** The store's `add()` (from step 17) ignored the returned list; now it commits it, so reopening a file immediately moves it to the top of the UI without a refetch.

## Verification

- `npx tsc --noEmit` and `npm run build` — pass (dist `index-C4WwZi_R.js` 55.76 kB).
- `go test -count=1 ./...` — all 10 packages pass; `go vet ./...` clean.
- Store-level SSR test (`/tmp/opencode/recent_store_test.mjs`) against the live backend + mock clients — pass: load returns items newest-first with all fields; `add()` upserts and moves the file to the top with no duplicates; `add()`/`load()` failures surface a readable error and never leave `loading` stuck; exactly-50 results set `truncated=true`, 49 set `false`; a stale `load()` that resolves after a newer `add()` is discarded.
- Live headless E2E (`/tmp/opencode/recent_e2e.mjs`, Playwright chromium, real backend + Vite): empty state; 4 rows render newest-first with all columns; single-click shows the containing dir (Home); double-click opens `.bashrc` in the preview; reopening keeps it on top; seeding 50 rows renders exactly 50 with the capped note; zero page/console errors.
- Search regression (`/tmp/opencode/search_regression.mjs`): single-click still navigates; double-click now opens the preview; Enter opens; zero errors.

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| Recent files list renders from the database | ✅ |
| Opening a file (from anywhere) moves it to the top / updates its timestamp without duplicates | ✅ |
| Empty and error states are handled | ✅ |

## Next Steps

- Step 25: Network/Disks views (stores and endpoints already exist; reuse the listing patterns).
