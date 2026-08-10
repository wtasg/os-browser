import { createSignal } from 'solid-js';
import type { ConnectionStatus, EventClient } from '../services/websocket';
import { gitCache } from '../services/gitCache';
import { disksStore } from './disks';
import { filesystemStore } from './filesystem';
import { navigationStore } from './navigation';
import { networkStore } from './network';
import { normalizePath } from '../utils/path';
import type { EventMessage } from '../types';

// Global WebSocket → store wiring (plan.md §22, step 27). Set up once at app
// startup (App passes the singleton event client); stores themselves stay
// WebSocket-free so they remain testable in isolation. The event client
// ignores unknown event types already, and a failed connection never blocks
// the app — REST keeps working and the UI shows the connection state via
// `connectionStatus` (plan.md §22, §38).

const FS_DEBOUNCE_MS = 300;

const [connectionStatus, setConnectionStatus] = createSignal<ConnectionStatus>('connecting');

let fsTimer: ReturnType<typeof setTimeout> | null = null;
let initialized = false;

// Reload the visible directory when a change lands inside it (or the root,
// where everything is visible). A change in a parent directory does not alter
// the current listing, so it is deliberately ignored.
function scheduleFilesystemRefresh(changed: string): void {
  const path = normalizePath(changed);
  if (fsTimer) {
    clearTimeout(fsTimer);
  }
  fsTimer = setTimeout(() => {
    fsTimer = null;
    const current = normalizePath(navigationStore.state.path);
    if (current === '/' || path === current || path.startsWith(`${current}/`) || current.startsWith(`${path}/`)) {
      void filesystemStore.load(current);
    }
  }, FS_DEBOUNCE_MS);
}

function onFilesystemChanged(event: EventMessage): void {
  gitCache.invalidate(event.path ?? '/');
  scheduleFilesystemRefresh(event.path ?? '/');
}

export function initEventWiring(client: EventClient): void {
  if (initialized) {
    return;
  }
  initialized = true;

  setConnectionStatus(client.getStatus());
  client.onStatusChange(setConnectionStatus);

  client.on('filesystem.changed', onFilesystemChanged);
  client.on('disk.changed', () => void disksStore.load());
  client.on('network.changed', () => void networkStore.load());
  client.on('usb.changed', () => void networkStore.load());
  client.on('bluetooth.changed', () => void networkStore.load());
}

export { connectionStatus };
