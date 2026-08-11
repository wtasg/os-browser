# Step 06: Frontend — Favorite Star Column & Hidden Files Toggle

## Objective

Add the favorite star toggle as column 1 of the file list with optimistic updates, and implement the Hidden files toggle as a client-side presentation filter across List, Tree, Directory, and Search views.

## References

- plan.md: §3 (Favorite Toggle in File Listings), §10 (Hidden Files Toggle — behavior, backend unchanged, frontend filtering), §17 / §43 (O(1) favorite check), §42 (Error Handling — optimistic revert), §44 (File Matrix — `FileList.tsx`, `NavigationBar.tsx` hidden control, `stores/filesystem.ts`, `stores/tree.ts`)

## Prerequisites

- plans/2/step_03.md (favorites + settings stores), plans/2/step_05.md (Hidden button exists in top bar)

## Tasks

1. **Favorite star column** — `src/client/components/FileList.tsx` (plan.md §3):
   - Column 1 = star toggle: empty star (`☆`) for non-favorites, solid/gold star (`★`) for favorites.
   - Clicking the star toggles the favorite via `favoritesStore.toggle(path, name, file_type)`.
   - The star click **must call `e.stopPropagation()`** so it does not select or open the file/row.
   - Optimistic update in `favoritesStore`; on API failure revert local state and display an error notification (§42).
   - Per-row favorite check is O(1) via the store's path Set (§17, §43); never query the server per row.

2. **Hidden files filtering** (plan.md §10) — a hidden entry is one whose basename starts with `.`:
   - List view: filter rows in `FileList` when `show_hidden` is off.
   - Directory grid: filter the entries produced by `FilesView.entries()` / `DirectoryView` when off.
   - Tree view: filter children in `FileTree`/`treeStore` when off.
   - Search results: filter hidden results in `SearchView` when off (search itself still searches hidden files).
   - The server is never told about the toggle — it already sends hidden entries and hidden search results. No `ShowHidden`/`show_hidden` parameter is added to `ListOptions` or the list/search APIs (§10).

3. **Wire the Hidden toggle** — the button created in Step 05 (`data-testid="hidden-toggle"`):
   - Reads/writes `show_hidden` in the settings store (local `set`, persisted via Settings view in Step 07).
   - `aria-pressed` reflects the current state; `title`/`aria-label` explain the control.

4. **Git detection** — must remain functional regardless of whether `.git` is visually hidden (§10). Do not tie the hidden filter into Git badge logic.

5. **Search behavior** — hidden files are always searchable; the toggle only controls whether hidden *results* are displayed (§10). This is a presentation preference, not a security boundary.

6. **Verify** — `npx tsc --noEmit` and `npm run build` pass; manual smoke: toggling Hidden shows/hides `.hidden-file`/`.hidden-directory` in all four views.

## Acceptance Criteria

- Star column is the first column; toggling works with `stopPropagation`, optimistic update, and revert + error notification on failure.
- Hidden entries hidden when toggle is OFF, visible when ON, in List, Tree, Directory, and Search views.
- No backend filtering changes; server continues to return hidden entries.
- `npm run build` passes.
