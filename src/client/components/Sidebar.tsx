import { For } from 'solid-js';
import { viewStore } from '../stores/view';
import type { ActivePage } from '../types';

// Sidebar navigation (plan.md §17): left region with section links, an
// expand/collapse control at the top-right inside the sidebar, and a compact
// icon-only strip when collapsed.

const SECTIONS: { page: ActivePage; label: string; icon: string }[] = [
  { page: 'search', label: 'Search', icon: '⌕' },
  { page: 'disks', label: 'Disks', icon: '▤' },
  { page: 'recent', label: 'Recent Files', icon: '◷' },
  { page: 'network', label: 'Network', icon: '⌁' },
];

export default function Sidebar() {
  const collapsed = () => viewStore.state.sidebarCollapsed;
  const activePage = () => viewStore.state.page;

  return (
    <aside class={collapsed() ? 'sidebar sidebar-collapsed' : 'sidebar'}>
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
        <For each={SECTIONS}>
          {(section) => (
            <button
              class={activePage() === section.page ? 'nav-item active' : 'nav-item'}
              onClick={() => viewStore.setPage(section.page)}
              title={section.label}
              aria-label={section.label}
            >
              <span class="nav-icon">{section.icon}</span>
              <span class="nav-label">{section.label}</span>
            </button>
          )}
        </For>
      </nav>
    </aside>
  );
}
