# Frontend Views (`src/client/views/`)

This directory contains top-level page views rendered inside the main content shell (`App.tsx`).

---

## View Specifications

| View Component | File | Description |
| :--- | :--- | :--- |
| **FilesView** | `FilesView.tsx` | Main filesystem browser page. Displays current directory contents using the active view mode (`List`, `Tree`, or `Directory` grid), handles item selection, and embeds the file preview overlay when a file is open. |
| **DisksView** | `DisksView.tsx` | Displays system disk partitions and filesystems in a flat table (Device, Mount Point, Filesystem, Total, Used, Available, Usage %, Read-only, Removable). Enforces in-root mount navigation security. |
| **NetworkView** | `NetworkView.tsx` | Displays system network status in four distinct tables: Interfaces / LAN, Wi-Fi networks, Bluetooth adapters/devices, and USB peripherals. |
| **RecentFilesView** | `RecentFilesView.tsx` | Displays PostgreSQL-backed recently opened files newest-first. Supports double-click opening with server-side timestamp upserts. |
| **SearchView** | `SearchView.tsx` | Displays filename search results (5-column table rows) and text search results (`path:line` code snippets) with scope selection and 200-item result caps. |
