import { createEffect, For, onCleanup, Show } from 'solid-js';
import { disksStore } from '../stores/disks';
import { navigationStore } from '../stores/navigation';
import { viewStore } from '../stores/view';
import { events } from '../services/websocket';
import { formatSize } from '../utils/format';
import type { Disk } from '../types';

// Disks view (plan.md §6, §19, §45): filesystems reported by the OS in a flat
// table (Device, Mount Point, Filesystem, Total, Used, Available, Usage %,
// Read-only, Removable). A row is only navigable when the server marked its
// mount with a root-relative path — i.e. the mount lives inside the home
// filesystem root. Non-navigable rows (system mounts, /mnt/usb, …) render no
// click handler, so this page can never be used to escape the boundary.
// Refreshes on entry and on disk.changed events (§22).

function navigateTo(d: Disk): void {
  if (!d.path) {
    return;
  }
  navigationStore.openPath(d.path);
  viewStore.setPage('filesystem');
}

function formatPercent(pct: number): string {
  if (!Number.isFinite(pct) || pct < 0) {
    return '—';
  }
  const rounded = Math.round(pct * 10) / 10;
  return `${Number.isInteger(rounded) ? rounded.toFixed(0) : rounded.toFixed(1)}%`;
}

function yesNo(flag: boolean): string {
  return flag ? 'Yes' : 'No';
}

export default function DisksView() {
  const s = () => disksStore.state;

  // Load on view entry and stay fresh while visible: disk.changed events from
  // the poller (mount/unmount, size changes) trigger a reload (§22).
  createEffect(() => {
    if (viewStore.state.page !== 'disks') {
      return;
    }
    void disksStore.load();
    const off = events.on('disk.changed', () => void disksStore.load());
    onCleanup(off);
  });

  return (
    <div class="disks-view">
      <Show when={s().loading && s().items.length === 0}>
        <p class="state-info">Loading…</p>
      </Show>
      <Show when={s().error}>
        {(error) => <p class="state-error">{error()}</p>}
      </Show>
      <Show when={!s().loading && !s().error && s().items.length === 0}>
        <p class="state-info">No disks found.</p>
      </Show>

      <Show when={s().items.length > 0}>
        <div class="disks-table" role="table" aria-label="Disks">
          <div class="disks-row disks-header" role="row">
            <span>Device</span>
            <span>Mount Point</span>
            <span>Filesystem</span>
            <span class="disks-num">Total</span>
            <span class="disks-num">Used</span>
            <span class="disks-num">Available</span>
            <span class="disks-num">Usage %</span>
            <span>Read-only</span>
            <span>Removable</span>
          </div>
          <For each={s().items}>
            {(d) => (
              <div
                class={d.path ? 'disks-row disks-navigable' : 'disks-row'}
                role="row"
                tabindex={d.path ? 0 : undefined}
                onClick={() => navigateTo(d)}
                onKeyDown={(e) => {
                  if (d.path && e.key === 'Enter') {
                    navigateTo(d);
                  }
                }}
                title={
                  d.path
                    ? 'Click to open this mount inside the home directory'
                    : 'Mount point is outside the home directory — not navigable'
                }
              >
                <span title={d.device}>{d.device || '—'}</span>
                <span title={d.mount_point}>{d.mount_point || '—'}</span>
                <span>{d.filesystem || '—'}</span>
                <span class="disks-num">{formatSize(d.total_bytes)}</span>
                <span class="disks-num">{formatSize(d.used_bytes)}</span>
                <span class="disks-num">{formatSize(d.available_bytes)}</span>
                <span class="disks-num">{formatPercent(d.usage_percent)}</span>
                <span>{yesNo(d.read_only)}</span>
                <span>{yesNo(d.removable)}</span>
              </div>
            )}
          </For>
        </div>
      </Show>
    </div>
  );
}
