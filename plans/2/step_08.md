# Step 08: Frontend — Preview Fixes (Markdown Viewer & File Viewer Close Button)

## Objective

Fix the Markdown viewer's Raw→Rendered blank-render bug and reposition the file viewer Close button to the immediate left of the filename. Both changes are small, isolated preview-component fixes.

## References

- plan.md: §5 (Markdown Viewer Bug Fix — root cause and grounded fix), §6 (File Viewer Close Button), §28 (viewer.spec.ts), §31 (preview `data-testid`s), §39 (Markdown Rendering Requirement), §44 (File Matrix — `MarkdownViewer.tsx`, `FilePreview.tsx`)

## Prerequisites

- None beyond the existing preview components.

## Tasks

1. **MarkdownViewer fix** — `src/client/components/preview/MarkdownViewer.tsx` (plan.md §5, §39):
   - Root cause: `createEffect` only tracked `props.content`; toggling `mode()` remounted the `ref` div without re-running the effect, leaving Rendered empty.
   - Replace the `createEffect` + `renderedRef.innerHTML` approach with a reactive memo bound via Solid's `innerHTML`:

     ```tsx
     const renderedHtml = createMemo(() => renderMarkdown(props.content));
     ...
     <div class="markdown-rendered" innerHTML={renderedHtml()} />
     ```

   - Modes: **Raw** (source `<pre>`), **Rendered** (`innerHTML` binding), **Split** (raw pane left, rendered pane right — both from `props.content`, plan.md §5).
   - Keep the truncation note.
   - Test IDs (plan.md §31; note the plan's inline sample uses `markdown-raw`/`markdown-rendered`/`markdown-split` — reconcile to a single consistent set, e.g. the §31 names `markdown-mode-raw`, `markdown-mode-rendered`, `markdown-mode-split` for the buttons and `markdown-raw-content`, `markdown-rendered-content`, `markdown-split-view`, `markdown-split-raw-content`, `markdown-split-rendered-content` for panes, matching `markdown.spec.ts`).

2. **File viewer close button** — `src/client/components/FilePreview.tsx` (plan.md §6):
   - Current header: `[Filename] [Mode] [X]`. Target: `[X] [Filename] [Mode]`.
   - Move the `×` button to the immediate left of `<strong class="preview-filename">` inside `<div class="preview-header">`.
   - Add `data-testid="file-viewer-close"`, `aria-label="Close preview"`, and a `title`; add `data-testid="file-viewer"` to the wrapper.
   - Behavior unchanged: close returns to the previous view.

3. **Verify** — `npx tsc --noEmit` and `npm run build` pass; manual smoke: open a `.md`, switch Raw → Rendered → Split repeatedly with no blank render and no console errors (this is the regression the E2E suite asserts in Step 10).

## Acceptance Criteria

- Raw → Rendered mode switching always renders content (bug fixed); Split shows raw left and rendered right.
- Close button appears immediately left of the filename in the preview header.
- `file-viewer`, `file-viewer-close`, and markdown test IDs are present.
- `npm run build` passes.
