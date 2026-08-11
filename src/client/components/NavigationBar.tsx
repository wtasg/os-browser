import Breadcrumbs from './Breadcrumbs';
import ConnectionIndicator from './ConnectionIndicator';
import SearchBar from './SearchBar';
import ViewSelector from './ViewSelector';
import { navigationStore } from '../stores/navigation';
import { settingsStore } from '../stores/settings';
import { viewStore } from '../stores/view';

// Top navigation bar (plan.md §13): the exact logical order is
//   Back | Forward | Breadcrumbs | Search | Hidden | List | Tree | Directory |
//   Settings | Live.
// Search is persistent and visible on every page (§4); Breadcrumbs and Search
// share the flexible space while fixed controls keep usable dimensions (§40).
// Hidden's client-side filtering lands in step 06; the Settings view in step 07.

export default function NavigationBar() {
  const showHidden = () => settingsStore.state.settings.show_hidden;

  return (
    <div class="nav-bar">
      <div class="nav-history">
        <button
          data-testid="nav-back"
          onClick={navigationStore.goBack}
          disabled={!navigationStore.canGoBack()}
          title="Back"
          aria-label="Back"
        >
          ←
        </button>
        <button
          data-testid="nav-forward"
          onClick={navigationStore.goForward}
          disabled={!navigationStore.canGoForward()}
          title="Forward"
          aria-label="Forward"
        >
          →
        </button>
      </div>

      <Breadcrumbs />

      <SearchBar />

      <button
        class={showHidden() ? 'hidden-toggle active' : 'hidden-toggle'}
        data-testid="hidden-toggle"
        aria-pressed={showHidden()}
        onClick={() => settingsStore.set('show_hidden', !showHidden())}
        title={showHidden() ? 'Hide hidden files' : 'Show hidden files'}
        aria-label={showHidden() ? 'Hide hidden files' : 'Show hidden files'}
      >
        Hidden
      </button>

      <ViewSelector />

      <button
        class={viewStore.state.page === 'settings' ? 'settings-button active' : 'settings-button'}
        data-testid="settings-button"
        onClick={() => viewStore.setPage('settings')}
        title="Settings"
        aria-label="Settings"
      >
        ⛭
      </button>

      <ConnectionIndicator />
    </div>
  );
}
