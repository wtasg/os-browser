import { WS_URL } from '../utils/config';
import type { EventMessage } from '../types';

// Live event subscription (expanded in a later step). For now this wires the
// URL resolution so no component ever hard-codes the WebSocket origin.
export function connectEvents(onEvent: (event: EventMessage) => void): () => void {
  const socket = new WebSocket(WS_URL);
  socket.addEventListener('message', (message) => {
    try {
      onEvent(JSON.parse(String(message.data)) as EventMessage);
    } catch {
      // ignore malformed frames
    }
  });
  return () => socket.close();
}
