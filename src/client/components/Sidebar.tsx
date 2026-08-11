import { createResource, createSignal, For, Show } from 'solid-js';
import { api } from '../services/api';
import { favoritesStore } from '../stores/favorites';
import { navigationStore } from '../stores/navigation';
import { previewStore } from '../stores/preview';
import { recentStore } from '../stores/recent';
import { viewStore } from '../stores/view';
import type { Favorite } from '../types';
import { dirname } from '../utils/path';
import { createFavoriteStatus } from '../utils/favorites';

// Sidebar navigation (plan.md §7, §8, §9, §40): a vertical flex column with
// three sections — User Locations (recents + home directories), Favorites
// (independently scrollable), and System (anchored to the bottom). The brand
// header and collapse/expand behavior are preserved; search moves to the top
// bar in a later step. Location and favorite rows that no longer exist on
// disk render greyed-out ("Missing" for favorites) and refuse to navigate
// (§7, §19).

const USER_LOCATIONS: { label: string; path: string }[] = [
  { label: 'Home', path: '/' },
  { label: 'Documents', path: '/Documents' },
  { label: 'Downloads', path: '/Downloads' },
  { label: 'Pictures', path: '/Pictures' },
  { label: 'Videos', path: '/Videos' },
];

function openPathPage(path: string): void {
  navigationStore.openPath(path);
  viewStore.setPage('filesystem');
}

function LocationRow(props: { label: string; path: string }) {
  const [data] = createResource(() => props.path, (p) => api.fsStat(p));
  const missing = () => !data.loading && data.error !== undefined && data() === undefined;
  return (
    <button
      class={missing() ? 'nav-item location-row missing' : 'nav-item location-row'}
      disabled={missing()}
      onClick={() => openPathPage(props.path)}
      title={missing() ? `${props.label} (not found)` : props.label}
      aria-label={missing() ? `${props.label} (not found)` : props.label}
    >
      <span class="nav-label">{props.label}</span>
    </button>
  );
}

function FavoriteRow(props: { fav: Favorite }) {
  const status = createFavoriteStatus(() => props.fav);
  const [clickedMissing, setClickedMissing] = createSignal(false);

  function open(): void {
    if (status.missing()) {
      setClickedMissing(true);
      return;
    }
    setClickedMissing(false);
    const path = status.logical();
    if (props.fav.file_type === 'directory') {
      navigationStore.openPath(path);
      viewStore.setPage('filesystem');
      return;
    }
    openPathPage(dirname(path));
    void previewStore.open(path);
    void recentStore.add(path, props.fav.file_type);
  }

  return (
    <div class="favorite-row-wrap">
      <button
        class={status.missing() ? 'favorite-row missing' : 'favorite-row'}
        data-testid={`favorite-${props.fav.name}`}
        onClick={open}
        title={status.missing() ? `${props.fav.name} (missing)` : props.fav.name}
        aria-label={status.missing() ? `${props.fav.name} (missing)` : `Open ${props.fav.name}`}
      >
        <span class="favorite-star">★</span>
        <span class="favorite-name nav-label">{props.fav.name}</span>
        <Show when={status.missing()}>
          <span class="missing-badge">Missing</span>
        </Show>
      </button>
      <Show when={clickedMissing()}>
        <p class="favorite-missing-note">This favorite no longer exists on disk.</p>
      </Show>
    </div>
  );
}

export default function Sidebar() {
  const collapsed = () => viewStore.state.sidebarCollapsed;
  const activePage = () => viewStore.state.page;

  return (
    <aside class={collapsed() ? 'sidebar sidebar-collapsed' : 'sidebar'} data-testid="sidebar">
      <div class="sidebar-header">
        <button
          class="brand"
          onClick={() => viewStore.setPage('filesystem')}
          title="Filesystem"
          aria-label="Filesystem"
        >
          {collapsed() ? '◧' : 'os-browser'}
        </button>
        <button
          class="collapse-btn"
          onClick={viewStore.toggleSidebar}
          title={collapsed() ? 'Expand sidebar' : 'Collapse sidebar'}
          aria-label={collapsed() ? 'Expand sidebar' : 'Collapse sidebar'}
        >
          {collapsed() ? '›' : '‹'}
        </button>
      </div>

      <nav class="sidebar-nav">
        {/* Section 1 — User Locations (§7) */}
        <section class="sidebar-section" data-testid="recent-section">
          <button
            class={activePage() === 'recent' ? 'section-header active' : 'section-header'}
            onClick={() => viewStore.setPage('recent')}
            title="Recent Files"
            aria-label="Recent Files"
          >
            <span class="nav-icon">◷</span>
            <span class="nav-label">Recent Files</span>
          </button>
          <div class="location-list">
            <For each={USER_LOCATIONS}>
              {(loc) => <LocationRow label={loc.label} path={loc.path} />}
            </For>
          </div>
        </section>

        {/* Section 2 — Favorites (§8) */}
        <section class="sidebar-section sidebar-favorites" data-testid="favorites-section">
          <button
            class={activePage() === 'favorites' ? 'section-header active' : 'section-header'}
            data-testid="favorites-open"
            onClick={() => viewStore.setPage('favorites')}
            title="Open Favorites"
            aria-label="Open Favorites"
          >
            <span class="nav-icon">★</span>
            <span class="nav-label">Favorites</span>
          </button>
          <Show
            when={favoritesStore.state.favorites.length > 0}
            fallback={<p class="sidebar-empty nav-label">No favorites yet.</p>}
          >
            <div class="sidebar-favorites-list">
              <For each={favoritesStore.state.favorites}>
                {(fav) => <FavoriteRow fav={fav} />}
              </For>
            </div>
          </Show>
        </section>

        {/* Section 3 — System (§9), anchored to the bottom */}
        <section class="sidebar-section sidebar-system" data-testid="system-section">
          <button
            class={activePage() === 'disks' ? 'nav-item active' : 'nav-item'}
            onClick={() => viewStore.setPage('disks')}
            title="Disks"
            aria-label="Disks"
          >
            <span class="nav-icon">▤</span>
            <span class="nav-label">Disks</span>
          </button>
          <button
            class={activePage() === 'network' ? 'nav-item active' : 'nav-item'}
            onClick={() => viewStore.setPage('network')}
            title="Network"
            aria-label="Network"
          >
            <span class="nav-icon">⌁</span>
            <span class="nav-label">Network</span>
          </button>
        </section>
      </nav>
    </aside>
  );
}
