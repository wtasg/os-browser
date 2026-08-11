# Step 09 Execution Log

Status: **Implemented** — Date: 2026-08-11
(Execution record only — verification is performed separately by the reviewer.)

## Objective

Author the project `security.md` at the repository root and verify the
`FILESYSTEM_ROOT` override chain from configuration to the filesystem backend
(plan.md §20, §35).

## Files

| Path | Change |
| --- | --- |
| `security.md` | **Created.** Security model document covering all §20 areas: path security, symlink security, file security, API security, search security, database security, browser/frontend security, testing & security regression, and a security-bypasses/threat-model table. |
| `plans/2/step_09.execution.md` | This log. |

No source code changes were required: the `FILESYSTEM_ROOT` override and all
security controls documented in `security.md` were already implemented and
tested.

## Design

- **Grounded in code, not intent.** Every claim in `security.md` cites the
  actual implementation (function + file): `filesystemRoot`/`filesystem.New`
  (root resolution), `resolve`/`validateLogical`/`withinRoot` (canonicalization
  + boundary), `AppToLogical`/`LogicalToApp` (application path form),
  `handleRead`/`readLimited` + `defaultReadLimit` (1 MiB cap), `handleRaw` +
  `svgCSP` + `previewContentTypes` (typed, nosniff, CSP-limited streaming),
  `withCORS` and websocket `ServeWS` origin allowlists, the pgx/parameterized
  query path, and the markdown sanitizer (`escapeHtml`-first + `safeUrl`
  scheme allowlist) in `utils/markdown.ts`.
- **Presentation-only controls are explicitly de-scoped.** §5/§9 call out that
  the Hidden toggle (`show_hidden`) and client-side view/sort/filter are
  *not* security boundaries — the server always returns hidden entries and
  search results; enforcement lives server-side at the root boundary.
- **Threat-model table.** The bypass column enumerates concrete attack
  attempts (`../`, out-of-root absolute paths, escaping symlinks, `javascript:`
  links, script-bearing SVG, cross-origin calls, oversized reads, mutation)
  each with the server-side control that stops it.
- **`FILESYSTEM_ROOT` chain (verified):**
  `config.filesystemRoot` (env `.env`, fallback `os.UserHomeDir()`;
  absolutize + clean + exists + is-dir) → `cmd/server/main.go`
  `filesystem.New(cfg.Filesystem.Root)` → `filesystem.New`
  (`EvalSymlinks` + `Clean` + `Stat`/`IsDir`, keeps `root` canonical).
  Covered by `config_test.go` (env, `.env`, missing dir, non-dir,
  `sub/..` cleaning) and `filesystem` tests.

## Challenges

1. **Two distinct path meanings for symlinks.** The document had to state
   clearly that reads resolve through `EvalSymlinks` and reject out-of-root
   targets (`ErrOutsideRoot`), while favorites store the superficial link path
   and never dereference it — otherwise the reader might conclude a favorited
   link grants access to its (potentially out-of-root) target.
2. **Naming what is *not* a boundary.** `show_hidden` affects only the client
   view; writing it into `security.md` as if it were a security control would
   have been misleading. It is documented explicitly as presentation-only.
3. **Playwright status.** §20 calls for E2E isolation rules; the suite is
   deferred (user decision). The document records the planned isolation design
   (`FILESYSTEM_ROOT` → `tests/e2e/test_data/`, `test_`-prefixed records) and
   states that the Go regression tests are the currently active gate rather
   than pretending the suite exists.

## Caveats

- No code changed in this step, so no build impact; the Go gate below was run
  to record backend health for the security baseline.
- `security.md` must be kept current as security-sensitive features are added
  (it states this explicitly in its header and footer).

## Verification Results (execution-only)

- `go test ./src/server/config/ ./src/server/filesystem/ ./src/server/api/` — all pass (cached, `ok`).
- `go vet ./src/server/...` — clean (no output).
- Reviewer smoke per step_09 acceptance: `security.md` exists at the repo
  root; §20 areas all present; `FILESYSTEM_ROOT=/tmp/whatever` boots the server
  rooted at that directory (filesystem root re-resolved through symlinks).

## Notes for the Next Steps

- **Step 10 (deferred by user)**: Playwright E2E suite. Its data must live
  under `tests/e2e/test_data/` with the backend run via `FILESYSTEM_ROOT`
  pointed at that tree — exactly the override verified in this step. Any E2E
  isolation rule changes update `security.md` §8.
