import { createMemo, createSignal, For, Show } from 'solid-js';
import { renderMarkdown } from '../../utils/markdown';

// Markdown viewer (plan.md §5, §39, step 08): Raw | Rendered | Split modes.
// Rendered output comes from the sanitizing renderer in utils/markdown.ts
// (all input is escaped first, link schemes restricted) and is safe for
// innerHTML. The rendered HTML is a reactive memo bound via Solid's native
// innerHTML prop — switching modes remounts the pane, but the binding always
// re-attaches content, so Raw → Rendered can never render blank (§5).

export type MdMode = 'raw' | 'rendered' | 'split';

const MODES: { value: MdMode; label: string; testid: string }[] = [
  { value: 'raw', label: 'Raw', testid: 'markdown-mode-raw' },
  { value: 'rendered', label: 'Rendered', testid: 'markdown-mode-rendered' },
  { value: 'split', label: 'Split', testid: 'markdown-mode-split' },
];

export default function MarkdownViewer(props: { content: string; truncated: boolean }) {
  const [mode, setMode] = createSignal<MdMode>('rendered');
  const renderedHtml = createMemo(() => renderMarkdown(props.content));

  return (
    <div class="markdown-viewer">
      <div class="preview-toolbar" role="group" aria-label="Markdown view mode">
        <For each={MODES}>
          {(m) => (
            <button
              class={mode() === m.value ? 'preview-tool active' : 'preview-tool'}
              data-testid={m.testid}
              aria-pressed={mode() === m.value}
              onClick={() => setMode(m.value)}
              title={`${m.label} view`}
              aria-label={`${m.label} view`}
            >
              {m.label}
            </button>
          )}
        </For>
      </div>

      <Show when={mode() === 'raw'}>
        <pre class="markdown-source" data-testid="markdown-raw-content">
          {props.content}
        </pre>
      </Show>

      <Show when={mode() === 'rendered'}>
        <div
          class="markdown-rendered"
          data-testid="markdown-rendered-content"
          innerHTML={renderedHtml()}
        />
      </Show>

      <Show when={mode() === 'split'}>
        <div class="markdown-split" data-testid="markdown-split-view">
          <pre class="markdown-source" data-testid="markdown-split-raw-content">
            {props.content}
          </pre>
          <div
            class="markdown-rendered"
            data-testid="markdown-split-rendered-content"
            innerHTML={renderedHtml()}
          />
        </div>
      </Show>

      <Show when={props.truncated}>
        <p class="truncation-note">File is large — showing the first portion only.</p>
      </Show>
    </div>
  );
}
