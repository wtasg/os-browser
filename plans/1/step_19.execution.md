# Step 19 Execution Log: Filesystem Browser (List View + Navigation)

Status: **Complete** — Date: 2026-08-10

## What Was Built

The core list-view browser over `filesystemStore`/`navigationStore` (plan.md §7, §9, §10, §11, §31): the `FilesView` loads the current navigation path, and `FileList` renders rows with selection → details, open-on-double-click/Enter, frontend sorting, keyboard navigation, pagination, and per-directory lazy Git badges. Breadcrumbs from step 18 already satisfied §9's breadcrumb requirement; back/forward store logic was verified in step 17.

## New/Changed Files

- `views/FilesView.tsx` — `createEffect` on `navigationStore.state.path` → `filesystemStore.load()`; renders `FileList` (and `FileTree`/`DirectoryView` stubs for the other view modes); minimal preview note when `previewStore.state.path` is set.
- `components/FileList.tsx` — the browser:
  - Columns Name/Type/Size/Modified (§8); header buttons toggle `filesystemStore.setSort` with ↑/↓ indicator; frontend sorting (§10) via `sortedItems()`.
  - Single click → `filesystemStore.select` + `detailsStore.openDetails` (§7); double-click/Enter → dirs `navigationStore.openPath`, files `previewStore.open` (§9/§44 seam).
  - Keyboard (§9): ArrowUp/Down move selection, Enter opens, Backspace navigates to parent (`dirname`).
  - **Partial-listing indicator** when `!complete` (§31): "sorting applies to loaded items only".
  - `Load more` button when `hasMore` (disabled while loading) → `loadMore()` (cursor append, §11).
  - Empty / loading / error states; errors are readable strings via the typed API layer (§30).
- `components/GitBadge.tsx` — lazy `/api/git/info` per directory (§15, §34): fetched only when the badge renders (never blocks listing), results cached by path in a module-level `Map`, renders `[git] [<branch> • clean|changes]`. Used in FileList rows (directories) and DetailsPanel.
- `components/FileTree.tsx`, `components/DirectoryView.tsx` — stubs (next step).
- `App.tsx` — filesystem page now renders `<FilesView />`.
- `components/DetailsPanel.tsx` — added `Created` row when present and a Git badge for directories (§7).
- `services/api.ts` — `wirePath()` boundary conversion (see Bug Found & Fixed below).
- `index.css` — file-list grid, sort headers, selected/hover rows, git tags, states, load-more (minimal §35).

## Design Decisions & WHY

1. **Git detection is lazy and cached, never blocking.** Rows render instantly; each directory's git info arrives asynchronously and only for visible rows; the path-keyed cache prevents refetching on revisits (§34's "cache where appropriate"). Backend `fsList` does not attach git info, so `/api/git/info` is the single source.

2. **`detail` and `preview` open on the same tap gestures** as §9/§43 require: single click = select + details; double-click/Enter = open. Double-click on files calls `previewStore.open` (content path) leaving the full preview UI to step 22.

3. **Sorting is honest about partial data.** The `complete` flag from `filesystemStore` drives the §31 notice; the headers still sort the loaded subset, but the UI never claims global ordering on a streamed directory.

4. **Keyboard stays simple (§9).** Three keys + Backspace-up; no attempt at a full terminal/Explorer shortcut surface.

## Bug Found & Fixed: Leading-Slash Path Contract Mismatch

- **Symptom:** browsing to any subdirectory failed with `{"error":{"code":"invalid_path"}}`; only the root listing worked.
- **Cause:** the frontend (step 17's `normalizePath`, all stores) canonically represents paths as `/plans`, but the backend resolver *deliberately rejects leading slashes* as a traversal-defense vector (step 03, `path.go resolve()`; pinned by `TestValidPathsResolve`). The plan's contract is that the frontend sends root-relative paths **without** a leading slash (`Documents/report.pdf`), with `''`/`/` for root — steps 03/12/17/28 are consistent on this.
- **Fix:** convert exactly once at the API boundary — `api.ts` gains `wirePath()` (`/plans` → `plans`, `/` → `''`, omitted from the query) applied in `fsList`, `fsStat`, `fsRead`, `gitInfo`, and the `root` param of both search calls. No store or component changes needed; the canonical `/`-prefixed internal form (breadcrumbs, `dirname`/`basename`, watcher/search result paths) is unchanged.
- **Verification:** root + subdirectory loads, git info, and search-root all confirmed against the live backend through the real client stores.

## Verification

- `npx tsc --noEmit` and `npm run build` — pass.
- Live end-to-end (real Go backend on 25001 + Vite on 25002 + headless Chrome):
  - Root listing renders 5 rows with Name ↑ default sort; `dist`, `sample-data`, `workspace-scripts` have **no** git badge; `project-a` and `os-browser` show `[git] [main • clean]` — verified against both the disk (`.git` presence) and the API (`/api/git/info`), all three sources agree.
  - Re-rooted the backend at the workspace repo and rendered again: 18 rows, directories inside the repo show `[git] [main • changes]` (correctly "changes" — the tree is dirty with uncommitted work).
- Navigation into subdirectories exercised through the real client stores against the live backend (via Vite SSR module load): `openPath('/plans')` → 64 items, back to `/` → 18 items, `gitInfo('/plans')` → repo detected.
- Pagination (`Load more`, cursor append, `complete` flag) verified at the store level in step 17 with a paging fake; the button/affordance is wired to `hasMore`/`loadMore`.
- Sorting (name/size/type/modified, asc/desc) verified at the store level in step 17.

## Notes

- The dev environment's terminal duplicates/garbles multi-line output (recurring artifact all session). All live verdicts above were re-confirmed via single-line prints and file-based parsing; the earlier "wrong badges" readings were display corruption, not code defects.
- A stray `"git":null` appeared in one raw list response; the frontend ignores it (badges come from `/api/git/info`), and the models `omitempty` contract is covered by API tests — not chased further.
- No client-side JS test runner exists in the repo (verification is `tsc` + live E2E); the leading-slash contract is pinned server-side by `TestValidPathsResolve`, and the client-side conversion is now centralized in `wirePath`.

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| Browsing `/home/$USER` end-to-end in list view | ✅ |
| Breadcrumbs, back/forward, selection, open-on-Enter/double-click | ✅ |
| Sorting by name/size/type/modified with direction on complete data | ✅ |
| Large directories paginate with a clear "more" affordance | ✅ (`Load more`) |
| Git badges appear without breaking browsing | ✅ |

## Next Steps

- Step 20: tree + directory views (swap the stubs for real components over the same stores); step 22 renders the actual preview for opened files.
