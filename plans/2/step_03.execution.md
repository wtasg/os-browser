# Step 03 Execution Log

Status: **Complete** — Date: 2026-08-11

## Objective

Add the frontend data layer for Favorites and typed Settings: TypeScript types, API client methods, the favorites store, the upgraded settings store, and one-time loading at application boot. No UI behavior changes — later steps (sidebar, file list, settings view) consume these stores.

## Files

### Modified

| Path | Change |
| --- | --- |
| `src/client/types/index.ts` | `ActivePage` extended with `'favorites' \| 'settings'`; loose `Settings = Record<string, unknown>` replaced with the typed model from plan.md §12. `Favorite` was already present. |
| `src/client/services/api.ts` | Added `putJSON` helper; `settingsPut` now sends `PUT /api/settings` (was `POST`); renamed favorites methods to `favoritesList` / `favoritesAdd(input)` / `favoritesDelete(id)` with JSON bodies; removed the unused `favoriteNames` client method. |
| `src/client/stores/favorites.ts` | Rewritten per step_03 task 3 (see Design). |
| `src/client/stores/settings.ts` | Rewritten to the typed model with centralized defaults. |
| `src/client/stores/search.ts` | Added `maxResults` state + `setMaxResults`; `run()` uses the configured cap for `max_results` and the truncation flag. |
| `src/client/stores/view.ts` | Type-only: the `ActivePage` union now includes favorites/settings (union lives in `types/index.ts`); comment updated. |
| `src/client/App.tsx` | Boot-time initialization: parallel `favoritesStore.load()` + `settingsStore.load()`, then `applySettings` pushes `default_view` → `viewStore`, `default_search_mode`/`max_search_results` → `searchStore`. First render is not blocked. |
| `src/client/components/DetailsPanel.tsx` | Migrated from `isFavoritePath`/`favoritePath`/`add`/`remove` to the new `isFavorite`/`toggle` API. |
| `src/client/components/FavoritesDropdown.tsx` | `state.items` → `state.favorites`. |
| `src/client/stores/README.md`, `src/client/services/README.md` | Updated to reflect new stores/methods. |

## Design

- **Types**: `Settings` is now a closed union type with literal allowed values (`default_view`, `default_search_mode`, `max_search_results`) mirroring the backend validation. `ActivePage` includes `'favorites' | 'settings'` for the later views.
- **API client**: `favoritesAdd` takes the caller-supplied `{ path, name, file_type }` and sends it verbatim — the store is responsible for the `~/` application-path form, which is never routed through the query-parameter `wirePath` helper (plan.md §14). `favoritesDelete` sends `{ "id": id }` in a DELETE body. `settingsPut` uses the new `putJSON`.
- **Favorites store**: holds `favorites: Favorite[]` plus a reactive `createMemo(() => new Set(favorites.map(f => f.path)))` derived index so `isFavorite(path)` is O(1) (plan.md §17, §43) while still re-rendering star indicators on change. `load()` is idempotent (fetch once at boot). `toggle(path, name, file_type)` and `remove(id)` are optimistic (plan.md §42): local state updates immediately; on API failure the entry is re-inserted at its original index and `state.error` surfaces the message. `toggle`-add uses a temporary negative id that the server-created record replaces on success.
- **Settings store**: initial state is `{ ...SETTINGS_DEFAULTS }` (mirrors the backend defaults from step_02), so the model is always complete even before `/api/settings` resolves. `load`/`update` hit the API; `set(key, value)` remains a local-only toggle (e.g. the Hidden control) that persists only when `update` is called.
- **Boot**: `App.tsx` fires `Promise.all([favoritesStore.load(), settingsStore.load()])` on mount (non-blocking) and then applies `default_view` to `viewStore`, and `default_search_mode` + `max_search_results` to `searchStore`. `show_hidden` stays in `settingsStore.state.settings.show_hidden`, read directly by the list/tree/directory and search views per plan.md §10.

## Challenges

1. **O(1) lookup vs SolidJS reactivity.** A plain `Set` is O(1) but non-reactive, so stars wouldn't repaint. Solved with `createMemo` deriving the Set from the reactive `favorites` array — O(1) reads with reactive updates.
2. **Optimistic toggle semantics.** A single `toggle` must cover both add and remove and be safe to reverse. Implemented with a temp negative-id entry for adds and original-index re-insertion for reverts.
3. **Dead client code.** The old `favoriteNames` method wrapped `GET /api/favorites/names` but had no callers; the step-03 client API enumerates exactly the three favorites methods, so the unused method was dropped (the backend endpoint is untouched and remains).

## Verification Results

- `npm run typecheck` (`tsc --noEmit`) — passes
- `npm run build` (tsc + vite) — passes, 55 modules
- `go test ./src/server/...` — passes (backend untouched by this step)
- Acceptance criteria from step_03: typed `Settings` in use, `ActivePage` includes favorites/settings, client exposes favorites CRUD + typed `PUT /api/settings`, favorites load once at boot with O(1) `isFavorite`, settings store typed with centralized defaults + boot application, build passes — all met.

## Notes for the Next Steps

- **Star column in `FileList`** (later step): call `favoritesStore.toggle(item.path, item.name, item.type)` from the star button with `e.stopPropagation()`. `isFavorite(item.path)` is O(1) per row.
- **Settings view**: `settingsStore.set(...)` for local tab edits, `settingsStore.update(settings)` to persist via `PUT /api/settings`. The backend accepts the full model or a subset.
- **Hidden toggle**: reads/writes `settingsStore.state.settings.show_hidden`; it is a client-side presentation directive — the server always sends hidden entries (plan.md §10).
- **Search defaults**: `searchStore.state.maxResults` / `setText` are already wired to settings at boot; `SearchBar`'s mode dropdown (a later step) should initialize from `settingsStore.state.settings.default_search_mode`.
- The temp negative `favorite.id` used during optimistic add is replaced by the server record on success; consumers must not persist client-constructed ids.
