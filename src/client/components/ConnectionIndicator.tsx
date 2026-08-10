import { connectionStatus } from '../stores/events';

// Subtle live-update connection indicator (plan.md §22, §38, step 27). It
// reflects only the WebSocket status — the app continues to work on REST
// alone when disconnected, and this pill simply says whether live events are
// flowing (Live) or being retried (Reconnecting…). Statuses:
//   connecting → initial handshake   connected → Live
//   reconnecting → retrying with backoff   closed → Offline.

const LABELS: Record<string, string> = {
  connecting: 'Connecting…',
  connected: 'Live',
  reconnecting: 'Reconnecting…',
  closed: 'Offline',
};

export default function ConnectionIndicator() {
  const status = () => connectionStatus();

  return (
    <span
      class={`conn-indicator conn-${status()}`}
      title={
        status() === 'connected'
          ? 'Live updates connected'
          : status() === 'closed'
            ? 'Live updates disabled'
            : 'Live updates unavailable — reconnecting'
      }
      role="status"
      aria-live="polite"
    >
      <span class="conn-dot" aria-hidden="true" />
      {LABELS[status()]}
    </span>
  );
}
