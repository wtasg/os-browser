# Step 05 Execution Log: Search (Filename and Text)

Status: **Complete** — Date: 2026-08-10

## Why This Step Exists

The MVP requires two independent, read-only discovery capabilities (plan §12): a `find`-like filename/path search and a `grep`-like text search over supported text files. Both must inherit the step-03/04 boundary guarantees (never follow a symlink out of the root) and add their own resource safety (bounded reads, bounded results, cancellable walks) — a search that can hang on a huge tree or read a binary blob is as bad as one that crashes.

## What Changed (see git log for the diff)

- `src/server/models/models.go` (edited): `SearchOptions` gains `TextSearch`, `MaxFileBytes`; `SearchResult` gains `AbsolutePath`.
- `src/server/filesystem/search.go` (new): `Search` dispatcher, `filenameSearch`, `searchStart`, `searchResultFromFileInfo`, constants (`defaultMaxSearchResults=1000`, `defaultTextSearchFileBytes=512KiB`), `errStopSearch`.
- `src/server/filesystem/text_search.go` (new): `textSearch`, `matchTextFile`, `lineMatch`, `textSearchExtensions` allowlist, `maxSearchLineBytes`.
- `src/server/filesystem/linux.go` (edited): removed the step-03 `Search` stub (now implemented).
- `src/server/filesystem/search_test.go` (new): 12 test functions.

## The WHY Behind Each Decision

1. **Single interface method, field-selected mode.** `Search(ctx, options)` dispatches on `options.TextSearch`. One endpoint-ish contract keeps the `Filesystem` interface stable (step 03) while the API later maps `/api/filesystem/search` and `/api/filesystem/text-search` onto it. Two public methods would have forced handler-side branching anyway; the mode flag is the minimal representation.

2. **Case-sensitive matching, like the real tools.** `find` and `grep` are case-sensitive by default. Being "find-like"/"grep-like" (plan §12) means predictable, tool-familiar semantics — not magical case-insensitivity. One less ambiguity for users and tests.

3. **Symlink safety falls out of `WalkDir` by construction.** `filepath.WalkDir` never follows directory symlinks, so a symlinked-out subtree is listed as a leaf entry but never descended into. Combined with `resolve()` (which already rejects any path whose *final* resolution escapes), search cannot touch data outside the root — `TestFilenameSearchDoesNotFollowSymlinksOut` proves the outside file is never visited. No bespoke symlink logic was needed, which is exactly what we want: the boundary stays in `resolve`, not duplicated per feature.

4. **Errors during the walk are swallowed per-entry, not propagated.** A file that vanishes mid-walk, or is unreadable (`os.Open` fails), yields `return nil` inside `walkFn` — the walk continues and that file is simply absent from results. "Handle unreadable files gracefully" (plan §12). The only errors that propagate are `ctx.Err()` and `errStopSearch`, both deliberate control flow.

5. **`errStopSearch` + `WalkDir`'s error propagation is the bounding mechanism.** When the result cap is hit, the walk returns `errStopSearch`, which is unwrapped to `nil` and the partial results are returned. This bounds total work (walk stops early, not after scanning the whole tree) and total results — both caps required by plan §12/§31.

6. **Text search is a closed allowlist, checked *before* opening the file.** `.txt`, `.md`, source/config/script extensions only. "Do not recursively read arbitrary binary files" (plan §12) is enforced by never even opening a disallowed file, plus two cheap checks on the first bytes: a NUL byte anywhere in the read chunk ⇒ binary ⇒ skip, and `utf8.Valid` failure ⇒ skip. This covers PDFs, images, ELF binaries, and corrupt files without a magic-number database.

7. **Per-file byte cap is an option, default 512 KiB (plan §32).** `MaxFileBytes` (0 ⇒ default) makes the limit configurable exactly as §32 requires; the implementation reads a single bounded chunk and line-scans it, so a multi-GB file is never slurped. `TestTextSearchBoundedByFileBytes` proves a match *beyond* the cap is invisible and a match *within* it is found — the semantic is "search the first N bytes", documented, not "search the whole file cheaply".

8. **`path:line` with a bounded line-text payload.** Results carry `Line` (1-based) and a truncated `LineText` (64 KiB cap) — the frontend can render `path:line` (plan §12) without ever storing a giant single-line file in a response.

9. **Logical paths stay the currency; `AbsolutePath` is carried for display only.** Consistent with step-03 decision #1: search results use root-relative `Path` (safe, navigable), and `AbsolutePath` rides along so the UI can show the full `/home/...` form from plan §12's example without the client ever constructing filesystem paths.

10. **`searchStart` centralizes root/scope resolution.** Both searches share: resolve the logical start (`Root`, default `/`), require it to be a directory, check `ctx` first. One code path = one place to audit for the "can search escape the root?" question.

## Verification

- `go vet ./...` — clean.
- `go test ./src/server/filesystem/` — 27 tests pass (search + prior path/filesystem tests).
- Full `go build ./...` and `go test ./...` — pass.

## Notes for Next Steps

- API mapping (step 10): `/api/filesystem/search` → `TextSearch:false`, `/api/filesystem/text-search` → `TextSearch:true`; `MaxResults`/`MaxFileBytes` flow from query params.
- The `defaultTextSearchFileBytes`/`defaultMaxSearchResults` constants are candidates for config-driven limits later (step 37/38); they are package-level today, so the API layer can pass per-request values now.
