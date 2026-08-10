import { WS_URL } from '../utils/config';
import type { EventMessage } from '../types';

export type EventType = EventMessage['type'];
export type EventHandler = (event: EventMessage) => void;

export interface EventClient {
  // on subscribes to one event type and returns an unsubscribe function.
  on(type: EventType, handler: EventHandler): () => void;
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

  let socket: WebSocket | null = null;
  let closed = false;
  let reconnectDelay = MIN_DELAY;
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null;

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
    });
    socket.addEventListener('close', () => {
      socket = null;
      if (!closed) {
        reconnectTimer = setTimeout(connect, reconnectDelay);
        reconnectDelay = Math.min(reconnectDelay * 2, MAX_DELAY);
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
    },
  };
}

// Default event client bound to the configured WebSocket origin (§28).
export const events = createEventClient(WS_URL);
