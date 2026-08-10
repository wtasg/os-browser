# SolidJS Frontend (`src/client/`)

The `src/client/` directory contains the single-page web application built with **SolidJS**, **TypeScript**, and **Vite**. It provides a responsive, Linux desktop-style user interface for browsing files, viewing rich previews, searching system contents, inspecting disk/network state, and receiving real-time WebSocket updates.

---

## Directory Architecture

```text
src/client/
├── components/   # Modular UI components (Sidebar, NavigationBar, FilePreview, etc.)
├── views/        # Page views (FilesView, DisksView, NetworkView, RecentFilesView, SearchView)
├── services/     # Low-level network transport (HTTP client, WebSocket client, Git cache)
├── stores/       # SolidJS reactive state management modules
├── types/        # TypeScript type definitions and API contract interfaces
├── utils/        # Path manipulation, size/date formatters, icons, and sanitizing Markdown renderer
├── App.tsx       # Main application layout shell
├── index.css     # CSS styles
├── index.html    # Vite entry HTML document
└── main.tsx      # Client mounting script
```

---

## Technical Highlights

- **Reactive State (Stores)**: Component logic is decoupled from state management via SolidJS `createStore` signals. Stores (`filesystem`, `disks`, `network`, `search`, etc.) maintain local state and execute async network requests with race-token guards.
- **WebSocket Event Wiring**: A central event subscriber (`stores/events.ts`) receives backend event broadcasts (`filesystem.changed`, `disk.changed`, `network.changed`) and automatically reloads relevant stores.
- **Rich Media Preview Engine**: Supports plain text (bounded at 1 MiB), tabbed Markdown (Source / Rendered / Split), native PDF iframe streaming, and isolated image/SVG rendering.

---

## Detailed Subdirectory Documentation

- [components/README.md](components/README.md) — Specs for UI components and preview viewers.
- [views/README.md](views/README.md) — Specs for main page view components.
- [services/README.md](services/README.md) — API, WebSocket, and caching service layers.
- [stores/README.md](stores/README.md) — SolidJS state store documentation.
- [types/README.md](types/README.md) — TypeScript domain model declarations.
- [utils/README.md](utils/README.md) — Helper functions and formatting utilities.
