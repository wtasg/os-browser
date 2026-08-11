# os-browser Security Model

This document describes the security model of `os-browser`. It is maintained as
part of the project and is expanded whenever a feature decision materially
changes the security posture. It is grounded in the actual implementation
(`src/server/` backend, `src/client/` frontend) rather than intent.

The application is a **read-only browser** over the current user's home
directory (or an overridden `FILESYSTEM_ROOT`). It has **no filesystem
mutation capability** — no create, delete, rename, move, copy, upload, modify,
or execute operations exist on either the API or the client.

---

## 1. Path Security

- **Root boundary.** The filesystem root is resolved by
  `config.filesystemRoot` (`src/server/config/config.go`): `FILESYSTEM_ROOT`
  (environment, then `.env`), falling back to `os.UserHomeDir()`. It is
  absolutized, cleaned, and must exist as a directory or startup fails.
  `filesystem.New` (`src/server/filesystem/linux.go`) additionally
  `EvalSymlinks`-resolves the root and cleans it, so the effective root is its
  canonical form.
- **Canonicalization & validation.** Every logical path is resolved by
  `LinuxFilesystem.resolve` (`src/server/filesystem/path.go`):
  1. Rejects a leading `/` (paths are root-relative logical paths, never
     absolute client paths).
  2. Rejects any segment that is `""`, `.`, or `..` (`validateLogical`).
  3. Joins against the root and `filepath.Clean`s the candidate.
  4. Verifies the candidate is inside the root (`withinRoot`).
  5. `EvalSymlinks`-resolves the real path and re-checks `withinRoot`, so a
     symlink that escapes the root yields `ErrOutsideRoot`.
- **Path traversal prevention.** Traversal segments are rejected before any
  filesystem operation; `..` never reaches the OS layer. The server never
  trusts client-provided absolute paths — path-bearing requests use the
  root-relative logical form.
- **Absolute vs `~/` application paths.** Favorites and API payloads use the
  application representation (`~/...` for in-root paths, `~` for the root).
  `AppToLogical` converts it back: `~`/`~/` → root, `~/...` → relative, an
  absolute path is accepted **only if it is inside the root** (rejected with
  `ErrOutsideRoot` otherwise). `LogicalToApp` produces the canonical form for
  the wire. This conversion never touches symlinks (see §2).
- **Invalid paths.** Errors are structured (`ErrInvalidPath`,
  `ErrOutsideRoot`, etc.) and surfaced as JSON error bodies without leaking
  internal paths.

## 2. Symlink Security

- **Two distinct path meanings.** A *superficial* path is what the user sees in
  a listing (the link itself); the *target* is where the link points.
- **Read/stat/list operate on the resolved, boundary-checked target.** The
  `resolve` pipeline `EvalSymlinks`-resolves entries and rejects any resolution
  that escapes the root (`ErrOutsideRoot`). A symlink to an in-root file is
  readable; a symlink to an out-of-root target is refused.
- **Favorites store the superficial link path.** Favorite creation converts the
  path with `AppToLogical` and stores it as-is; the target is **never** resolved
  or followed, and the stored record is never rewritten to the target
  (`src/server/api/favorites.go`, plan.md §3). The frontend likewise never
  dereferences a favorited path when displaying or opening it.
- **`FILESYSTEM_ROOT` itself is symlink-resolved** once at construction, so the
  boundary is the canonical root.

## 3. File Security

- **Read-only.** The filesystem backend (`src/server/filesystem/`) exposes only
  `List`, `Stat`, `Read`, `Search`, and `Root`. There is no write API anywhere.
- **File-read limits.** Text/markdown content is read through
  `handleRead` → `readLimited`, bounded by `defaultReadLimit` (1 MiB,
  `src/server/api/server.go`); larger files report `truncated` and the UI shows
  a truncation note. The `Read` path is the same boundary-checked resolver.
- **Raw streaming for native viewers.** PDF/image/SVG are served by
  `handleRaw` (`src/server/api/filesystem.go`) with an allow-listed
  `Content-Type`, `X-Content-Type-Options: nosniff`, `Content-Disposition:
  inline`, and — for SVG — a restrictive `Content-Security-Policy` (see §7).
  Unknown extensions fall back to `application/octet-stream`.
- **Supported preview types.** Only text, markdown, PDF, and image formats are
  previewed; anything else is reported "Unsupported" and is never fetched,
  executed, or downloaded.
- **Unreadable files.** Read/stat failures are converted to structured errors
  and surfaced in the UI; the app never crashes or leaks content.

## 4. API Security

- **Request validation.** JSON bodies are decoded into typed structs; path
  fields are validated through the resolver; settings values are validated
  against the typed model before persistence; favorites are validated and
  de-duplicated (unique path).
- **Path validation.** All path-bearing handlers funnel through `fs.List` /
  `fs.Stat` / `fs.Read` / `fs.Search`, which perform the traversal checks in
  §1. No handler constructs OS paths from client input directly.
- **Database input validation.** Values are bound parameters via pgx — no SQL
  string interpolation. Favorites paths are validated and normalized to the
  application representation before insert.
- **REST & WebSocket boundaries.** `withCORS` (`src/server/api/server.go`)
  allows an explicit origin allowlist (default
  `http://localhost:25002`, `http://127.0.0.1:25002`) and sets `Vary: Origin`;
  unallowed origins get no `Access-Control-Allow-Origin`. The WebSocket
  upgrade (`src/server/websocket/serve.go`) independently enforces the same
  allowlist via `CheckOrigin`, rejecting disallowed origins with a 403.
- **CORS.** Allowed methods/headers are explicit
  (`GET, POST, PUT, DELETE, OPTIONS`; `Content-Type`); preflight does not pass
  through to handlers.
- **Errors.** `writeError`/`writeJSON` produce a uniform structured JSON error
  shape; the mux catch-all returns the same shape for unknown routes (never a
  plain-text 404). Sensitive internals are not echoed.

## 5. Search Security

- **Inside the root.** Search resolves its start root through the same
  `resolve` pipeline (`searchStart` in `src/server/filesystem/search.go`),
  so a search can never escape the filesystem boundary. Filename and text
  (grep) search share this guard.
- **Hidden files are searchable even when display is off.** The server always
  returns hidden entries and hidden search results; the Hidden toggle
  (`settings.show_hidden`) is a **client-side presentation rule only**.
- **Hidden display is not a security boundary.** Nothing about the Hidden
  toggle affects what the server sends or what the client may request. The
  security boundary is the filesystem root, enforced server-side.

## 6. Database Security

- **Environment-based credentials.** Database host/port/name/user/password come
  from the environment / `.env` (`DATABASE_*`); no credentials are committed.
- **Application state only.** PostgreSQL stores favorites
  (`migrations/0002_favorites.sql`) and settings (`user_settings`) plus recent
  files — application state, never file contents or filesystem metadata that
  can go stale. The filesystem remains the source of truth.
- **Isolated test naming.** Test-created records use `test_`/`test_e2e_`
  prefixes so test-owned state is immediately identifiable (§8).

## 7. Browser / Frontend Security

- **Markdown rendering.** `src/client/utils/markdown.ts` escapes the entire
  source (`escapeHtml`) **before** parsing, so raw HTML is inert text; only the
  module's own tags can appear. Link URLs are restricted to `http(s)`, `mailto`,
  and relative targets — `javascript:`, `data:`, and other schemes render as
  plain text (`safeUrl`). Rendered output is assigned via Solid's `innerHTML`
  binding with `target="_blank" rel="noopener noreferrer"`.
- **HTML injection / XSS.** The combination of pre-escape + scheme allowlist
  means user-controlled markdown cannot inject script or event attributes.
  File names and paths rendered elsewhere in the app go through Solid's text
  interpolation (auto-escaped) — never `innerHTML`.
- **PDF and image preview behavior.** Served inline with `nosniff` and
  allow-listed content types; the browser renders them natively. PDFs load in
  an `<iframe>`/viewer; images render as `<img>`.
- **Safe SVG handling.** SVG responses carry
  `Content-Security-Policy: default-src 'none'; script-src 'none';
  style-src 'unsafe-inline'; img-src data:; media-src 'none'; object-src
  'none'; base-uri 'none'; form-action 'none'` (`svgCSP`,
  `src/server/api/filesystem.go`), so active content and external resources in
  an SVG document are blocked even if the file contains them.

## 8. Testing & Security Regression

- **Go unit/integration tests.** `src/server/filesystem/path_test.go` covers
  traversal rejection, root boundaries, and symlink escapes;
  `src/server/api/safety_test.go` and `api_test.go` cover CORS allow/deny,
  `nosniff`, content types, and structured errors; `src/server/websocket`
  covers origin allowlisting. Run with `go test ./...` and `go vet ./...`.
- **Frontend build gate.** `npm run build` (tsc + vite) must pass cleanly.
- **Playwright E2E isolation (implemented, step 10).** The suite
  (`tests/e2e/`, `npm run test:e2e`) starts the backend with `FILESYSTEM_ROOT`
  pointing at a project-local, git-ignored `tests/e2e/test_data/` tree — never
  the real home directory — plus a Vite dev server, and tears both down after
  the run (global-setup/teardown). The tree and all fixture tokens use
  `test_e2e_` prefixes; specs never perform destructive actions. The
  diagnostics fixture captures `console`/`pageerror` and fails tests on
  unexpected errors; the deliberately-404 missing-favorite existence check
  (§19) is allowlisted as expected.
- **Read-only regression.** Any test must assert that no mutation endpoints
  exist and that traversal attempts are rejected.

## 9. Security Bypasses / Threat Model

| Attempted bypass | Server-side control that stops it | Notes |
| :--- | :--- | :--- |
| `path=../../etc/passwd` | `validateLogical` rejects `..`/`.`/empty segments before any OS call. | Also rejected in JSON bodies, not just query strings. |
| Absolute path outside root (`path=/home/other/...`) | `resolve` rejects leading `/`; `AppToLogical` rejects out-of-root absolute paths. | The only accepted absolute form is an in-root path converted to logical. |
| Symlink to an out-of-root target | `EvalSymlinks` + second `withinRoot` check → `ErrOutsideRoot`. | Symlinks resolve against the canonical root only. |
| Favorites pointing at an out-of-root path | `AppToLogical` validates the path against the root before insert. | The superficial (link) path is stored; targets are never followed or substituted. |
| `javascript:`/`data:` links in markdown | `safeUrl` allowlists `http(s)`/`mailto` + relative; other schemes render as text. | Source is HTML-escaped first; no raw HTML reaches the DOM. |
| SVG with embedded `<script>` | `svgCSP` (`script-src 'none'`) + `nosniff`. | External resources also blocked (`img-src data:` only). |
| Cross-origin API calls | `withCORS` origin allowlist; WS `CheckOrigin` allowlist. | Unallowed origins get no CORS headers; WS upgraded only for allowlisted origins. |
| Reading a file larger than the limit | `readLimited` caps text/markdown reads at 1 MiB with a `truncated` flag. | Raw PDF/image streaming is intentional and content-typed. |
| Mutating the filesystem | No write API exists anywhere (backend or client). | The whole application is read-only by construction. |

**Controls that are *not* security boundaries (presentation only):**

- The **Hidden** toggle (`show_hidden`) — a client-side view filter. The server
  always returns hidden files and search results; turning it on or off changes
  nothing about access or enforcement.
- Client-side view modes, sorting, and filtering — purely presentational.

---

*Last reviewed: 2026-08-11. Update this file whenever a feature decision
materially changes the security model (per plans/2/plan.md §20).*
