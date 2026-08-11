# Step 22 Execution Log: File Preview

Status: **Complete** — Date: 2026-08-10

## What Was Built

File preview for the MVP formats (plan.md §14, §32, §44): opening a file swaps the browser for a preview viewer dispatched by extension. Text and markdown load bounded content via `fsRead`; pdf/png/jpg/jpeg/svg stream through a new read-only raw-bytes endpoint into the browser's native viewers. Markdown offers source/rendered/split modes via a dependency-free, sanitizing renderer. Unsupported files show a clean message and are never fetched or executed. Successfully opened files are recorded in recents (§13).

## New/Changed Files

- `server/api/filesystem.go` — new `GET /api/filesystem/raw` handler: streams `s.fs.Read` bytes with `Content-Type` from an extension map (text/plain, text/markdown, application/pdf, image/png/jpeg/gif/webp/bmp/avif, image/svg+xml), `Content-Disposition: inline`, `X-Content-Type-Options: nosniff`, and for SVG a `Content-Security-Policy` of `default-src 'none'; script-src 'none'; ...` that blocks scripts and external resources. Shares the read-only, boundary-checked `Read()` path (§33); **not** bounded by `readLimit` because PDFs/images are streamed to the browser (§32's boundedness targets text preview/search/metadata/API responses).
- `server/api/server.go` — route registration for `/api/filesystem/raw`.
- `server/api/safety_test.go` — `/api/filesystem/raw` added to the read-only route surface in both enforcement tests (GET+HEAD served, all mutating verbs rejected).
- `server/api/api_test.go` — new tests: raw content-type/downgrade map, inline + nosniff headers, SVG CSP hardening, 404 for missing, 400 for directories.
- `client/types/index.ts` — `PreviewMode` gains `'unsupported'`.
- `client/utils/preview.ts` — strict detection: txt→text, md/markdown→markdown, pdf→pdf, image extensions→image, everything else→`unsupported` (the extra image exts already shipped before this step and share the identical safe `<img>` path). Files with no extension (Makefile, LICENSE, …) are now explicitly unsupported per §14/§44's MVP whitelist.
- `client/services/api.ts` — new `fileUrl(path)` on the typed client returning the absolute raw-bytes URL (single `wirePath` boundary conversion preserved).
- `client/stores/preview.ts` — `open()` now records a recent entry (`POST /api/recent`, detected mode as `file_type`) **only after** a supported file opens successfully; unsupported files never fetch content and are never recorded; recent-recording failures are swallowed (must never break the preview).
- `client/utils/markdown.ts` — new dependency-free renderer. Safety model: block structure is parsed on the raw source, **leaf text is HTML-escaped before inline parsing**, and only the module's own tags can appear; link schemes are restricted to http(s)/mailto/relative (javascript: and friends render as plain text). Supports headings, fenced code, lists (with continuation + block-stop), blockquotes, hr, inline code/strong/emphasis/strikethrough, links.
- `client/components/FilePreview.tsx` — dispatcher (new): header with filename + mode + close; loads text/markdown content from the store and routes to the matching viewer; `unsupported` renders "Unsupported file type".
- `client/components/preview/TextViewer.tsx` — `<pre>` render + truncation notice (§32).
- `client/components/preview/MarkdownViewer.tsx` — source | rendered | split toolbar; rendered/split populate a div via `innerHTML` from the sanitizing renderer; truncation notice.
- `client/components/preview/PdfViewer.tsx` — `<iframe>` to the raw URL; the browser's native PDF viewer renders it (§14 — no custom engine).
- `client/components/preview/ImageViewer.tsx` — `<img>` to the raw URL. SVG loads as an `<img>` (a script-disabled, non-interactive image context per the browser spec) and the raw response adds the block-scripts/external-resources CSP — defense in depth (§14).
- `client/views/FilesView.tsx` — the preview-note stub replaced by `<FilePreview />`, which takes over the content area while a file is open (breadcrumbs stay visible for navigation back).
- `client/index.css` — preview panel, header/toolbar, text/markdown source+rendered, split grid, pdf iframe, image, truncation note styles; removed the dead `.preview-note`.

## Design Decisions & WHY

1. **`/api/filesystem/raw` instead of reusing `/read`.** The read endpoint returns bounded JSON text — useless for binary PDFs/images and wrong for SVG. A dedicated stream endpoint keeps `readLimit` semantics intact for text while letting native viewers load full files; it goes through the same validated `Read()` path so the traversal/boundary contract is unchanged.

2. **SVG isolation is layered.** `<img>` for SVG disables scripts and external resource loads by browser spec; the response-level CSP (`default-src 'none'`) is the second layer. No iframe, no script context ever touches the app. Verified empirically: an SVG containing `<script>document.title=…</script>` left the app title untouched.

3. **Escape leaf text, not the whole source.** Escaping everything up front silently broke `>` blockquotes (fixed mid-step). Parsing blocks on raw lines and escaping only leaf content means markdown markers survive and no user text can ever become markup. Link URLs are scheme-vetted so `javascript:` never becomes a live link.

4. **Unsupported is a first-class mode, not a text fallback.** §44 wants "Unsupported file type", never a raw dump of arbitrary bytes (a `.bin` could be anything). The old text-fallback would have rendered binaries as garbage text. Unsupported files are not fetched, executed, downloaded, or recorded in recents.

5. **Recents fire-and-forget in the store.** Recording happens at the single open point after success; a storage failure must not break the preview. The backend still validates the path before storing (§13: never trust the client).

## Verification

- `npx tsc --noEmit` and `npm run build` — pass (dist `index-3xs0SICI.js` 47.24 kB).
- `go test -count=1 ./src/server/...` — all 9 packages pass, including the new raw-endpoint tests and the updated read-only route enforcement.
- Store-level SSR test (`/tmp/preview_test.mjs`) against the live backend — all six assertions pass: text content loads; markdown content loads; pdf opens without a content fetch; unsupported opens cleanly with no content; a missing file surfaces "Not found"; `close()` fully resets state.
- Live headless E2E (real backend on 25001 + Vite on 25002) using temporary `?open=`/mode-default hooks (reverted afterward) over sample files (since removed from `/home/user`):
  - **note.txt** → text viewer, `<pre>` contains exact content; 1.45 MiB file → truncated at 1 MiB (`truncated=true`, `content_len=1048576`) with the §32 notice shown.
  - **readme.md** → markdown viewer with Source/Rendered/Split toolbar; rendered DOM: `<h1>`, `<strong>`, `<em>`, `<code>`, `<ul>`, `<blockquote>`, fenced `<pre><code>`; `[bad](javascript:alert(1))` renders as plain text; `<script>…</script>` appears escaped; split mode shows source + rendered side by side with the Split button active.
  - **doc.pdf** → `<iframe class="pdf-viewer" src="…/api/filesystem/raw?path=.preview-test%2Fdoc.pdf">`.
  - **pixel.png** → `<img class="image-viewer" src="…raw?path=…pixel.png">`.
  - **icon.svg** → `<img>` to the raw URL; page `<title>` stayed `os-browser` (embedded script never ran).
  - **data.bin** → `Unsupported file type`, nothing fetched.
  - Live endpoint checks: raw serves `application/pdf`, `image/png`, `text/plain` with `inline` + `nosniff`; SVG gets the script-blocking CSP.
  - Recents after the runs: `.preview-test/note.txt`, `readme.md`, `big.txt` recorded with the right `file_type`; unsupported `data.bin` and nonexistent paths never recorded (backend rejects unknown paths server-side).
- Regression: app loads with the preview closed by default; the file listing renders normally.

## Notes

- Temporary hooks used for E2E (auto-open via `?open=`, split-mode default) were reverted; a `rg TEMP|URLSearchParams` sweep confirmed no leftovers (the one remaining `URLSearchParams` is the legitimate `buildQuery`).
- Sample preview files lived at `/home/user/.preview-test/` during verification and were removed afterward; the recents rows for them are harmless.
- No client-side JS test runner exists in the repo; verification follows the established `tsc` + build + store-level SSR + live headless pattern.

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| txt/md/pdf/png/jpg/jpeg/svg all open and display | ✅ |
| Markdown supports source/rendered/split modes | ✅ |
| Unsupported files show a readable message and are not executed/downloaded | ✅ |
| Recent files recorded when a file is opened (supported, successful) | ✅ |
| SVG cannot run scripts or load external resources | ✅ |
| Text/markdown reads bounded with truncation notice (§32) | ✅ |

## Next Steps

- Step 23: Search UI (`SearchBar` + `SearchView` over the existing `fsSearch`/`fsTextSearch` endpoints, with a truncated-results notice); the search store and API layer already exist.
