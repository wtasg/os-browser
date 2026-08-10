# Frontend Stores (`src/client/stores/`)

This directory contains SolidJS reactive state stores created with `createStore` and `createSignal`. Stores maintain state for specific domain areas and provide isolated methods for state mutation.

---

## Store Modules

| Store Module | File | State Managed |
| :--- | :--- | :--- |
| **navigationStore** | `navigation.ts` | Tracks active directory path, navigation history stacks (back/forward), and path navigation actions. |
| **filesystemStore** | `filesystem.ts` | Tracks directory items, loading state, sort field/order, selection, and "Load More" pagination limits (`DEFAULT_LIMIT = 100`). |
| **viewStore** | `view.ts` | Tracks active page (`filesystem`, `disks`, `network`, `recent`, `search`), view mode (`list`, `tree`, `directory`), and sidebar collapse state. |
| **detailsStore** | `details.ts` | Tracks open/close state and metadata for the selected item; issues background `fsStat` refresh with request ID race guards. |
| **previewStore** | `preview.ts` | Tracks preview open state, mode (`text`, `markdown`, `pdf`, `image`, `unsupported`), file content, and truncation status. Records recent file entries upon successful open. |
| **treeStore** | `tree.ts` | Manages lazy-expanding directory tree node state and child node fetching. |
| **disksStore** | `disks.ts` | Manages system disk list state (`Disk[]`) with race-guarded HTTP loading. |
| **networkStore** | `network.ts` | Manages network interfaces, Wi-Fi, Bluetooth, and USB collections with array safety coercion (`?? []`). |
| **recentStore** | `recent.ts` | Tracks PostgreSQL-backed recent file items (`RecentFile[]`) and server limit truncation indicators (`RECENT_LIMIT = 50`). |
| **searchStore** | `search.ts` | Tracks search query, search mode (Text vs Filename), root scope, results (`SearchResult[]`), running state, and 200-item truncation status. |
| **settingsStore** | `settings.ts` | Manages application key-value settings fetched from `/api/settings`. |
| **events Wiring** | `events.ts` | Centralized WebSocket event subscriber. Listens for `filesystem.changed`, `disk.changed`, `network.changed`, `usb.changed`, `bluetooth.changed` and triggers store reloads. Exposes `connectionStatus` signal. |
