# Step 08 Execution Log

Status: **Implemented** — Date: 2026-08-11
(Execution record only — verification is performed separately by the reviewer.)

## Objective

Fix the Markdown viewer's Raw→Rendered blank-render bug and reposition the file viewer Close button to the immediate left of the filename (plan.md §5, §6).

## Files

### Modified

| Path | Change |
| --- | --- |
| `src/client/components/preview/MarkdownViewer.tsx` | Rewritten per the grounded fix (plan.md §5, §39): rendered HTML is a `createMemo(() => renderMarkdown(props.content))` bound via Solid's native `innerHTML={renderedHtml()}`; mode buttons relabeled Raw/Rendered/Split; all §31 test IDs added. |
| `src/client/components/FilePreview.tsx` | Close button (`×`) moved to the immediate left of the filename in `.preview-header`; `data-testid="file-viewer"` on the wrapper, `data-testid="file-viewer-close"` + `aria-label`/`title` on the button. |
| `src/client/index.css` | `.preview-header button` loses `margin-left: auto`; `.preview-mode` gains it, so the header reads `[×] [Filename] [Mode — right aligned]` (§6 target layout `[X] [Filename] [Mode]`). |

## Design

- **Markdown bug fix** (plan.md §5): the previous code set `renderedRef.innerHTML` inside a `createEffect` that only tracked `props.content`; toggling modes remounted the `ref` div without re-running the effect, leaving Rendered empty. Replacing the effect/ref with a memo + `innerHTML={renderedHtml()}` binding means content is attached whenever the pane mounts — no lifecycle synchronization bug. Raw and Split both render from the same `props.content`; Split's 2-column grid already places raw left and rendered right (plan.md §5).
- **Test IDs** (step_08, §31): buttons `markdown-mode-raw` / `markdown-mode-rendered` / `markdown-mode-split`; panes `markdown-raw-content`, `markdown-rendered-content`, `markdown-split-view`, `markdown-split-raw-content`, `markdown-split-rendered-content`. Mode buttons get `aria-pressed`, `title`, and `aria-label` (§41).
- **Truncation note** kept (plan.md §5 sample text); unsupported/preview behavior unchanged.

## Challenges

1. The `ref` was shared between the `rendered` and `split` panes — a single ref bound to two conditionally-mounted divs. Removing the imperative ref entirely (memo + declarative binding) eliminates that class of bug at the root instead of patching each pane.
2. Relocating the Close button required reversing the header flex alignment: the old `button { margin-left: auto }` pushed `[X]` to the far right; that rule moved to `.preview-mode` so the mode label stays right-aligned while the close button sits immediately left of the filename.

## Caveats

- `innerHTML` is used only with the sanitizing renderer in `utils/markdown.ts` (input escaped, link schemes restricted) — no new injection surface.
- Split mode uses the same memo for both panes; a content change updates both simultaneously (raw always mirrors rendered source).

## Verification Results (execution-only)

- `npm run build` (tsc `--noEmit` + vite) — passes (57 modules).
- Reviewer smoke per step_08 acceptance: open a `.md`, switch Raw → Rendered → Split repeatedly with no blank render and no console errors; Close button appears immediately left of the filename; `file-viewer`, `file-viewer-close`, and the six markdown test IDs present.

## Notes for the Next Steps

- **Step 09**: `security.md` authoring + `FILESYSTEM_ROOT` override verification (config already supports it per plan.md §35).
- **Step 10 (deferred by user)**: Playwright E2E suite; `markdown.spec.ts` and `viewer.spec.ts` will assert exactly the regression this step fixed (repeated mode switching + close-button position).
