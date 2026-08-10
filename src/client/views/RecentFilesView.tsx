import { createEffect, For, Show } from 'solid-js';
import { navigationStore } from '../stores/navigation';
import { previewStore } from '../stores/preview';
import { recentStore, RECENT_LIMIT } from '../stores/recent';
import { viewStore } from '../stores/view';
import { formatTime } from '../utils/format';
import { basename, dirname } from '../utils/path';
import { createDelayedOpen } from '../utils/delayedClick';
import type { RecentFile } from '../types';

// Recent files view (plan.md §13, step 24): newest-first list of recently
// opened files from the database. Rows follow the app's cross-directory list
// convention (single click → containing directory, double-click/Enter → open,
// which re-records the timestamp server-side so the file moves to the top).

const FILE_TYPE_LABELS: Record<string, string> = {
  text: 'Text',
  markdown: 'Markdown',
  pdf: 'PDF',
  image: 'Image',
};

function typeLabel(fileType: string): string {
  return FILE_TYPE_LABELS[fileType] ?? fileType;
}

function goToContainingDir(r: RecentFile): void {
  navigationStore.openPath(dirname(r.path));
  viewStore.setPage('filesystem');
}

function openRecent(r: RecentFile): void {
  navigationStore.openPath(dirname(r.path));
  viewStore.setPage('filesystem');
  void previewStore.open(r.path);
  // Re-record the recent entry (§13: reopening updates the timestamp and moves
  // the file to the top); recentAdd returns the fresh list, so the store stays
  // current without a second fetch.
  void recentStore.add(r.path, r.file_type);
}

export default function RecentFilesView() {
  const s = () => recentStore.state;

  // Refresh from the database whenever this view becomes visible.
  createEffect(() => {
    if (viewStore.state.page === 'recent') {
      void recentStore.load();
    }
  });

  // Single-click defers to the containing directory; a double-click within
  // the delay window opens instead (see utils/delayedClick.ts).
  const clicks = createDelayedOpen();

  return (
    <div class="recent-view">
      <Show when={s().loading && s().items.length === 0}>
        <p class="state-info">Loading…</p>
      </Show>
      <Show when={s().error}>
        {(error) => <p class="state-error">{error()}</p>}
      </Show>
      <Show when={!s().loading && !s().error && s().items.length === 0}>
        <p class="state-info">No recent files.</p>
      </Show>
      <Show when={s().truncated && s().items.length > 0}>
        <p class="partial-note">
          Showing the latest {RECENT_LIMIT} — older entries are not kept (§13).
        </p>
      </Show>

      <Show when={s().items.length > 0}>
        <div class="recent-file-results" role="table" aria-label="Recent files">
          <div class="recent-file-header" role="row">
            <span>Name</span>
            <span>Path</span>
            <span>File type</span>
            <span>Opened at</span>
          </div>
          <For each={s().items}>
            {(r) => (
              <div
                class="recent-file-row"
                role="row"
                tabindex="0"
                onClick={() => clicks.schedule(() => goToContainingDir(r))}
                onDblClick={() => clicks.fire(() => openRecent(r))}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    clicks.fire(() => openRecent(r));
                  }
                }}
                title={
                  'Double-click/Enter to open; single click to show its directory'
                }
              >
                <span class="recent-col-name" title={basename(r.path)}>
                  {basename(r.path)}
                </span>
                <span class="recent-col-path" title={r.path}>
                  {r.path}
                </span>
                <span>{typeLabel(r.file_type)}</span>
                <span>{formatTime(r.opened_at)}</span>
              </div>
            )}
          </For>
        </div>
      </Show>
    </div>
  );
}
