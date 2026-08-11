import { For } from 'solid-js';
import { viewStore } from '../stores/view';
import type { ViewMode } from '../types';

// Global view selector (plan.md §8, §13, §45): List | Tree | Directory as
// compact Unicode controls (☷ ☷ ▦) wired to the shared view store so the same
// mode applies across all pages. Each icon-only button carries descriptive
// title/aria-label text (§41).

const MODES: { value: ViewMode; label: string; glyph: string; testid: string }[] = [
  { value: 'list', label: 'List', glyph: '☷', testid: 'view-list' },
  { value: 'tree', label: 'Tree', glyph: '☷', testid: 'view-tree' },
  { value: 'directory', label: 'Directory', glyph: '▦', testid: 'view-directory' },
];

export default function ViewSelector() {
  return (
    <div class="view-selector" role="group" aria-label="View mode">
      <For each={MODES}>
        {(mode) => (
          <button
            class={viewStore.state.mode === mode.value ? 'active' : ''}
            data-testid={mode.testid}
            onClick={() => viewStore.setMode(mode.value)}
            aria-pressed={viewStore.state.mode === mode.value}
            title={mode.label}
            aria-label={mode.label}
          >
            {mode.glyph}
          </button>
        )}
      </For>
    </div>
  );
}
