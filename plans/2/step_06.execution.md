# Step 06 Execution Log

Status: **Implemented** — Date: 2026-08-11
(Execution record only — verification is performed separately by the reviewer.)

## Objective

Add the favorite star toggle as column 1 of the file list (optimistic updates, event propagation stopped) and implement the Hidden files toggle as a client-side presentation filter across List, Tree, Directory, and Search views (plan.md §3, §10). The server is never told about the Hidden preference — it continues to send hidden entries and hidden search results.

## Files

### Modified

| Path | Change |
| --- | --- |
| `src/client/utils/path.ts` | Added `isHiddenName(name)` — a hidden entry is one whose name starts with `.` (§10). Single shared definition used by all four views. |
| `src/client/components/FileList.tsx` | Column 1 is now a favorite star toggle (`☆`/`★`); rows filtered by `isHiddenName` when the toggle is off; keyboard nav / empty / partial states use the visible list; inline favorites-error line. |
| `src/client/views/FilesView.tsx` | Directory-grid `entries()` filters hidden entries; `status()` distinguishes "folder is empty" from "entries exist but all hidden". |
| `src/client/components/FileTree.tsx` | Threads a `showHidden` flag through `childNode`/`childrenOf` so expanded directories hide hidden children; the home root node always renders. |
| `src/client/views/SearchView.tsx` | `visibleResults()` filters results for display only (search itself still includes hidden files); "No visible results" note when everything matched was hidden. |
| `src/client/index.css` | File-list grid gains a 26px `col-star` first column (`26px minmax(220px,3fr) 90px 90px 170px`); `.star-toggle` / `.active` gold styling and focus ring. |

## Design

- **Star column** (plan.md §3): header shows an empty star placeholder cell (not sortable). Each row's star is a real `<button data-testid="star-<name>">` so it is keyboard-focusable and announces `aria-pressed`; `onClick` calls `e.stopPropagation()` then `favoritesStore.toggle(path, name, type)` so toggling never selects/opens the row. The store (step 03) already implements optimistic add/remove with revert + `state.error` on API failure (§42); FileList surfaces `Favorites: <error>` inline at the top of the list (the app has no toast system — inline `.state-error` is the established pattern).
- **Hidden filtering** (§10): implemented at the four render boundaries rather than in the server or stores:
  - List: `visible = sortedItems().filter(showHidden || !isHiddenName(name))`; `allHidden()` drives a "No visible items — hidden files are hidden." message instead of a false "empty".
  - Directory grid: same filter in `FilesView.entries()`; `status()` falls through to the all-hidden message.
  - Tree: `showHidden` is read inside the `roots` memo (so toggling re-renders the tree) and passed into the pure `childNode`/`childrenOf` builders. Filtering happens on children only — the "Home" root always shows.
  - Search: `visibleResults()` filters `s().results`; truncation math stays server-side (`maxResults`), filtering only affects display, so hidden files are still searchable per §10.
- Git detection is untouched: `GitBadge` still renders from the server data for every visible directory; the filter is applied purely at the row/tile/node level and never feeds the Git logic (§10).

## Challenges

1. **Keyboard navigation vs. filtering.** FileList's arrow-key handling indexes into the raw `sortedItems()`; filtering had to be threaded through the same `visible()` list so arrows can never land on a hidden row.
2. **"Empty" is presentation-aware.** A folder that contains only hidden entries is not empty — showing "This folder is empty." would be wrong. Added explicit all-hidden detection in both FileList and FilesView so the message explains the presentation filter.
3. **Reactivity of the tree.** `childrenOf`/`childNode` are module-level pure functions; the reactive `showHidden` read must happen inside the `roots` memo so a Hidden toggle re-derives the node list (otherwise the tree would ignore the toggle until reload).

## Caveats

- **Tree expanded-with-only-hidden-children**: expanding a folder whose children are all hidden renders nothing beneath it (TreeView's `flatten` emits no rows for an empty children array). The folder still shows an expanded caret. Accepted for now; a future polish could render an inline "hidden" note.
- **Search truncation vs. filtering**: the truncated note reports the server cap on raw results; if hidden results are filtered out the visible count is lower. The "No visible results" note covers the all-filtered case; no combined-count messaging was added.
- **Load-more interplay**: the "Load more" button is driven by server-side `hasMore`, independent of the visible filter — correct, since pagination is server-side and hidden entries are still sent.
- **Favorites errors surface inline** in FileList only (no global notification system in the app); other favorites surfaces (sidebar, FavoritesView) keep their existing error behavior.

## Verification Results (execution-only)

- `npm run build` (tsc `--noEmit` + vite) — passes (57 modules).
- `npm run typecheck` — clean.
- Go backend untouched — no server tests re-run.
- Reviewers: manual smoke per step_06 acceptance (star toggling with optimistic update/revert, Hidden ON/OFF across List/Tree/Directory/Search) is left to the verification phase.

## Notes for the Next Steps

- **Step 07**: SettingsView already exists (implemented during step 05, tabbed View/Search, persists via `PUT /api/settings`). The reviewer should confirm the boot-apply path (`App.applySettings`) and the save-then-reload behavior; no further code expected unless review finds a gap.
- **Step 08**: MarkdownViewer fix (`innerHTML={renderedHtml()}` memo) and FilePreview close button reposition to the immediate left of the filename — small isolated preview-component changes.
- **Step 09**: security.md authoring + FILESYSTEM_ROOT override verification (config already supports it).
- **Step 10**: Playwright E2E suite — favorites.spec will target `data-testid="star-<name>"`; hidden_files.spec exercises the four views; settings.spec covers the SettingsView tabs; topbar.spec asserts the exact §13 ordering.
