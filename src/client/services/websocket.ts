import { WS_URL } from '../utils/config';
import type { EventMessage } from '../types';

export type EventType = EventMessage['type'];
export type EventHandler = (event: EventMessage) => void;

// Connection lifecycle for the live event channel (plan.md §22, step 27).
// The UI shows a subtle connected/reconnecting indicator and the app keeps
// working on REST alone while disconnected — this status only describes the
// WebSocket, never app health.
export type ConnectionStatus = 'connecting' | 'connected' | 'reconnecting' | 'closed';

export type StatusHandler = (status: ConnectionStatus) => void;

export interface EventClient {
  // on subscribes to one event type and returns an unsubscribe function.
  on(type: EventType, handler: EventHandler): () => void;
  // onStatusChange subscribes to connection-state transitions.
  onStatusChange(handler: StatusHandler): () => void;
  getStatus(): ConnectionStatus;
  // send publishes a message to the backend (currently consumed only for
  // pings; exposed for future client→server messages).
  send(payload: EventMessage): void;
  // close tears the connection down and stops reconnecting.
  close(): void;
}

const MIN_DELAY = 500;
const MAX_DELAY = 8000;

// createEventClient connects to a WebSocket origin and reconnects with bounded
// exponential backoff until close() is called. Event types mirror the backend
// (plan.md §22): filesystem.changed, disk.changed, network.changed,
// usb.changed, bluetooth.changed.
export function createEventClient(baseUrl: string): EventClient {
  const root = baseUrl.replace(/\/+$/, '');
  const handlers = new Map<EventType, Set<EventHandler>>();
  const statusHandlers = new Set<StatusHandler>();

  let socket: WebSocket | null = null;
  let closed = false;
  let reconnectDelay = MIN_DELAY;
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  let status: ConnectionStatus = 'connecting';

  function setStatus(next: ConnectionStatus): void {
    if (status === next) {
      return;
    }
    status = next;
    for (const handler of [...statusHandlers]) {
      handler(next);
    }
  }

  function dispatch(event: EventMessage): void {
    const set = handlers.get(event.type);
    if (!set) {
      return;
    }
    for (const handler of [...set]) {
      handler(event);
    }
  }

  function connect(): void {
    if (closed) {
      return;
    }
    socket = new WebSocket(root);
    socket.addEventListener('message', (message) => {
      try {
        dispatch(JSON.parse(String(message.data)) as EventMessage);
      } catch {
        // ignore malformed frames
      }
    });
    socket.addEventListener('open', () => {
      reconnectDelay = MIN_DELAY;
      setStatus('connected');
    });
    socket.addEventListener('close', () => {
      socket = null;
      if (!closed) {
        reconnectTimer = setTimeout(connect, reconnectDelay);
        reconnectDelay = Math.min(reconnectDelay * 2, MAX_DELAY);
        setStatus('reconnecting');
      }
    });
    socket.addEventListener('error', () => {
      socket?.close();
    });
  }

  connect();

  return {
    on(type, handler) {
      let set = handlers.get(type);
      if (!set) {
        set = new Set<EventHandler>();
        handlers.set(type, set);
      }
      set.add(handler);
      return () => set?.delete(handler);
    },

    onStatusChange(handler) {
      statusHandlers.add(handler);
      return () => statusHandlers.delete(handler);
    },

    getStatus: () => status,

    send(payload) {
      if (socket && socket.readyState === WebSocket.OPEN) {
        socket.send(JSON.stringify(payload));
      }
    },

    close() {
      closed = true;
      if (reconnectTimer) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
      }
      socket?.close();
      socket = null;
      setStatus('closed');
    },
  };
}

// Default event client bound to the configured WebSocket origin (§28).
export const events = createEventClient(WS_URL);
