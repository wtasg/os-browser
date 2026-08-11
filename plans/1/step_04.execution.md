# Step 04 Execution Log: Path Security Tests

Status: **Complete** — Date: 2026-08-10

## Why This Step Exists

Step 03 wrote the security machinery (`resolve`, `withinRoot`, `EvalSymlinks`). Step 04 exists to *prove* the two plan-level claims that everything else depends on: (1) no path traversal can escape the root, and (2) no symlink — direct, chained, relative, or dangling — can. Security code is only trustworthy when an adversarial test matrix says so; the API layer (step 10) will trust this boundary without re-checking.

## What Changed (see git log for the diff)

- `src/server/filesystem/path_test.go` (new): `TestRejectTraversal`, `TestEncodedTraversalRejected`, `TestEncodedVariantsCannotEscape`, `TestValidPathsResolve`, `TestSymlinkEscapeBlocked`, `TestSymlinkChainEscapeBlocked`, `TestRelativeSymlinkEscapeBlocked`, `TestDanglingSymlinkHandledSafely`, `TestSymlinkWithinRootAllowed`, `TestMissingFilesGiveCleanErrors`, `TestGarbageInputsNeverPanic`.
- `src/server/filesystem/filesystem_test.go` (edited): removed the step-03 smoke `TestSymlinkEscapeBlocked` — superseded by the more thorough version in `path_test.go` (duplicate symbol otherwise fails compilation).

## The WHY Behind the Test Design

1. **Test the boundary at the unit the attacker reaches — `resolve`.** URL-encoded forms are decoded by Go's HTTP server *before* our handler runs, so `..%2f` arrives as `../`. `TestEncodedTraversalRejected` reproduces that transport step (`url.PathUnescape`) and then asserts `ErrInvalidPath`. Testing the raw `%2f` string against `resolve` would be testing the wrong layer.

2. **Double-encoding and backslashes get their own test (`TestEncodedVariantsCannotEscape`).** After one decode, `%252e%252e%252f` → `%2e%2e%2f` — a *literal filename*, not a separator. On Linux backslash is a valid filename character, so `..%5c..%5cetc` is one component, not traversal. The assertion is deliberately weaker here: the input must return *an error* (the literal file doesn't exist) — proving it can never return an escaping path, while not demanding `ErrInvalidPath` for inputs that are merely "weird filenames". This keeps the app able to browse legitimate files containing `\`.

3. **Rejection is strict, so the matrix is a closed enumeration.** Because `validateLogical` rejects `""`, `.`, and `..` components outright (step-03 decision #2), the traversal test can assert exact `ErrInvalidPath` for every raw form — no "no escape happened" heuristics, no tolerance of traversal in cleaned output.

4. **Every symlink failure mode gets a distinct test because each exercises a different code path.** Absolute link → `EvalSymlinks` resolves then real-path `Rel` check fails. Chain (`link1 → link2 → outside`) → `EvalSymlinks` follows all links in one call, proving single resolution is chain-proof. Relative link (`../outside`) → proves the check works on resolved *real* paths, not lexical ones. Dangling link → `EvalSymlinks` returns `ENOENT`, which must surface as a clean error while `List` still reports the link (via `Lstat`) — proving listing never follows children and never aborts.

5. **Positive controls matter as much as negative ones.** `TestSymlinkWithinRootAllowed` proves the boundary isn't over-broad — an in-root symlink still lists/stats/reads. Over-rejecting (blocking all symlinks) would be a correctness bug that makes real home directories unusable (e.g. `~/.cache` symlinks, node_modules symlinks). `TestValidPathsResolve` pins the exact logical→absolute mapping.

6. **`TestGarbageInputsNeverPanic` guards the "errors, not panics" requirement (plan §30/§39).** NUL bytes, invalid UTF-8, 1000-char paths, reserved chars — `resolve` must return an error, never crash the server. `os` functions reject NUL; the test asserts the server survives.

7. **Everything uses `t.TempDir()` (plan §39).** No test touches the real home directory — the step-03 `New()` root validation and the "empty root → home" logic in config are deliberately *not* invoked here; each test constructs its own throwaway root.

## Verification

- `go vet ./src/server/filesystem/` — clean.
- `go test ./src/server/filesystem/` — 15/15 pass, including all security subtests.
- `go build ./...` and full `go test ./...` — pass.

## Notes for Next Steps

- `TestEncodedVariantsCannotEscape` documents the contract the API layer must honor: **it** is responsible for decoding query params before calling the filesystem package (step 10). `resolve` must never see raw percent-encoding.
- The `ErrInvalidPath` / `ErrOutsideRoot` sentinels are the natural inputs for the API error mapping (step 10, plan §30 codes: `invalid_path`, `permission_denied`, `not_found`).
