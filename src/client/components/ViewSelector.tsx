import { For } from 'solid-js';
import { viewStore } from '../stores/view';
import type { ViewMode } from '../types';

// Global view selector (plan.md §8, §45): List | Tree | Directory, wired to
// the shared view store so the same mode applies across all pages.

const MODES: { value: ViewMode; label: string }[] = [
  { value: 'list', label: 'List' },
  { value: 'tree', label: 'Tree' },
  { value: 'directory', label: 'Directory' },
];

export default function ViewSelector() {
  return (
    <div class="view-selector" role="group" aria-label="View mode">
      <For each={MODES}>
        {(mode) => (
          <button
            class={viewStore.state.mode === mode.value ? 'active' : ''}
            onClick={() => viewStore.setMode(mode.value)}
            aria-pressed={viewStore.state.mode === mode.value}
          >
            {mode.label}
          </button>
        )}
      </For>
    </div>
  );
}
