import { createEffect, For, Show } from 'solid-js';
import SearchBar from '../components/SearchBar';
import { navigationStore } from '../stores/navigation';
import { previewStore } from '../stores/preview';
import { searchStore, SEARCH_MAX_RESULTS } from '../stores/search';
import { viewStore } from '../stores/view';
import { formatSize, formatTime, formatType } from '../utils/format';
import { typeIcon } from '../utils/icons';
import { dirname } from '../utils/path';
import { createDelayedOpen } from '../utils/delayedClick';
import type { SearchResult } from '../types';

// SearchView (plan.md §12, step 23): filename results are rows in the main
// filesystem style (single click → containing folder, double-click/Enter →
// open; directories navigate, files open in the preview). Text results are
// `path:line` snippets that open the file at that directory. Running, error,
// empty, and truncated states are surfaced (§30, §31).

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

function goToContainingDir(result: SearchResult): void {
  navigationStore.openPath(dirname(result.path));
  viewStore.setPage('filesystem');
}

export default function SearchView() {
  const s = () => searchStore.state;
  const idle = () =>
    !s().running && s().query.trim() === '' && !s().error && s().results.length === 0;
  const noMatches = () =>
    !s().running && !s().error && s().query.trim() !== '' && s().results.length === 0;

  // Single-click defers to the containing directory; a double-click within
  // the delay window opens instead (see utils/delayedClick.ts).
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
      <SearchBar />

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
          Results are capped at {SEARCH_MAX_RESULTS} — narrow your query to see more
          (§31).
        </p>
      </Show>

      <Show when={s().results.length > 0 && !s().running}>
        {s().text ? (
          <div class="search-text-results" role="list" aria-label="Text search results">
            <For each={s().results}>
              {(r) => (
                <button class="search-text-row" role="listitem" onClick={() => openFile(r)}>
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
            <For each={s().results}>
              {(r) => (
                <div
                  class="search-file-row"
                  role="row"
                  tabindex="0"
                  onClick={() => clicks.schedule(() => goToContainingDir(r))}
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
