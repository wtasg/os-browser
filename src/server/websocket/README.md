# Server WebSocket Package (`src/server/websocket/`)

This package provides the real-time WebSocket connection hub, client handler lifecycle, and background hardware poller.

---

## Package Architecture

- **Hub (`hub.go`)**: Central event broadcasting engine. Manages active client registrations, unregistrations, and thread-safe event broadcasts. Implements non-blocking channel sends to protect against slow consumers.
- **Serve (`serve.go`)**: Upgrades incoming HTTP requests at `/ws` to WebSocket connections. Validates client Origin headers against configured CORS origins, spawns read/write pumps, and handles ping/pong heartbeat timeouts.
- **Poller (`poller.go`)**: Background polling service monitoring disk mounts, network interfaces, USB devices, and Bluetooth status. Broadcasts system change events (`disk.changed`, `network.changed`, `usb.changed`, `bluetooth.changed`) to the WebSocket hub when hardware state transitions occur.
