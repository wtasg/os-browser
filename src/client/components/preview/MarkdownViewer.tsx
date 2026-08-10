import { For, Show, createEffect, createSignal } from 'solid-js';
import { renderMarkdown } from '../../utils/markdown';

// Markdown viewer (plan.md §14): source | rendered | split modes. Rendered
// output comes from the sanitizing renderer in utils/markdown.ts (all input
// is escaped first, link schemes restricted) and is safe for innerHTML.

type MdMode = 'source' | 'rendered' | 'split';

const MODES: { value: MdMode; label: string }[] = [
  { value: 'source', label: 'Source' },
  { value: 'rendered', label: 'Rendered' },
  { value: 'split', label: 'Split' },
];

export default function MarkdownViewer(props: { content: string; truncated: boolean }) {
  const [mode, setMode] = createSignal<MdMode>('rendered');
  let renderedRef: HTMLDivElement | undefined;

  createEffect(() => {
    if (renderedRef) {
      renderedRef.innerHTML = renderMarkdown(props.content);
    }
  });

  return (
    <div class="markdown-viewer">
      <div class="preview-toolbar" role="group" aria-label="Markdown view mode">
        <For each={MODES}>
          {(m) => (
            <button
              class={mode() === m.value ? 'preview-tool active' : 'preview-tool'}
              onClick={() => setMode(m.value)}
            >
              {m.label}
            </button>
          )}
        </For>
      </div>

      <Show when={mode() === 'source'}>
        <pre class="markdown-source">{props.content}</pre>
      </Show>

      <Show when={mode() === 'rendered'}>
        <div class="markdown-rendered" ref={renderedRef} />
      </Show>

      <Show when={mode() === 'split'}>
        <div class="markdown-split">
          <pre class="markdown-source">{props.content}</pre>
          <div class="markdown-rendered" ref={renderedRef} />
        </div>
      </Show>

      <Show when={props.truncated}>
        <p class="truncation-note">File is large — showing the first portion only (§32).</p>
      </Show>
    </div>
  );
}
