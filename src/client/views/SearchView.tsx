import { createEffect, For, Show } from 'solid-js';
import { detailsStore } from '../stores/details';
import { navigationStore } from '../stores/navigation';
import { previewStore } from '../stores/preview';
import { searchStore } from '../stores/search';
import { settingsStore } from '../stores/settings';
import { viewStore } from '../stores/view';
import { formatSize, formatTime, formatType } from '../utils/format';
import { typeIcon } from '../utils/icons';
import { dirname, isHiddenName } from '../utils/path';
import { createDelayedOpen } from '../utils/delayedClick';
import type { SearchResult } from '../types';

// SearchView (plan.md §4, §12): results-focused page — the search input lives
// in the top bar (step 05), not the view body. Filename results are rows in
// the main filesystem style; text results are `path:line` snippets. Selecting
// a result shows the details panel; double-click/Enter opens it (directories
// navigate, files open in the preview). Running, error, empty, and truncated
// states are surfaced (§30, §31).

function openFile(result: SearchResult): void {
  navigationStore.openPath(dirname(result.path));
  viewStore.setPage('filesystem');
  void previewStore.open(result.path);
}

function openItem(result: SearchResult): void {
  if (result.type === 'directory') {
    navigationStore.openPath(result.path);
    viewStore.setPage('filesystem');
  } else {
    openFile(result);
  }
}

function selectResult(result: SearchResult): void {
  detailsStore.openDetails({
    name: result.name,
    path: result.path,
    absolute_path: result.absolute_path,
    type: result.type,
    size: result.size,
    modified: result.modified,
  });
}

export default function SearchView() {
  const s = () => searchStore.state;
  const idle = () =>
    !s().running && s().query.trim() === '' && !s().error && s().results.length === 0;
  const noMatches = () =>
    !s().running && !s().error && s().query.trim() !== '' && s().results.length === 0;

  // Search always includes hidden files (§10); the Hidden toggle only controls
  // whether hidden results are displayed. Filtering is purely client-side.
  const showHidden = () => settingsStore.state.settings.show_hidden;
  const visibleResults = () => s().results.filter((r) => showHidden() || !isHiddenName(r.name));
  const allHiddenResults = () =>
    !showHidden() && !s().running && s().results.length > 0 && visibleResults().length === 0;

  // Single-click defers selection to the details panel; a double-click within
  // the delay window opens the item instead (see utils/delayedClick.ts).
  const clicks = createDelayedOpen();

  // Clearing the query resets to the idle state so stale results never linger
  // under an empty search box.
  createEffect(() => {
    if (s().query.trim() === '') {
      searchStore.clear();
    }
  });

  return (
    <div class="search-view">
      <Show when={s().running}>
        <p class="state-info" role="status">
          Searching…
        </p>
      </Show>
      <Show when={s().error}>
        {(error) => <p class="state-error">{error()}</p>}
      </Show>
      <Show when={idle()}>
        <p class="state-info">
          Search your home directory by file name or file contents.
        </p>
      </Show>
      <Show when={noMatches()}>
        <p class="state-info">No matches for “{s().query}”.</p>
      </Show>
      <Show when={s().truncated}>
        <p class="partial-note">
          Results are capped at {s().maxResults} — narrow your query to see more
          (§31).
        </p>
      </Show>
      <Show when={allHiddenResults()}>
        <p class="state-info">No visible results — hidden results are hidden.</p>
      </Show>

      <Show when={visibleResults().length > 0 && !s().running}>
        {s().text ? (
          <div class="search-text-results" role="list" aria-label="Text search results">
            <For each={visibleResults()}>
              {(r) => (
                <button
                  class="search-text-row"
                  data-testid={`search-text-result-${r.name}`}
                  role="listitem"
                  onClick={() => openFile(r)}
                >
                  <span class="search-line-ref">
                    {r.path}:{r.line}
                  </span>
                  <code class="search-line-text">{r.line_text}</code>
                </button>
              )}
            </For>
          </div>
        ) : (
          <div class="search-file-results" role="table" aria-label="Filename search results">
            <div class="search-file-header" role="row">
              <span>Path</span>
              <span>Name</span>
              <span>Type</span>
              <span>Size</span>
              <span>Modified</span>
            </div>
            <For each={visibleResults()}>
              {(r) => (
                <div
                  class="search-file-row"
                  data-testid={`search-result-${r.name}`}
                  role="row"
                  tabindex="0"
                  onClick={() => clicks.schedule(() => selectResult(r))}
                  onDblClick={() => clicks.fire(() => openItem(r))}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      clicks.fire(() => openItem(r));
                    }
                  }}
                  title={
                    r.type === 'directory'
                      ? 'Double-click/Enter to open this folder'
                      : 'Double-click/Enter to open in preview'
                  }
                >
                  <span class="search-col-path" title={r.path}>
                    {r.path}
                  </span>
                  <span class="search-col-name">
                    <span class="file-icon">{typeIcon(r.type)}</span>
                    {r.name}
                  </span>
                  <span>{formatType(r.type)}</span>
                  <span>{r.type === 'directory' ? '—' : formatSize(r.size)}</span>
                  <span>{formatTime(r.modified)}</span>
                </div>
              )}
            </For>
          </div>
        )}
      </Show>
    </div>
  );
}
