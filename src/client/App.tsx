import { Match, Switch } from 'solid-js';
import DetailsPanel from './components/DetailsPanel';
import NavigationBar from './components/NavigationBar';
import Sidebar from './components/Sidebar';
import { viewStore } from './stores/view';

// Application shell (plan.md §18, §43): sidebar on the left, main region with
// a navigation bar on top and the content area below, and the details panel
// rendered inside the content area when an item is selected.

export default function App() {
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
                <h2>Filesystem</h2>
                <p>File browsing view lands in a later step.</p>
              </Match>
              <Match when={page() === 'disks'}>
                <h2>Disks</h2>
                <p>Disk view lands in a later step.</p>
              </Match>
              <Match when={page() === 'network'}>
                <h2>Network</h2>
                <p>Network view lands in a later step.</p>
              </Match>
              <Match when={page() === 'recent'}>
                <h2>Recent Files</h2>
                <p>Recent files view lands in a later step.</p>
              </Match>
              <Match when={page() === 'search'}>
                <h2>Search</h2>
                <p>Search view lands in a later step.</p>
              </Match>
            </Switch>
          </section>
          <DetailsPanel />
        </div>
      </main>
    </div>
  );
}
