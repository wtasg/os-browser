# Step 03: Frontend — Data Layer (Types, API Client, Stores)

## Objective

Add the frontend foundation for Favorites and typed Settings: TypeScript types, API client methods, the favorites store, the upgraded settings store, and one-time loading at application boot. Later steps (sidebar, file list, settings view) consume these stores.

## References

- plan.md: §3 (Favorites — frontend state), §12 (TS settings model), §14 (Wire Protocol — JSON bodies, `~/` paths), §17 / §43 (O(1) favorites lookup Set), §37 (Frontend Architecture Requirements), §38 (State Management), §44 (File Matrix — `types/index.ts`, `services/api.ts`, `stores/favorites.ts`, `stores/settings.ts`, `stores/view.ts`)

## Prerequisites

- plans/2/step_01.md (favorites API), plans/2/step_02.md (typed settings API)

## Tasks

1. **Types** — `src/client/types/index.ts` (plan.md §12, §37):
   - Add `Favorite` interface (`id`, `path`, `name`, `file_type`, `favorited_at`).
   - Extend `ActivePage` with `'favorites' | 'settings'`.
   - Replace the loose `Settings = Record<string, unknown>` with the typed model:

     ```ts
     type Settings = {
       show_hidden: boolean;
       default_view: 'list' | 'tree' | 'directory';
       default_search_mode: 'filename' | 'text';
       max_search_results: 50 | 100 | 250 | 500;
     };
     ```

2. **API client** — `src/client/services/api.ts`:
   - Add a `putJSON` helper (the backend registers `PUT /api/settings` but `settingsPut` currently sends `POST` — fix it to use `PUT`).
   - `favoritesList(): Promise<Favorite[]>`
   - `favoritesAdd(input: { path: string; name: string; file_type: string }): Promise<Favorite>`
   - `favoritesDelete(id: number): Promise<Favorite[]>` (passes `{ "id": id }` in request body).
   - `settingsGet()/settingsPut(settings)` retyped to `Promise<Settings>`.
   - Update `fsList`, `fsSearch`, and `fsTextSearch` to send `POST` requests using `postJSON` with request bodies (`{ path }` and `{ query, root, max_results }`) matching plan.md §14 (do not pass paths in query parameters).
   - Keep the `~/` application path form on the wire for favorites (do not run favorites paths through the query-parameter `wirePath` helper).

3. **Favorites store** — `src/client/stores/favorites.ts` (NEW, plan.md §17, §38, §42):
   - State: `favorites: Favorite[]` + an internal `Set<string>` of paths for O(1) lookup; `loading`, `loaded`, `error`.
   - `load()` — fetch once at boot (`favoritesList`).
   - `isFavorite(path: string): boolean` — O(1) Set check used by `FileList` rows.
   - `toggle(path, name, file_type)` — optimistic add/remove; on API failure revert the local state and surface an error message (plan.md §42); expose the last error for a notification.
   - `remove(id)` — used by sidebar/favorites view deletion.

4. **Settings store** — `src/client/stores/settings.ts` (MODIFY):
   - Replace the flat `Record` state with the typed `Settings` model + centralized defaults mirroring the backend.
   - `load()` from `settingsGet`; `update()` via `settingsPut`.
   - Keep `set(key, value)` for local toggling (e.g. Hidden toggle) that does not persist until saved.

5. **View store** — `src/client/stores/view.ts` (MODIFY): the page union type gains `'favorites' | 'settings'`; no behavior change beyond typing. Apply `settings.default_view` to `viewStore.state.mode` on boot.

6. **Boot loading** — wire one-time initialization in `main.tsx`/`App.tsx` (plan.md §12 "loads the settings model during application initialization"): on mount, load favorites and settings in parallel; apply `default_view`, `show_hidden`, `default_search_mode`, `max_search_results` to the relevant stores. Do not block first render on these loads.

7. **Verify** — `npx tsc --noEmit` and `npm run build` pass; the favorites/settings requests fire on boot against a running backend.

## Acceptance Criteria

- Types updated; `ActivePage` includes `favorites`/`settings`; typed `Settings` model in use.
- API client exposes favorites CRUD (JSON bodies) and a working typed `PUT /api/settings`.
- `favoritesStore` loads once on boot and provides an O(1) `isFavorite` lookup.
- `settingsStore` is typed with centralized defaults and boot-time application.
- `npm run build` passes.
