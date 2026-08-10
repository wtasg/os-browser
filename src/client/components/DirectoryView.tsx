import { For, Show, createSignal, onCleanup, onMount } from 'solid-js';

// Generic directory/grid view (plan.md §8, §45): a simple wrapping grid of
// name+icon tiles with click-to-select and double-click/Enter to open. The
// entry type is generic so other listings (disks, network, recent) can reuse
// it; nothing here depends on the filesystem model.

export interface GridEntry<D = unknown> {
  key: string;
  label: string;
  icon: string;
  isFolder: boolean;
  data: D;
}

export type GridStatus = { kind: 'loading' | 'error' | 'empty'; text?: string } | null;

export interface DirectoryViewProps<D = unknown> {
  items: GridEntry<D>[];
  selectedKey: string | null;
  onSelect(entry: GridEntry<D>): void;
  onOpen(entry: GridEntry<D>): void;
  status?: GridStatus;
  partial?: boolean;
}

const TILE_WIDTH = 132;

export default function DirectoryView<D>(props: DirectoryViewProps<D>) {
  let containerRef: HTMLDivElement | undefined;
  const [columns, setColumns] = createSignal(5);

  function measure(): void {
    const width = containerRef?.clientWidth ?? 0;
    setColumns(Math.max(1, Math.floor(width / TILE_WIDTH)));
  }

  onMount(() => {
    measure();
    window.addEventListener('resize', measure);
    onCleanup(() => window.removeEventListener('resize', measure));
  });

  function onKeyDown(event: KeyboardEvent): void {
    const items = props.items;
    if (items.length === 0) {
      return;
    }
    const index = items.findIndex((e) => e.key === props.selectedKey);
    let next = index;

    switch (event.key) {
      case 'ArrowRight':
        next = index < 0 ? 0 : Math.min(index + 1, items.length - 1);
        break;
      case 'ArrowLeft':
        next = index < 0 ? 0 : Math.max(index - 1, 0);
        break;
      case 'ArrowDown':
        next = index < 0 ? 0 : Math.min(index + columns(), items.length - 1);
        break;
      case 'ArrowUp':
        next = index < 0 ? 0 : Math.max(index - columns(), 0);
        break;
      case 'Enter':
        if (index >= 0) {
          props.onOpen(items[index]);
        }
        return;
      default:
        return;
    }
    event.preventDefault();
    if (next >= 0 && next < items.length) {
      props.onSelect(items[next]);
      containerRef?.focus();
    }
  }

  return (
    <div class="directory-view" ref={containerRef} tabindex="0" onKeyDown={onKeyDown}>
      <Show when={props.status?.kind === 'error'}>
        <p class="state-error">{props.status?.text ?? 'Failed to load.'}</p>
      </Show>
      <Show when={props.status?.kind === 'loading'}>
        <p class="state-info">Loading…</p>
      </Show>
      <Show when={props.status?.kind === 'empty'}>
        <p class="state-info">{props.status?.text ?? 'This folder is empty.'}</p>
      </Show>
      <Show when={props.partial && props.items.length > 0}>
        <p class="partial-note">Partial listing — the grid shows the loaded items only (§31).</p>
      </Show>

      <For each={props.items}>
        {(entry) => (
          <div
            class={entry.key === props.selectedKey ? 'grid-tile selected' : 'grid-tile'}
            onClick={() => props.onSelect(entry)}
            onDblClick={() => props.onOpen(entry)}
          >
            <span class="grid-icon">{entry.icon}</span>
            <span class="grid-label">{entry.label}</span>
          </div>
        )}
      </For>
    </div>
  );
}
