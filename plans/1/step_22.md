# Step 22: File Preview

## Objective

Implement file preview for the supported MVP formats: txt, md, pdf, png/jpg/jpeg, svg.

## References

- plan.md: §14 (File Preview), §32 (File Reading), §44 (File Preview Flow)

## Prerequisites

- plans/step_19.md (opening files), plans/step_17.md (preview store)

## Tasks

1. `components/FilePreview.tsx`:
   - Dispatch by extension to the correct viewer (plan.md §44).
   - Unsupported types show a clean `Unsupported file type` message — never auto-download or execute (plan.md §44).
   - Opening a file records a recent-file entry via `POST /api/recent` (plan.md §13) with the detected file type.

2. `components/preview/TextViewer.tsx`:
   - Fetch `fsRead` (bounded server-side) and render in `<pre>`; handle large-file truncation notice.

3. `components/preview/MarkdownViewer.tsx`:
   - Modes: **source** | **rendered** | **split** (plan.md §14).
   - Rendered mode uses a minimal markdown renderer (keep dependency lightweight; sanitize output).

4. `components/preview/PdfViewer.tsx`:
   - Use the browser's native PDF viewer (e.g., `<iframe src="/api/filesystem/read?path=...">` or `<embed>`) — no custom PDF engine (plan.md §14).

5. `components/preview/ImageViewer.tsx`:
   - `<img>` for png/jpg/jpeg.
   - SVG: treat carefully — serve/display in an isolated context that blocks scripts and external resources so arbitrary active content cannot compromise the app (plan.md §14).

## Acceptance Criteria

- txt/md/pdf/png/jpg/jpeg/svg all open and display.
- Markdown supports source/rendered/split modes.
- Unsupported files show a readable message and are not executed/downloaded.
- Recent files are recorded when a file is opened.
