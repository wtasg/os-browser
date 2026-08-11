import Breadcrumbs from './Breadcrumbs';
import ConnectionIndicator from './ConnectionIndicator';
import FavoritesDropdown from './FavoritesDropdown';
import ViewSelector from './ViewSelector';
import { navigationStore } from '../stores/navigation';

// Top navigation bar (plan.md §18, §43): back/forward history controls,
// breadcrumbs, the global view selector, the favorites dropdown (§15), and
// the live-update connection indicator.

export default function NavigationBar() {
  return (
    <div class="nav-bar">
      <div class="nav-history">
        <button
          onClick={navigationStore.goBack}
          disabled={!navigationStore.canGoBack()}
          title="Back"
          aria-label="Back"
        >
          ‹
        </button>
        <button
          onClick={navigationStore.goForward}
          disabled={!navigationStore.canGoForward()}
          title="Forward"
          aria-label="Forward"
        >
          ›
        </button>
      </div>
      <Breadcrumbs />
      <FavoritesDropdown />
      <ViewSelector />
      <ConnectionIndicator />
    </div>
  );
}
