import { Show } from 'solid-js';
import { detailsStore } from '../stores/details';
import { formatBytes, formatDate } from '../utils/format';
import GitBadge from './GitBadge';

// Details panel rendered inside the main content area (plan.md §18, §43).
// Closed by default; appears when an item is selected and is closable.
// Shows created time and git status when the backend provides them (§7).

export default function DetailsPanel() {
  return (
    <Show when={detailsStore.state.open} fallback={null}>
      <Show when={detailsStore.state.item}>
        {(item) => (
          <aside class="details-panel" aria-label="Details">
            <div class="details-header">
              <strong>Details</strong>
              <button onClick={detailsStore.closeDetails} title="Close" aria-label="Close details">
                ×
              </button>
            </div>
            <dl class="details-body">
              <dt>Name</dt>
              <dd>{item().name}</dd>
              <dt>Path</dt>
              <dd>{item().path}</dd>
              <dt>Type</dt>
              <dd>{item().type}</dd>
              <dt>Size</dt>
              <dd>{item().type === 'directory' ? '—' : formatBytes(item().size)}</dd>
              <dt>Modified</dt>
              <dd>{formatDate(item().modified)}</dd>
              <Show when={item().created}>
                {(created) => (
                  <>
                    <dt>Created</dt>
                    <dd>{formatDate(created())}</dd>
                  </>
                )}
              </Show>
              <Show when={item().type === 'directory'}>
                <dt>Git</dt>
                <dd>
                  <GitBadge path={item().path} />
                </dd>
              </Show>
            </dl>
          </aside>
        )}
      </Show>
    </Show>
  );
}
