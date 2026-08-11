# Server API Package (`src/server/api/`)

This package provides the HTTP REST API router, endpoint request handlers, CORS middleware, structured JSON error formatting, and read-only safety enforcement.

---

## Route Registry (`server.go`)

| Endpoint | HTTP Method | Handler | Description |
| :--- | :--- | :--- | :--- |
| `/api/health` | `GET` | `handleHealth` | Health check endpoint returning backend, database, and filesystem status. |
| `/api/filesystem/root` | `GET` | `handleRoot` | Returns absolute user home directory and logical root `/`. |
| `/api/filesystem/list` | `POST` | `handleList` | Lists directory entries; JSON body `{path, page_size, cursor}` (§14). |
| `/api/filesystem/stat` | `GET` | `handleStat` | Returns detailed stat metadata for a file or directory. |
| `/api/filesystem/read` | `GET` | `handleRead` | Reads bounded plain text file content (capped at 1 MiB). |
| `/api/filesystem/raw` | `GET` | `handleRaw` | Streams raw binary/media bytes (PDF iframe, images, SVG with CSP). |
| `/api/filesystem/search` | `POST` | `handleSearch` | Conducts filename/path searches; JSON body `{query, root, max_results}`. |
| `/api/filesystem/text-search` | `POST` | `handleTextSearch` | Conducts text content searches; JSON body `{query, root, max_results}`. |
| `/api/favorites` | `GET`, `POST` | `handleFavoritesList`, `handleFavoriteAdd` | Lists favorites (newest first) and adds one from an application path. |
| `/api/favorites/names` | `GET` | `handleListFavoriteFilenames` | Returns just the favorite filenames (toolbar dropdown). |
| `/api/favorites` | `DELETE` | `handleFavoriteRemove` | Removes a favorite by its database ID (`{ "id": number }` body). |
| `/api/disks` | `GET` | `handleDisks` | Lists OS disk partitions with in-root mount logical path resolution. |
| `/api/network/interfaces` | `GET` | `handleNetworkInterfaces` | Returns network interface list (always marshals `[]`). |
| `/api/network/connections` | `GET` | `handleNetworkConnections` | Returns active network connection list. |
| `/api/network/bluetooth` | `GET` | `handleNetworkBluetooth` | Returns Bluetooth adapters/devices list. |
| `/api/network/usb` | `GET` | `handleNetworkUSB` | Returns USB peripherals list. |
| `/api/git/info` | `GET` | `handleGitInfo` | Returns Git repository branch and dirty/clean status. |
| `/api/recent` | `GET`, `POST` | `handleRecentList`, `handleRecentAdd` | Lists and records recently opened files in PostgreSQL. |
| `/api/settings` | `GET`, `PUT` | `handleSettingsGet`, `handleSettingsPut` | Reads the typed settings model (all four keys, defaults applied) and validates/persists updates. |
| `/ws` | `GET` | `handleWS` | Upgrades HTTP connection to live WebSocket event stream. |

---

## Safety Enforcement (`safety_test.go`)

`TestNoDestructiveFilesystemRoutes` audits all registered routes to verify that no verb mutates the tree: write-intent verbs (`PUT`, `PATCH`, `DELETE`) are strictly rejected, and `POST` is served only on the body-carrying read endpoints (list, search, text-search — plan.md §14) where it never modifies a file. `TestReadOnlyVerbsOnly` asserts the registered surface is exactly the read-only verb set.
