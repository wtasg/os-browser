# Step 10: Playwright End-to-End Test Suite

## Objective

Install and configure Playwright, set up the project-local isolated test filesystem, write the required E2E specs, capture browser console/page-error diagnostics, and run the full verification gate (`go test ./...`, `npm run build`, `npm run test:e2e`).

## References

- plan.md: §21–§34 (Playwright suite: REQUIRED, setup, isolation, all specs, selectors, diagnostics, flakiness, config), §35 (FILESYSTEM_ROOT), §36 (Regression Tests), §44 (File Matrix — `package.json`, `playwright.config.ts`, `tests/e2e/`, `.gitignore`)

## Prerequisites

- All feature steps: 01 (backend favorites), 02 (settings API), 03 (data layer), 04 (sidebar/favorites view), 05 (top bar/search), 06 (star column/hidden), 07 (settings view), 08 (preview fixes), 09 (test env + security.md).

## Tasks

1. **Setup** (plan.md §21–§22):
   - `npm install -D @playwright/test`; add script `"test:e2e": "playwright test"` to `package.json`.
   - `playwright.config.ts` (plan.md §34): `testDir: './tests/e2e'`, `fullyParallel: false`, `retries: 0`, `baseURL: 'http://127.0.0.1:25002'`, `trace: 'retain-on-failure'`, `screenshot: 'only-on-failure'`, chromium project (`Desktop Chrome`).
   - `npx playwright install chromium` (document the browser download).

2. **Test isolation & fixtures** (plan.md §23):
   - Create `tests/e2e/test_data/` per the plan tree (Documents/, Downloads/, Pictures/, Videos/, projects/example/{README.md, src/}, notes.txt, image.png, document.pdf, `.hidden-file`, `.hidden-directory/`).
   - Add `tests/e2e/test_data/` to `.gitignore`.
   - A global-setup (or test fixture) starts the backend with `FILESYSTEM_ROOT` pointing at `tests/e2e/test_data/` and the Vite/static client, then shuts both down on teardown.
   - All test-created DB records/fixtures use `test_` / `test_e2e_` prefixes; tests never touch real home-directory files and never perform destructive actions.

3. **Console & page-error capture** (plan.md §32):
   - A shared fixture registers `page.on('console', ...)` and `page.on('pageerror', ...)`, attaches collected diagnostics to the test output, and fails the test on unexpected console errors / page errors (expected informational messages allowed).
   - The Markdown spec asserts repeated mode switching produces no unexpected console/page errors.

4. **Write the specs** in `tests/e2e/`:
   - `startup.spec.ts` (§24) — title, header, sidebar, top bar render cleanly.
   - `favorites.spec.ts` (§24) — star toggles gold, sidebar list shows the favorite, persistence across reload, sidebar favorite navigates, removal hollows the star, Open Favorites shows the view.
   - `search.spec.ts` (§25) — top-bar input visible; filename search shows results; selecting updates details; double-click opens; text-search mode greps content.
   - `hidden_files.spec.ts` (§26) — OFF hides `.hidden-file`/`.hidden-directory`; toggling ON reveals them; works in List, Tree, and Directory modes.
   - `markdown.spec.ts` (§27) — double-click `README.md` opens preview; default Rendered (heading is `<h2>`); Raw shows source; back to Rendered still renders (bug-fix regression); Split shows raw left / rendered right; repeated switching never blanks or errors.
   - `viewer.spec.ts` (§28) — open `.txt`, `.md`, `.pdf`, `.png`; Close (`×`) is left of the filename; Close returns to the previous view.
   - `settings.spec.ts` (§29) — gear opens Settings; View/Search tabs switch; enable "Show hidden files by default", save, reload → Hidden toggle defaults ON.
   - `topbar.spec.ts` (§30) — verify the exact element ordering in the top bar.

5. **Selectors audit** (plan.md §31): verify every `data-testid` referenced by the specs exists in the components (sidebar set, top bar set, file-viewer, markdown set). Add any missing test IDs to components rather than weakening assertions.

6. **Flakiness discipline** (plan.md §33): use auto-waiting locators (`getByTestId(...).click()`, `expect(...).toBeVisible()`); no fixed `sleep`/`setTimeout` timers.

7. **Regression gate** (plan.md §36): `go test ./...`, `npm run build`, and `npm run test:e2e` all pass cleanly. Fix and iterate on any failing spec; log results in the step execution log.

## Acceptance Criteria

- `@playwright/test` installed; `test:e2e` script and `playwright.config.ts` present.
- `tests/e2e/test_data/` exists, is git-ignored, and is the backend's filesystem root during tests.
- All eight required spec files exist and pass against the isolated test environment.
- Console/page-error diagnostics are captured and attached to test output; unexpected errors fail tests.
- Definition of Done (plan.md §45): favorites E2E flow, hidden toggle, markdown regression, viewer close button, settings persistence, and top-bar ordering are all covered by passing tests.
- `go test ./...`, `npm run build`, `npm run test:e2e` all pass.
