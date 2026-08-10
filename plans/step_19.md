# Step 19: Filesystem Browser (List View + Navigation)

## Objective

Implement the core filesystem browsing experience in list view: breadcrumbs, back/forward, selection, opening, sorting, and pagination.

## References

- plan.md: §7 (Filesystem Browser), §9 (Navigation), §10 (Sorting), §11 (Large Directories)

## Prerequisites

- plans/step_17.md, plans/step_18.md

## Tasks

1. `views/FilesView.tsx`:
   - On mount/`openPath`, load directory via `fsList` with pagination when the directory is large.
   - Empty/loading/error states (errors shown as readable messages, plan.md §30).

2. `components/Breadcrumbs.tsx`:
   - Render the logical path segments; click a segment to navigate.
   - Show home root label for the top level.

3. `components/FileList.tsx`:
   - Columns: Name, Type, Size, Modified (plan.md §8 example).
   - Single click selects (opens details panel), double-click opens (dirs navigate, files preview), Enter opens selection (plan.md §9).
   - Sort controls per column (asc/desc) applied on the frontend (plan.md §10). For streamed/paginated data, indicate partial ordering (plan.md §31).
   - Keyboard: arrows move selection, Enter opens, Back navigates up.

4. Git indicator: for directories that are git repos show `[git]` and `[main • clean|changes]` badges using `/api/git/info` (plan.md §15, §34) — fetch lazily, never block listing.

5. `components/FileTree.tsx` and `components/DirectoryView.tsx` stubs (implemented in next step).

## Acceptance Criteria

- Browsing `/home/$USER` works end-to-end in list view.
- Breadcrumbs, back/forward, selection, open-on-Enter/double-click work.
- Sorting by name/size/type/modified with direction works on complete datasets.
- Large directories paginate with a clear "more" affordance.
- Git badges appear without breaking browsing.
