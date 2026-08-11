import { createSignal, For, onMount, Show } from 'solid-js';
import { favoritesStore } from '../stores/favorites';
import { navigationStore } from '../stores/navigation';
import { fromAppPath } from '../utils/path';

// Toolbar favorites dropdown (plan.md §15): lists favorite filenames; clicking
// one navigates to the favorited path. Toggle state resets whenever the list
// changes so a stale open menu never lingers.

export default function FavoritesDropdown() {
  const [open, setOpen] = createSignal(false);

  onMount(() => {
    void favoritesStore.load();
  });

  function toggle(): void {
    setOpen((o) => !o);
  }

  function navigate(path: string): void {
    setOpen(false);
    navigationStore.openPath(fromAppPath(path));
  }

  return (
    <div class="favorites-dropdown">
      <button
        onClick={toggle}
        title="Favorites"
        aria-label="Favorites"
        aria-expanded={open()}
        class="favorites-toggle"
      >
        ★
      </button>
      <Show when={open()}>
        <div class="favorites-menu" role="menu">
          <Show
            when={favoritesStore.state.favorites.length > 0}
            fallback={<div class="favorites-menu-empty">No favorites yet.</div>}
          >
            <For each={favoritesStore.state.favorites}>
              {(fav) => (
                <button
                  class="favorites-menu-item"
                  role="menuitem"
                  onClick={() => navigate(fav.path)}
                  title={fav.path}
                >
                  {fav.name}
                </button>
              )}
            </For>
          </Show>
        </div>
      </Show>
    </div>
  );
}
