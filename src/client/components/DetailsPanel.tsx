import { Show } from 'solid-js';
import { detailsStore } from '../stores/details';
import { favoritesStore } from '../stores/favorites';
import { formatSize, formatTime, formatType } from '../utils/format';
import GitBadge from './GitBadge';

// Details panel rendered inside the main content area (plan.md §18, §43).
// Closed by default; appears when an item is selected and is closable.
// Fields per §7: name, path, type, size, modified, created when available,
// and git status for directories. Directories show their direct children
// count (from `fsStat` — never a recursive scan). The listing data renders
// immediately; a background fsStat refresh fills in the fresh details.
// Failed refreshes keep the known data and show an inline error.
// The header star toggles the selected item's favorite status (§15).

export default function DetailsPanel() {
  return (
    <Show when={detailsStore.state.open} fallback={null}>
      <Show when={detailsStore.state.item}>
        {(item) => (
          <aside class="details-panel" aria-label="Details">
            <div class="details-header">
              <strong>Details</strong>
              <span class="details-header-actions">
                <button
                  class="favorite-star"
                  title={
                    favoritesStore.isFavoritePath(item().path)
                      ? 'Remove from favorites'
                      : 'Add to favorites'
                  }
                  aria-label={
                    favoritesStore.isFavoritePath(item().path)
                      ? 'Remove from favorites'
                      : 'Add to favorites'
                  }
                  aria-pressed={favoritesStore.isFavoritePath(item().path)}
                  onClick={() => {
                    const existing = favoritesStore.favoritePath(item().path);
                    if (existing) {
                      void favoritesStore.remove(existing.id);
                    } else {
                      void favoritesStore.add(item().path);
                    }
                  }}
                >
                  {favoritesStore.isFavoritePath(item().path) ? '★' : '☆'}
                </button>
                <button onClick={detailsStore.closeDetails} title="Close" aria-label="Close details">
                  ×
                </button>
              </span>
            </div>
            <dl class="details-body">
              <dt>Name</dt>
              <dd>{item().name}</dd>
              <dt>Path</dt>
              <dd>{item().path}</dd>
              <dt>Type</dt>
              <dd>{formatType(item().type)}</dd>
              <dt>Size</dt>
              <dd>{item().type === 'directory' ? '—' : formatSize(item().size)}</dd>
              <dt>Modified</dt>
              <dd>{formatTime(item().modified)}</dd>
              <Show when={item().created}>
                {(created) => (
                  <>
                    <dt>Created</dt>
                    <dd>{formatTime(created())}</dd>
                  </>
                )}
              </Show>
              <Show when={item().type === 'directory'}>
                <Show when={item().children_count != null}>
                  <dt>Contents</dt>
                  <dd>
                    {item().children_count} {item().children_count === 1 ? 'item' : 'items'}
                  </dd>
                </Show>
                <dt>Git</dt>
                <dd>
                  <GitBadge path={item().path} />
                </dd>
              </Show>
            </dl>
            <Show when={detailsStore.state.loading}>
              <p class="details-note">Refreshing details…</p>
            </Show>
            <Show when={detailsStore.state.error}>
              {(error) => <p class="state-error details-note">{error()}</p>}
            </Show>
          </aside>
        )}
      </Show>
    </Show>
  );
}
