# Step 10 Execution Log

Status: **Implemented** — Date: 2026-08-11
(Execution record only — verification is performed separately by the reviewer.)

## Objective

Install and configure Playwright, set up the project-local isolated test
filesystem, write the required E2E specs, capture browser console/page-error
diagnostics, and run the full verification gate (plan.md §21–§36).

## Files

### New

| Path | Change |
| --- | --- |
| `playwright.config.ts` | §34 config: `testDir: ./tests/e2e`, `fullyParallel: false`, `workers: 1`, `retries: 0`, baseURL `http://127.0.0.1:25002`, chromium (`Desktop Chrome`), `globalSetup`/`globalTeardown`, trace/screenshot on failure. |
| `tests/e2e/global-setup.ts` | Builds the Go backend to `tests/e2e/.artifacts/server-e2e`, frees ports 25001/25002, generates the §23 fixture tree, spawns backend (cwd = repo root so `.env` DB creds load; `FILESYSTEM_ROOT=tests/e2e/test_data`) and Vite dev server, polls `/api/health` + `/` until ready, writes `.artifacts/pids.json`. |
| `tests/e2e/global-teardown.ts` | Reads `pids.json`, SIGTERM→SIGKILL both servers, removes the pid file. |
| `tests/e2e/fixtures.ts` | `test`/`expect` re-export with an auto diagnostics fixture: captures `console` (error level) + `pageerror`, attaches to test output, fails the test on unexpected errors. The missing-favorite existence check (§19) deliberately stats absent paths, so those 404 resource-load console messages are allowlisted as expected. |
| `tests/e2e/helpers/constants.ts` | Shared paths (`repoRoot`, `test_data`, `.artifacts`), ports, tokens (`test_e2e_` prefixes per §23), fixture filenames. |
| `tests/e2e/helpers/testdata.ts` | Builds the isolated tree: `Documents/`, `Downloads/`, `Pictures/`, `Videos/`, `projects/example/{README.md, src/}`, `notes.txt`, `image.png` (valid 1×1 PNG), `document.pdf` (minimal valid PDF with computed xref), `.hidden-file`, `.hidden-directory/`. |
| `tests/e2e/helpers/process.ts` | Port-free checks, process spawn with `.artifacts/` logs, readiness polling, pid-file read/write, teardown kill. |
| `tests/e2e/startup.spec.ts` | Title, header/top bar, sidebar sections render; fixture root listed. |
| `tests/e2e/favorites.spec.ts` | Star→gold, sidebar list, reload persistence (Postgres), sidebar favorite navigates (file preview + directory), unstar hollows, Open Favorites view. API-cleans target favorites in `beforeEach`/`afterAll`. |
| `tests/e2e/search.spec.ts` | Top-bar input, filename results, select→details, double-click→preview, text-mode grep. |
| `tests/e2e/hidden_files.spec.ts` | Default OFF hides both hidden entries; toggle reveals; verified in List, Tree, Directory. Resets `show_hidden` via API to guarantee the §26 default-OFF premise. |
| `tests/e2e/markdown.spec.ts` | Double-click `README.md` → preview; default Rendered (`<h2>`); Raw shows source; Rendered re-renders (step-08 regression); Split raw left/rendered right; repeated switching never blanks (diagnostics fixture). |
| `tests/e2e/viewer.spec.ts` | `.txt`, `.md`, `.pdf`, `.png` open; `file-viewer-close` is left of the filename; Close returns to the previous view. |
| `tests/e2e/settings.spec.ts` | Gear→Settings; View/Search tabs; enable show-hidden→save→reload→Hidden toggle ON; restores OFF at the end for run determinism. |
| `tests/e2e/topbar.spec.ts` | Exact top-bar ordering via strictly increasing left edges (§30, §45). |
| `tests/e2e/tsconfig.json` | Standalone strict TS config so the E2E sources are typechecked (`npx tsc -p tests/e2e`). |

### Modified

| Path | Change |
| --- | --- |
| `package.json` | `@playwright/test` devDependency; `"test:e2e": "playwright test"` script. |
| `.gitignore` | Ignore `tests/e2e/test_data/`, `.artifacts/`, `test-results/`, `playwright-report/` (§23, §44). |
| `src/client/components/FileList.tsx` | `data-testid={file-row-<name>}` on rows (§31 audit). |
| `src/client/components/Breadcrumbs.tsx` | `data-testid="breadcrumbs"`. |
| `src/client/components/Sidebar.tsx` | `data-testid={favorite-<name>}` on favorite rows. |
| `src/client/components/SearchBar.tsx` | `search-mode-toggle`, `search-mode-filename`, `search-mode-text`. |
| `src/client/views/SearchView.tsx` | `search-result-<name>`, `search-text-result-<name>`. |
| `src/client/views/SettingsView.tsx` | `settings-tab-<id>`, `settings-show-hidden`, `settings-save`. |
| `src/client/components/DetailsPanel.tsx` | `data-testid="details-panel"`. |
| `src/client/index.html` | `data:,` favicon link (avoids a spurious favicon-404 console error polluting the diagnostics fixture). |
| `security.md` | §8 updated: E2E isolation is now implemented, not planned. |

## Design

- **Process model (§23, §34).** One global setup builds + launches both
  processes on the default ports and waits for readiness; one global teardown
  stops them. The backend runs with `cwd = repo root` so it reads DB
  credentials from `.env`; `FILESYSTEM_ROOT` in the environment overrides the
  `.env` value (config lookup prefers the real environment), rooting the
  server at `tests/e2e/test_data/`. The Vite dev server injects the default
  API/WS URLs. Tests run with `workers: 1` against the single shared server.
- **Console diagnostics (§32).** An auto fixture on every test collects
  `console` error-level messages and `pageerror`s, attaches them to the test
  output on failure, and fails the test when unexpected. The only allowlisted
  message is the missing-favorite check's deliberate 404 (`GET
  /api/filesystem/stat`), which the app emits by design (§19) and which the
  browser logs as a resource error.
- **Deterministic state.** Each spec that mutates persistent state restores it:
  favorites.spec deletes its targets before/after; settings.spec restores
  `show_hidden=false`; hidden_files.spec resets `show_hidden` via the API so
  the "default OFF" assertion holds even after an interrupted settings run.
- **Testdata tokens.** All generated content uses `test_e2e_` prefixes (§23);
  each search token is unique so assertions are unambiguous.

## Challenges

1. **Stale dev favorites.** The shared `os_browser` database contained a
   leftover favorite (`a.txt`) pointing outside the E2E root; the client's
   missing-favorite check produced `GET /api/filesystem/stat?path=a.txt →
   404`, and Chromium logged that 404 as a console error, failing every spec's
   diagnostics fixture. Resolved by allowlisting the designed stat-404 in the
   fixture (tracking issued stat requests), not by weakening error detection.
2. **Directory favorite cleanup.** Unstarring `projects` had to happen on the
   root listing (its star is in the parent), so the spec navigates Home before
   removing it.
3. **README fixture heading.** The rendered `<h2>` assertion required the
   fixture source to actually contain `## Test Heading`; the first draft put
   the heading text in a plain paragraph.
4. **`repoRoot` resolution.** `helpers/constants.ts` lives two directories
   below the root; the URL anchor needed three `..` segments.

## Caveats

- Ports 25001/25002 are freed (`fuser -k`, like `scripts/run.sh`) before the
  E2E processes start; a running dev instance on those ports is terminated.
- Favorites for the starred fixtures are test-owned; other dev favorites are
  left untouched (non-destructive).
- The PDF spec asserts the preview shell + close-button position, not PDF
  raster rendering (headless viewer rendering is out of scope).
- E2E is exercised locally; no CI wiring was added (not in scope for step 10).

## Verification Results (execution-only)

- `npm run test:e2e` — **18 passed** (favorites 3, hidden_files 3, markdown 1,
  search 4, settings 1, startup 1, topbar 1, viewer 4).
- `go test ./...` — all packages pass.
- `npm run build` (tsc + vite) — passes (57 modules).
- `npx tsc -p tests/e2e/tsconfig.json` — clean.
- Console/page-error diagnostics captured and attached; no unexpected errors in
  any spec (including the markdown repeated-switching regression).

## Notes for the Next Steps

- None — all `plans/2` steps are implemented. Reviewer smoke can re-run
  `npm run test:e2e` to reproduce; `security.md` §8 already reflects the
  implemented E2E isolation.
