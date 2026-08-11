import { createEffect, For, Show, createSignal } from 'solid-js';
import { favoritesStore } from '../stores/favorites';
import { navigationStore } from '../stores/navigation';
import { previewStore } from '../stores/preview';
import { recentStore } from '../stores/recent';
import { viewStore } from '../stores/view';
import { formatTime, formatType } from '../utils/format';
import { dirname } from '../utils/path';
import { createFavoriteStatus } from '../utils/favorites';
import type { EntryType, Favorite } from '../types';

// Favorites view (plan.md §3, §18, §19): newest-first list of all favorites
// in the main content area. Directory favorites navigate to the filesystem;
// file favorites open the preview (which re-records the Recent Files entry —
// favorites and recents stay independent). Missing favorites render greyed-out
// with a badge, keep their database record, and refuse navigation while
// surfacing a clear error (§19).

function FavoriteRowView(props: { fav: Favorite }) {
  const status = createFavoriteStatus(() => props.fav);
  const [missingError, setMissingError] = createSignal(false);

  function open(): void {
    if (status.missing()) {
      setMissingError(true);
      return;
    }
    setMissingError(false);
    const path = status.logical();
    if (props.fav.file_type === 'directory') {
      navigationStore.openPath(path);
      viewStore.setPage('filesystem');
      return;
    }
    navigationStore.openPath(dirname(path));
    viewStore.setPage('filesystem');
    void previewStore.open(path);
    // §18: opening a favorite file adds/updates a Recent Files record.
    void recentStore.add(path, props.fav.file_type);
  }

  return (
    <div class="favorite-row-wrap">
      <button
        class={status.missing() ? 'favorites-row missing' : 'favorites-row'}
        onClick={open}
        title={status.missing() ? `${props.fav.name} (missing)` : props.fav.name}
        aria-label={status.missing() ? `${props.fav.name} (missing)` : `Open ${props.fav.name}`}
      >
        <span class="favorites-col-name" title={props.fav.name}>
          <span class="favorite-star">★</span>
          {props.fav.name}
        </span>
        <span class="favorites-col-path" title={props.fav.path}>
          {props.fav.path}
        </span>
        <span class="favorites-col-type">{formatType(props.fav.file_type as EntryType)}</span>
        <span class="favorites-col-added">{formatTime(props.fav.favorited_at)}</span>
        <span class="favorites-col-state">
          <Show when={status.missing()}>
            <span class="missing-badge">Missing</span>
          </Show>
        </span>
      </button>
      <Show when={missingError()}>
        <p class="state-error favorites-missing-note">
          This favorite no longer exists on disk — it was kept in the list.
        </p>
      </Show>
    </div>
  );
}

export default function FavoritesView() {
  // Refresh from the database whenever this view becomes visible.
  createEffect(() => {
    if (viewStore.state.page === 'favorites') {
      void favoritesStore.load();
    }
  });

  const s = () => favoritesStore.state;

  return (
    <div class="favorites-view">
      <Show when={s().loading && s().favorites.length === 0}>
        <p class="state-info">Loading…</p>
      </Show>
      <Show when={s().error}>
        {(error) => <p class="state-error">{error()}</p>}
      </Show>
      <Show when={!s().loading && !s().error && s().favorites.length === 0}>
        <p class="state-info">No favorites yet. Use the star to mark files or folders.</p>
      </Show>

      <Show when={s().favorites.length > 0}>
        <div class="favorites-results" role="table" aria-label="Favorites">
          <div class="favorites-header" role="row">
            <span>Name</span>
            <span>Path</span>
            <span>Type</span>
            <span>Added</span>
            <span />
          </div>
          <For each={s().favorites}>{(fav) => <FavoriteRowView fav={fav} />}</For>
        </div>
      </Show>
    </div>
  );
}
