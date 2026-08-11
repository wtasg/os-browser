# Step 20 Execution Log: Tree and Directory Views

Status: **Complete** — Date: 2026-08-10

## What Was Built

The two remaining global view modes (plan.md §8): a lazily-expanding **tree** and a simple **directory grid**, both driven by the same shared stores as the list view, with the global view selector already wired in step 18 (`ViewSelector` → `viewStore.setMode`, rendered by `FilesView`'s `<Switch>`). Task 4's genericity requirement is met by two generic components (`TreeView`, `DirectoryView`) over a minimal data contract, keeping the filesystem specifics in adapters (§45).

## New/Changed Files

- `utils/icons.ts` (new) — single source of the type glyphs (`typeIcon()`); `FileList` refactored to use it so list/tree/grid render identical icons.
- `stores/tree.ts` (new) — filesystem tree store. `loadRoot()` fetches the home-root listing once; `toggle(path)` expands/collapses and, on first expand, fetches that directory's children lazily and caches them (`children`/`loaded`/`expanded`/`loading`/`errors` keyed by logical path, §33). Never walks the tree eagerly. Injectable `createTreeStore(client)` for tests.
- `components/TreeView.tsx` (new) — generic tree renderer: plain indentation + `├──`/`└──`/`│` branch glyphs, caret button to expand/collapse, click to select, double-click/Enter to open, ArrowUp/Down to move, ArrowLeft/Right to collapse/expand, Enter to open. Placeholder "Loading…" rows and inline error rows for expanded-but-failed directories. Generic over `TreeNode<D>`.
- `components/FileTree.tsx` (rewritten) — filesystem adapter over `treeStore`: builds a reactive node tree rooted at `Home` (stops at the home root), maps `FileInfo` → nodes, wires select → details panel and open → navigate/preview (same as list view).
- `components/DirectoryView.tsx` (rewritten) — generic wrapping grid of name+icon tiles (`GridEntry<D>`), click to select, double-click/Enter to open, Arrow keys navigate the grid (columns computed from container width), optional `status` (error/loading/empty) and `partial` (§31) props.
- `views/FilesView.tsx` — grid branch now maps `sortedItems()` → `GridEntry` and passes select/open/status/partial; tree branch renders `FileTree`.
- `index.css` — minimal tree rows/glyphs/caret/error styles and grid tile styles (§35).

## Design Decisions & WHY

1. **Tree state is a store, not component-local.** `stores/tree.ts` follows the per-domain store pattern (§27), survives view-mode switches without refetching, and its factory accepts the client so the lazy-load contract is testable in Node. The tree is independent of the navigation path (§8's example shows the whole tree from "Home"); opening a node still navigates the shared listing.

2. **Lazy-only loading.** Expanding a directory is the *only* thing that fetches its children (store test asserts unexpanded descendants are never loaded). Cached children are reused on collapse/expand — no refetch. Root loads once on first mount. Pagination is intentionally not part of the tree (§11 applies to the list); a directory's tree children come from a single listing request.

3. **Generic renderers, filesystem adapters.** `TreeView`/`DirectoryView` know nothing about `FileInfo`; they render `{key,label,icon,isFolder,data}` nodes/entries and emit `onToggle/onSelect/onOpen`. `FileTree`/`FilesView` supply filesystem data and handlers. Disks/network/recent pages can reuse them with their own data (§45) without forcing unrelated data into a filesystem abstraction.

4. **Keyboard stays simple (§9).** Tree: Up/Down/Left/Right/Enter. Grid: arrows with column-aware down/up + Enter. No Explorer/Nautilus shortcut surface.

## Verification

- `npx tsc --noEmit` and `npm run build` — pass.
- Live backend (25001) + Vite (25002) + headless Chrome:
  - **List** (default): 134 rows, icons from shared `typeIcon` (▣/▤/⇢), git badges intact.
  - **Tree** (default mode temporarily flipped): 134 children + `Home` row, `├──` connectors with a terminal `└──`, caret buttons, dotfile labels render.
  - **Directory** (flipped): 137 `grid-tile` matches (134 tiles + 3 CSS rules), icons 101×▣ / 31×▤ / 2×⇢.
- Store-level lazy-load contract via Vite SSR against the live backend:
  - `loadRoot()` → 134 root children; `toggle('/src')` → 13 children loaded lazily; unexpanded `/src/gh` never fetched (`eagerDeep=true`); collapse→expand reuses cache (`cachedReopen=true`); nested `toggle('/src/gh')` → 14, `toggle('/src/gh/wtasg')` → 33; failed path (`/plans` under the `/home/user` root) collapses with an inline error.
  - Filesystem store + `sortedItems()` still healthy; `gitInfo` on the repo dir still `is_repo=true`.

## Notes

- The three view modes render the *same* current listing (list/grid) or the whole tree from Home (tree), matching §8. Per-directory view preferences are explicitly out of scope (§8: "Do not implement per-directory view preferences in the MVP").
- The `view.ts` default was flipped to tree/directory purely for the headless render check and restored to `list` via `git checkout`; final file verified `mode: 'list'`.
- The dev terminal's multi-line corruption artifact recurred; all verdicts were re-confirmed via single-line prints / file-based counts.

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| Tree view lazily expands directories and opens files | ✅ (store + DOM verified) |
| Directory view renders folders/files as a simple grid | ✅ |
| Switching global view re-renders the current listing in all three modes | ✅ (ViewSelector → store → FilesView `<Switch>`) |
| No heavy styling; functional only | ✅ |

## Next Steps

- Step 21: open/sort/detail refinements as planned; step 22 renders the actual preview for opened files (`previewStore` already carries content/path).
