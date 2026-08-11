import { Match, Switch, onMount } from 'solid-js';
import DetailsPanel from './components/DetailsPanel';
import NavigationBar from './components/NavigationBar';
import Sidebar from './components/Sidebar';
import { favoritesStore } from './stores/favorites';
import { searchStore } from './stores/search';
import { settingsStore } from './stores/settings';
import { viewStore } from './stores/view';
import { initEventWiring } from './stores/events';
import { events } from './services/websocket';
import type { Settings } from './types';
import DisksView from './views/DisksView';
import FavoritesView from './views/FavoritesView';
import FilesView from './views/FilesView';
import NetworkView from './views/NetworkView';
import RecentFilesView from './views/RecentFilesView';
import SearchView from './views/SearchView';
import SettingsView from './views/SettingsView';

// Application shell (plan.md §18, §43): sidebar on the left, main region with
// a navigation bar on top and the content area below, and the details panel
// rendered inside the content area when an item is selected. On mount the
// shell enables the global WebSocket → store wiring (step 27): live events
// refresh disks/network/filesystem stores and drive the connection indicator.

// applySettings pushes the persisted model onto the stores that consume it
// (plan.md §12 "loads the settings model during application initialization").
// show_hidden is read directly from settingsStore by the list/tree/directory
// and search views (§10), so no extra store holds it.
function applySettings(s: Settings): void {
  viewStore.setMode(s.default_view);
  searchStore.setText(s.default_search_mode === 'text');
  searchStore.setMaxResults(s.max_search_results);
}

export default function App() {
  onMount(() => {
    initEventWiring(events);
    // Boot-time data layer (step 03): favorites + settings load in parallel.
    // First render is not blocked — these settle in the background.
    void Promise.all([favoritesStore.load(), settingsStore.load()]).then(() =>
      applySettings(settingsStore.state.settings),
    );
  });

  const page = () => viewStore.state.page;

  return (
    <div class="app-shell">
      <Sidebar />
      <main class="main-region">
        <NavigationBar />
        <div class="content">
          <section class="content-area">
            <Switch>
              <Match when={page() === 'filesystem'}>
                <FilesView />
              </Match>
              <Match when={page() === 'disks'}>
                <DisksView />
              </Match>
              <Match when={page() === 'network'}>
                <NetworkView />
              </Match>
              <Match when={page() === 'recent'}>
                <RecentFilesView />
              </Match>
              <Match when={page() === 'search'}>
                <SearchView />
              </Match>
              <Match when={page() === 'favorites'}>
                <FavoritesView />
              </Match>
              <Match when={page() === 'settings'}>
                <SettingsView />
              </Match>
            </Switch>
          </section>
          <DetailsPanel />
        </div>
      </main>
    </div>
  );
}
