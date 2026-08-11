import { For, Show } from 'solid-js';
import { detailsStore } from '../stores/details';
import { favoritesStore } from '../stores/favorites';
import { filesystemStore } from '../stores/filesystem';
import { navigationStore } from '../stores/navigation';
import { previewStore } from '../stores/preview';
import { settingsStore } from '../stores/settings';
import { formatSize, formatTime } from '../utils/format';
import { typeIcon } from '../utils/icons';
import { dirname, isHiddenName } from '../utils/path';
import GitBadge from './GitBadge';
import type { FileInfo, SortField } from '../types';

const COLUMNS: { field: SortField; label: string; className: string }[] = [
  { field: 'name', label: 'Name', className: 'col-name' },
  { field: 'type', label: 'Type', className: 'col-type' },
  { field: 'size', label: 'Size', className: 'col-size' },
  { field: 'modified', label: 'Modified', className: 'col-modified' },
];

// FileList: the core list-view browser (plan.md §7, §9, §10, §11, §31).
export default function FileList() {
  let listRef: HTMLDivElement | undefined;

  const showHidden = () => settingsStore.state.settings.show_hidden;

  // Hidden entries are dropped client-side when the toggle is off (§10); the
  // server is never told about the preference.
  const visible = () =>
    filesystemStore.sortedItems().filter((i) => showHidden() || !isHiddenName(i.name));

  // When the listing contains only hidden entries (and they are hidden) the
  // folder is not empty — surface the presentation-only nature of the filter.
  const allHidden = () =>
    !showHidden() &&
    !filesystemStore.state.loading &&
    filesystemStore.state.items.length > 0 &&
    visible().length === 0;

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

  function toggleFavorite(item: FileInfo): void {
    void favoritesStore.toggle(item.path, item.name, item.type);
  }

  function onKeyDown(event: KeyboardEvent): void {
    const items = visible();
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
        <span class="col col-star" aria-label="Favorite" />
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

      <Show when={favoritesStore.state.error}>
        {(error) => <p class="state-error">Favorites: {error()}</p>}
      </Show>

      <Show when={filesystemStore.state.error}>
        {(error) => <p class="state-error">{error()}</p>}
      </Show>

      <Show when={filesystemStore.state.loading && filesystemStore.state.items.length === 0}>
        <p class="state-info">Loading…</p>
      </Show>

      <Show when={allHidden()}>
        <p class="state-info">No visible items — hidden files are hidden.</p>
      </Show>

      <Show
        when={
          !allHidden() &&
          !filesystemStore.state.loading &&
          !filesystemStore.state.error &&
          filesystemStore.state.items.length === 0
        }
      >
        <p class="state-info">This folder is empty.</p>
      </Show>

      <Show when={!filesystemStore.state.complete && visible().length > 0}>
        <p class="partial-note">
          Partial listing — sorting applies to the loaded items only (§31).
        </p>
      </Show>

      <For each={visible()}>
        {(item) => {
          const favorite = () => favoritesStore.isFavorite(item.path);
          return (
            <div
              class={item.path === filesystemStore.state.selectedPath ? 'file-row selected' : 'file-row'}
              data-testid={`file-row-${item.name}`}
              role="row"
              tabindex="-1"
              onClick={() => select(item)}
              onDblClick={() => open(item)}
            >
              <span class="col col-star">
                <button
                  class={favorite() ? 'star-toggle active' : 'star-toggle'}
                  data-testid={`star-${item.name}`}
                  aria-pressed={favorite()}
                  title={favorite() ? 'Remove from favorites' : 'Add to favorites'}
                  aria-label={favorite() ? `Remove ${item.name} from favorites` : `Add ${item.name} to favorites`}
                  onClick={(e) => {
                    e.stopPropagation();
                    toggleFavorite(item);
                  }}
                >
                  {favorite() ? '★' : '☆'}
                </button>
              </span>
              <span class="col col-name">
                <span class="file-icon">{typeIcon(item.type)}</span>
                <span class="file-name">{item.name}</span>
                <Show when={item.type === 'directory'}>
                  <GitBadge path={item.path} />
                </Show>
              </span>
              <span class="col col-type">{item.type}</span>
              <span class="col col-size">
                {item.type === 'directory' ? '—' : formatSize(item.size)}
              </span>
              <span class="col col-modified">{formatTime(item.modified)}</span>
            </div>
          );
        }}
      </For>

      <Show when={filesystemStore.state.hasMore}>
        <button class="load-more" onClick={() => void filesystemStore.loadMore()} disabled={filesystemStore.state.loading}>
          {filesystemStore.state.loading ? 'Loading…' : 'Load more'}
        </button>
      </Show>
    </div>
  );
}
