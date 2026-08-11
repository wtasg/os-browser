# Step 21 Execution Log: Details Panel

Status: **Complete** — Date: 2026-08-10

## What Was Built

The in-content details sidebar (plan.md §7, §18, §43): when an item is selected the panel slides open beside the list; it renders immediately from the listing row then refreshes itself in the background via `fsStat` (and `gitInfo` for directories) so sizes, modification times, and direct child counts are accurate. Loading/error states keep known data on screen. Formatting utilities (`formatSize`/`formatTime`/`formatType`) are shared by list and details.

## New/Changed Files

- `utils/format.ts` — rewritten: `formatSize` (B/KB/MB/GB, one decimal above 1024), `formatTime` (locale-aware), `formatType` (Directory/File/Symbolic link/Special). Old `formatBytes`/`formatDate` removed; all callers migrated (`FileList.tsx`).
- `stores/details.ts` — rewritten as `createDetailsStore(client)` (injectable, mirrors the step-17 pattern):
  - State: `{ open, item, loading, error }` (item is the last-known `FileInfo`).
  - `openDetails(item)` renders immediately from listing data, then background `fsStat` refresh with a **requestId race guard** so a stale response can never overwrite a newer one (or resurrect a closed panel).
  - `closeDetails()` / `toggleDetails()` kept; `closeDetails` clears item and invalidates any in-flight refresh.
  - Errors from the refresh are surfaced (`error`) without destroying the known `item`.
- `components/DetailsPanel.tsx` — rewritten:
  - **Files** (§7): Name, Path, Type, Size, Modified, Created (only when the backend supplies it).
  - **Directories** (§7): Name, Path, Type, Size `—`, Modified, **Contents** (direct `children_count`; rendered whenever `children_count != null` so a legit `0` shows as `0 items`, never a blank), Git badge.
  - `Contents` uses the store's `children_count` — direct children only, no recursion, no `fsList` call (plan.md §7 "no expensive recursive calculations").
  - Loading note (`Refreshing details…`) while a refresh is in flight; on error, keeps the item and shows an inline `.state-error` note.
  - Close affordance; panel is hidden when nothing is selected.
- `views/FilesView.tsx` — new effect: when `filesystemStore.state.selectedPath` clears (selection removed/navigated away), `closeDetails()` fires, so the panel can't stay open on a stale item.
- `index.css` — `.details-panel` grid, `.details-note` + `.details-note.state-error` styles (minimal, §35).

## Design Decisions & WHY

1. **Render first, refresh second.** The listing already carries the row's stat (`FileList` renders from the same `FileInfo`), so the panel appears instantly and `fsStat` only upgrades accuracy. This matches §43's "details on selection" without a skeleton flash.

2. **Race guard, not cancellation.** A `requestId` token ignores out-of-order responses instead of aborting — simpler than abort controllers and robust for a single-item panel where the last interaction wins.

3. **`children_count != null`, not truthiness.** `0` is a valid, informative count ("empty directory"); truthiness would blank it. The `FilesView` clear-selection effect is the single source of "close on clear".

4. **Injectable store factory** mirrors step 17/19 so the store is testable in isolation (used by the SSR verification script) without a DOM.

## Verification

- `npx tsc --noEmit` and `npm run build` — pass (TSC=0; dist `index-B17LqQ6a.js` 41.14 kB).
- Store-level SSR test (`/tmp/details_test.mjs`, Vite SSR module load with injected real API client against the live backend):
  - Real directory refresh: `children_count=13` (matches disk) — proves the `fsStat` refresh path.
  - Race guard: two rapid `openDetails` calls; the late first response is ignored (`item=/b size=9`).
  - Error path: refresh on a deleted/missing path keeps the known `item` and sets `error`.
  - Close: `closeDetails()` → `open=false, item=null, loading=false` and an in-flight response can't reopen.
  - 4/4 passing.
- Live end-to-end (real Go backend on 25001 + Vite on 25002 + headless Chrome): exercised the **real** gesture path by temporarily auto-selecting the first directory on load → panel rendered with fields `Name | Path | Type | Size | Modified | Contents | Git` and values `.android | .android | Directory | — | 2/23/2026, 12:19:06 AM | 2 items` — the `2 items` count came from the live `fsStat` refresh, and no git badge rendered for the non-repo `.android` (absent-when-applicable, §15).
  - Regression after reverting the temporary auto-select: panel closed by default, list renders (134 rows), 32 git badges present, no leftover temp markers.

## Notes

- Environment cleanup during verification: six stale Vite dev servers (25002–25007) and one old backend had accumulated because pid-file kills never worked this session (terminal corruption artifact). A single `pkill -f vite` + explicit `kill <pid>` cleared everything; fresh backend + Vite now run on 25001/25002. **`/tmp/osb.log` and `/tmp/vite.log` hold the current server logs.**
- `Created` is present in the API model but the backend never populates it (`filesystem/linux.go` does not set it); the row renders conditionally so it appears when a future backend supplies it.
- No client-side JS test runner in the repo; verification is `tsc` + build + store-level SSR scripts + live headless E2E (same as steps 17/19/20).

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| Selecting a file/dir opens the panel with Name/Path/Type/Size/Modified (+Created when available) | ✅ |
| Directories show direct child count (Contents), incl. `0` | ✅ |
| Git badge shows for repo dirs; absent otherwise | ✅ |
| `fsStat` refresh + loading/error states; known data preserved on error | ✅ |
| Panel closes when dismissed or selection cleared | ✅ |
| Sizes/times/types formatted via shared `utils/format` | ✅ |
| No expensive recursive child counting | ✅ |

## Next Steps

- Step 22: the actual preview rendering for opened files (content path already wired in step 19); the details sidebar is complete.
