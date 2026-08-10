import { createSignal, onMount } from 'solid-js';
import { api, ApiError } from '../services/api';

export default function AppFooter() {
  const [status, setStatus] = createSignal('checking…');
  const [detail, setDetail] = createSignal('');

  onMount(async () => {
    try {
      const health = await api.health();
      setStatus('connected');
      setDetail([health.database, health.filesystem]
        .filter((s): s is string => s !== undefined)
        .map((s) => `backend:${s}`)
        .join(' · '));
    } catch (err) {
      setStatus('unreachable');
      setDetail(err instanceof ApiError ? err.message : String(err));
    }
  });

  return (
    <footer>
      <span>os-browser — file explorer</span>
      <span class="backend-status">
        {status()}
        {detail() ? ` (${detail()})` : ''}
      </span>
    </footer>
  );
}
