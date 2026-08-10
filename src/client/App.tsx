import { Match, Switch, onMount } from 'solid-js';
import DetailsPanel from './components/DetailsPanel';
import NavigationBar from './components/NavigationBar';
import Sidebar from './components/Sidebar';
import { viewStore } from './stores/view';
import { initEventWiring } from './stores/events';
import { events } from './services/websocket';
import DisksView from './views/DisksView';
import FilesView from './views/FilesView';
import NetworkView from './views/NetworkView';
import RecentFilesView from './views/RecentFilesView';
import SearchView from './views/SearchView';

// Application shell (plan.md §18, §43): sidebar on the left, main region with
// a navigation bar on top and the content area below, and the details panel
// rendered inside the content area when an item is selected. On mount the
// shell enables the global WebSocket → store wiring (step 27): live events
// refresh disks/network/filesystem stores and drive the connection indicator.

export default function App() {
  onMount(() => initEventWiring(events));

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
            </Switch>
          </section>
          <DetailsPanel />
        </div>
      </main>
    </div>
  );
}
