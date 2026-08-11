# Step 17: Frontend Stores

## Objective

Implement the SolidJS application stores for all global state (plan.md §27).

## References

- plan.md: §27 (Frontend State), §10 (Sorting), §7 (Filesystem Browser), §17 (Sidebar)

## Prerequisites

- plans/step_16.md (services/types)

## Tasks

1. `stores/navigation.ts`:
   - Current location, history (back/forward stacks), navigation functions (`openPath`, `goBack`, `goForward`).
   - Paths represented as root-relative logical paths (plan.md §33).

2. `stores/filesystem.ts`:
   - Current directory listing; selected item; sort field + direction (name/size/type/modified, asc/desc — plan.md §10).
   - Pagination state for large directories (cursor/has_more) and a flag indicating "complete vs streamed" so UI does not pretend global sorting applies to partial data (plan.md §11, §31).
   - Loading/error state.

3. `stores/view.ts`:
   - Global view mode: `list | tree | directory` (plan.md §8, §45).
   - Sidebar expanded/collapsed (plan.md §17).

4. `stores/details.ts`:
   - Details panel open/closed + selected item info (plan.md §18).

5. `stores/settings.ts`, `stores/recent.ts`, `stores/network.ts`, `stores/disks.ts`, `stores/search.ts`, `stores/preview.ts`:
   - Settings loaded from `/api/settings`.
   - Recent files list.
   - Network/disk data.
   - Search state (query, results, running).
   - File preview state (open file, mode).

6. Use SolidJS `createStore`/`createSignal` primitives. No Redux or large state library (plan.md §27).

## Acceptance Criteria

- All state listed in plan.md §27 is represented in stores.
- Navigation history back/forward works at the store level.
- View mode is global and shared across pages.
- Stores expose derived selectors for the generic view components.
