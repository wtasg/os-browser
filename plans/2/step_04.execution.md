# Step 04 Execution Log

Status: **Complete** — Date: 2026-08-11

## Objective

Redesign the sidebar into the three flex sections (User Locations, Favorites, System) and add the new `FavoritesView` main-content page. The Favorites section is independently scrollable so a large favorites list never breaks the sidebar (plan.md §3).

## Files

### Modified

| Path | Change |
| --- | --- |
| `src/client/components/Sidebar.tsx` | Rewritten into a vertical flex column with the three sections (see Design). |
| `src/client/views/FavoritesView.tsx` | NEW — Favorites collection page (see Design). |
| `src/client/App.tsx` | Added `<Match when={page() === 'favorites'}>` rendering `FavoritesView`. |
| `src/client/index.css` | Sidebar section layout (flex column, scrollable favorites list, bottom-anchored System), section headers, location/favorite rows, missing badges, collapsed-mode hiding, and the favorites-view results table. |
| `src/client/views/README.md` | Added `FavoritesView` row. |
| `src/client/utils/favorites.ts` | NEW — shared `createFavoriteStatus` hook (existence/missing tracking via `fsStat`). |

## Design

- **Sidebar** (`Sidebar.tsx`): `display:flex; flex-direction:column` with the brand header + collapse control preserved. Three sections inside `sidebar-nav` (`flex:1; min-height:0`):
  - **Section 1 — User Locations** (`data-testid="recent-section"`): "Recent Files" header button → `page='recent'`; then Home (`/`), Documents, Downloads, Pictures, Videos rows that navigate to `filesystem` at that path. Each location is stat'd once via `fsStat`; a missing directory renders greyed-out and disabled — never created (§7).
  - **Section 2 — Favorites** (`data-testid="favorites-section"`): `[Open Favorites]` header button (`data-testid="favorites-open"`) → `page='favorites'`; a scrollable list (`flex:1; min-height:0; overflow-y:auto`) of favorite rows with a solid star, each navigating to the directory (directory favorites) or opening the preview (file favorites). Empty-state text when none exist.
  - **Section 3 — System** (`data-testid="system-section"`): Disks + Network links, anchored to the bottom (`margin-top:auto`).
  - Collapsed mode hides labels/lists via CSS; the brand header and expand/collapse control keep working. Search is removed from the sidebar (moves to the top bar in step 05).
- **Missing favorites** (§19): the shared `createFavoriteStatus(fav)` hook (`utils/favorites.ts`) stats the favorite's logical path once per row and exposes `exists`/`missing`/`loading`. Missing rows render with a `Missing` badge and greyed-out styling; clicking surfaces an inline error and does not navigate. The database record is never deleted.
- **FavoritesView**: table of favorites (Name+star, Path, Type, Added, state column) sorted newest-first (server order). Directory favorites navigate to `filesystem`; file favorites open the preview and call `recentStore.add(path, file_type)` — §18 keeps favorites and recents independent (deleting a favorite never removes its recent entry, and recents never auto-favorite). Loading / error / empty states included, and the list refreshes from the DB whenever the view is shown.

## Challenges

1. **Existence checks without hammering the server.** Every location + favorite row needs a `fsStat`. Solved with Solid `createResource` keyed on the (stable) path — exactly one request per row, fetched on mount and retained while mounted. The resource's reactive `.loading`/`.error`/value getters drive the greyed/missing state.
2. **Distinguishing "not found" from transient errors.** Any `fsStat` failure is treated as missing/unavailable for rendering purposes (greyed out, refuses navigation). Plan §19's "keep the record, surface an error" is honored for favorites; locations are simply disabled.
3. **Missing rows must stay clickable** (to surface the error) while still refusing to navigate — so they are *not* disabled buttons; the click handler checks `status.missing()` and shows the inline note instead.

## Verification Results

- `npm run typecheck` (`tsc --noEmit`) — passes
- `npm run build` (tsc + vite) — passes (57 modules)
- `go test ./src/server/...` — passes (backend untouched)
- Acceptance criteria from step_04: three-section sidebar, independently scrollable favorites list (`overflow-y:auto`) that cannot push System off-layout, `[Open Favorites]` opens the view, favorites navigate/open correctly, missing favorites show a badge + error without being deleted, all §31 sidebar `data-testids` present, build passes — all met.

## Notes for the Next Steps

- **FileList star column** (later step) can reuse `favoritesStore.isFavorite(item.path)` + `toggle(item.path, item.name, item.type)` with `e.stopPropagation()`.
- **Top bar** (step 05) takes over Search (removed from the sidebar here) and adds Hidden + View selector + Settings + Live controls; the sidebar's `section-header`/`nav-item` styling is reusable.
- The `createFavoriteStatus` hook is the single source of truth for the missing state; later "Missing" UI in other listings can reuse it.
