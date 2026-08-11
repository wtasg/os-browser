import { connectionStatus } from '../stores/events';

// Live-update connection indicator (plan.md §13, §22, step 27): a single
// Unicode dot — green when the WebSocket is connected (Live), red otherwise
// (disconnected/reconnecting). The app keeps working on REST alone when
// disconnected; this indicator only reflects whether live events flow.

export default function ConnectionIndicator() {
  const status = () => connectionStatus();
  const live = () => status() === 'connected';

  const label = () =>
    status() === 'connected'
      ? 'Live'
      : status() === 'closed'
        ? 'Offline'
        : 'Reconnecting…';

  return (
    <span
      class={live() ? 'conn-indicator conn-connected' : 'conn-indicator conn-disconnected'}
      data-testid="live-indicator"
      title={label()}
      aria-label={label()}
      role="status"
      aria-live="polite"
    >
      ●
    </span>
  );
}
