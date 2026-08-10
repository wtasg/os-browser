# Server API Package (`src/server/api/`)

This package provides the HTTP REST API router, endpoint request handlers, CORS middleware, structured JSON error formatting, and read-only safety enforcement.

---

## Route Registry (`server.go`)

| Endpoint | HTTP Method | Handler | Description |
| :--- | :--- | :--- | :--- |
| `/api/health` | `GET` | `handleHealth` | Health check endpoint returning backend, database, and filesystem status. |
| `/api/filesystem/root` | `GET` | `handleRoot` | Returns absolute user home directory and logical root `/`. |
| `/api/filesystem/list` | `GET` | `handleList` | Lists directory entries with sorting and pagination parameters. |
| `/api/filesystem/stat` | `GET` | `handleStat` | Returns detailed stat metadata for a file or directory. |
| `/api/filesystem/read` | `GET` | `handleRead` | Reads bounded plain text file content (capped at 1 MiB). |
| `/api/filesystem/raw` | `GET` | `handleRaw` | Streams raw binary/media bytes (PDF iframe, images, SVG with CSP). |
| `/api/filesystem/search` | `GET` | `handleSearch` | Conducts filename/path searches using pattern matching. |
| `/api/filesystem/text-search` | `GET` | `handleTextSearch` | Conducts text content searches inside text files. |
| `/api/disks` | `GET` | `handleDisks` | Lists OS disk partitions with in-root mount logical path resolution. |
| `/api/network/interfaces` | `GET` | `handleNetworkInterfaces` | Returns network interface list (always marshals `[]`). |
| `/api/network/connections` | `GET` | `handleNetworkConnections` | Returns active network connection list. |
| `/api/network/bluetooth` | `GET` | `handleNetworkBluetooth` | Returns Bluetooth adapters/devices list. |
| `/api/network/usb` | `GET` | `handleNetworkUSB` | Returns USB peripherals list. |
| `/api/git/info` | `GET` | `handleGitInfo` | Returns Git repository branch and dirty/clean status. |
| `/api/recent` | `GET`, `POST` | `handleRecentList`, `handleRecentAdd` | Lists and records recently opened files in PostgreSQL. |
| `/api/settings` | `GET`, `PUT` | `handleSettingsGet`, `handleSettingsPut` | Reads and updates key-value application settings. |
| `/ws` | `GET` | `handleWS` | Upgrades HTTP connection to live WebSocket event stream. |

---

## Safety Enforcement (`safety_test.go`)

`TestNoDestructiveFilesystemRoutes` audits all registered routes to verify that `POST`, `PUT`, `DELETE`, and `PATCH` HTTP verbs on filesystem resources are strictly rejected with HTTP `405 Method Not Allowed`.
