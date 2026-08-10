import { For, Show } from 'solid-js';
import { detailsStore } from '../stores/details';
import { filesystemStore } from '../stores/filesystem';
import { navigationStore } from '../stores/navigation';
import { previewStore } from '../stores/preview';
import { formatBytes, formatDate } from '../utils/format';
import { dirname } from '../utils/path';
import GitBadge from './GitBadge';
import type { FileInfo, SortField } from '../types';

const TYPE_ICONS: Record<FileInfo['type'], string> = {
  directory: '▣',
  file: '▤',
  symlink: '⇢',
  special: '◇',
};

const COLUMNS: { field: SortField; label: string; className: string }[] = [
  { field: 'name', label: 'Name', className: 'col-name' },
  { field: 'type', label: 'Type', className: 'col-type' },
  { field: 'size', label: 'Size', className: 'col-size' },
  { field: 'modified', label: 'Modified', className: 'col-modified' },
];

// FileList: the core list-view browser (plan.md §7, §9, §10, §11, §31).
export default function FileList() {
  let listRef: HTMLDivElement | undefined;

  const sorted = () => filesystemStore.sortedItems();

  function select(item: FileInfo): void {
    filesystemStore.select(item.path);
    detailsStore.openDetails(item);
    listRef?.focus();
  }

  function open(item: FileInfo): void {
    if (item.type === 'directory') {
      navigationStore.openPath(item.path);
    } else {
      void previewStore.open(item.path);
    }
  }

  function onKeyDown(event: KeyboardEvent): void {
    const items = sorted();
    if (items.length === 0) {
      return;
    }
    const currentIndex = items.findIndex((i) => i.path === filesystemStore.state.selectedPath);

    switch (event.key) {
      case 'ArrowDown':
        select(items[Math.min(currentIndex < 0 ? 0 : currentIndex + 1, items.length - 1)]);
        break;
      case 'ArrowUp':
        select(items[currentIndex < 0 ? items.length - 1 : currentIndex - 1]);
        break;
      case 'Enter':
        if (currentIndex >= 0) {
          open(items[currentIndex]);
        }
        break;
      case 'Backspace':
        navigationStore.openPath(dirname(navigationStore.state.path));
        break;
      default:
        return;
    }
    event.preventDefault();
  }

  return (
    <div class="file-list" ref={listRef} tabindex="0" onKeyDown={onKeyDown}>
      <div class="file-list-header" role="row">
        <For each={COLUMNS}>
          {(column) => {
            const active = filesystemStore.state.sort.field === column.field;
            return (
              <button
                class={`col ${column.className}${active ? ' sort-active' : ''}`}
                role="columnheader"
                onClick={() => filesystemStore.setSort(column.field)}
              >
                {column.label}
                <Show when={active}>
                  {' '}
                  {filesystemStore.state.sort.direction === 'asc' ? '↑' : '↓'}
                </Show>
              </button>
            );
          }}
        </For>
      </div>

      <Show when={filesystemStore.state.error}>
        {(error) => <p class="state-error">{error()}</p>}
      </Show>

      <Show when={filesystemStore.state.loading && filesystemStore.state.items.length === 0}>
        <p class="state-info">Loading…</p>
      </Show>

      <Show
        when={
          !filesystemStore.state.loading &&
          !filesystemStore.state.error &&
          filesystemStore.state.items.length === 0
        }
      >
        <p class="state-info">This folder is empty.</p>
      </Show>

      <Show when={!filesystemStore.state.complete && filesystemStore.state.items.length > 0}>
        <p class="partial-note">
          Partial listing — sorting applies to the loaded items only (§31).
        </p>
      </Show>

      <For each={sorted()}>
        {(item) => (
          <div
            class={item.path === filesystemStore.state.selectedPath ? 'file-row selected' : 'file-row'}
            role="row"
            tabindex="-1"
            onClick={() => select(item)}
            onDblClick={() => open(item)}
          >
            <span class="col col-name">
              <span class="file-icon">{TYPE_ICONS[item.type]}</span>
              <span class="file-name">{item.name}</span>
              <Show when={item.type === 'directory'}>
                <GitBadge path={item.path} />
              </Show>
            </span>
            <span class="col col-type">{item.type}</span>
            <span class="col col-size">
              {item.type === 'directory' ? '—' : formatBytes(item.size)}
            </span>
            <span class="col col-modified">{formatDate(item.modified)}</span>
          </div>
        )}
      </For>

      <Show when={filesystemStore.state.hasMore}>
        <button class="load-more" onClick={() => void filesystemStore.loadMore()} disabled={filesystemStore.state.loading}>
          {filesystemStore.state.loading ? 'Loading…' : 'Load more'}
        </button>
      </Show>
    </div>
  );
}
