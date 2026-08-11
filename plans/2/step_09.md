# Step 09: Backend Test Environment & `security.md`

## Objective

Confirm the backend test environment works (filesystem root override) and author the project-root `security.md` that documents the application's security model, including the Favorites path/symlink guarantees added by this plan.

## References

- plan.md: §20 (Security Documentation), §35 (Backend Test Environment — `FILESYSTEM_ROOT`), §2 (Critical Safety Constraint), §3 (favorites symlink storage), §44 (File Matrix — `src/server/config/config.go`, `security.md`)

## Prerequisites

- plans/2/step_01.md (favorites backend), plans/2/step_02.md (settings backend)

## Tasks

1. **Verify the `FILESYSTEM_ROOT` override** (plan.md §35):
   - `src/server/config/config.go` already resolves `FILESYSTEM_ROOT` from the environment (empty → `os.UserHomeDir()`), validated and covered by `config_test.go`.
   - Confirm a Playwright/test harness can start the backend with `FILESYSTEM_ROOT=<project>/tests/e2e/test_data` and that `filesystem.New` accepts it (`src/server/filesystem/linux.go`).
   - Only change code if a gap is found (e.g. test-mode flag or doc note); otherwise record verification results in the execution log. This step is primarily verification + documentation so the Step 10 E2E suite can rely on the override.

2. **Create `security.md`** at the repository root covering every area in plan.md §20 (at minimum):
   1. **Path Security** — root boundaries, canonicalization/validation (`src/server/filesystem/path.go`), path-traversal prevention, absolute vs `~/` application paths, invalid-path handling.
   2. **Symlink Security** — superficial symlink path vs target; favorites store the link path; favorite creation never follows/resolves the target; the record is never rewritten to the target; existing filesystem symlink access policy.
   3. **File Security** — read-only behavior, file-read limits (`readLimit`), supported preview types, unreadable-file handling, no mutation APIs.
   4. **API Security** — request/path/database input validation, REST & WebSocket boundaries, CORS allowlist (`src/server/api/server.go`).
   5. **Search Security** — search stays inside the allowed root; hidden files searchable even when display is off; the Hidden toggle is a client-side presentation rule, not a security boundary.
   6. **Database Security** — environment-based credentials, only application state/settings persisted, no file contents duplicated into PostgreSQL.
   7. **Browser / Frontend Security** — markdown sanitization, HTML injection/XSS, PDF/image preview behavior, safe SVG handling (`svgCSP` in `src/server/api/filesystem.go`).
   8. **Testing & Security Regression** — Playwright isolation, test filesystem isolation, test DB naming (`test_`/`test_e2e_`), path-traversal tests, read-only regression tests.
   9. **Security Bypasses / Threat Model** — important attempted bypasses, the server-side controls that stop them, and which controls are client-side presentation only (therefore not security boundaries).

3. **Maintain it as part of the plan** — flag any feature-step decision that materially changes the security model (per plan.md §20) and update `security.md` accordingly in the step execution log.

4. **Verify** — `go test ./...`, `go vet ./...`, and `npm run build` pass.

## Acceptance Criteria

- `FILESYSTEM_ROOT` override is verified (code changed only if a gap exists); the E2E harness can point the backend at an isolated root.
- `security.md` exists at the repo root with all nine required areas.
- The favorites symlink rule is documented: superficial link path stored, target never followed or substituted.
- `go test ./...`, `go vet ./...`, `npm run build` pass.
