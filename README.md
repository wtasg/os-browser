# os-browser

`os-browser` is a Linux desktop-style web application providing a **strictly read-only browser** for the current user's filesystem (`/home/$USER`), built with a Go backend and a SolidJS/TypeScript frontend.

---

## Architecture Overview

```text
                    ┌─────────────────────────┐
                    │  SolidJS Frontend (UI)  │
                    │      Port: 25002        │
                    └────────────┬────────────┘
                                 │ REST / WebSocket
                    ┌────────────▼────────────┐
                    │    Go HTTP Server       │
                    │      Port: 25001        │
                    └────────────┬────────────┘
                                 │
     ┌──────────────────┬────────┼───────────┬────────────────┐
     │                  │        │           │                │
┌────▼──────┐   ┌───────▼──┐  ┌──▼───┐  ┌────▼────┐   ┌───────▼────────┐
│ Filesystem│   │ Database │  │ Git  │  │ Disks   │   │ Linux Network  │
│ Provider  │   │ (PgSQL)  │  │Prov. │  │ Provider│   │ Provider       │
└───────────┘   └──────────┘  └──────┘  └─────────┘   └────────────────┘
```

The system is designed with interface-based abstractions that isolate Linux OS providers from the high-level application server.

---

## Core Security & Read-Only Safety Boundary

`os-browser` is strictly read-only by design:

- **Filesystem Boundary**: The application boundary is restricted strictly to `/home/$USER`.
- **Path Traversal & Escape Prevention**: All paths coming from the client are validated and resolved on the backend. Relative traversals (`../`) and symlink-based escapes outside the home root are strictly blocked.
- **Read-Only API Surface**: The application provides zero endpoints or UI controls for file mutation (no delete, rename, move, write, upload, chmod, chown, execution, or shell access).

---

## Prerequisites

Before starting `os-browser`, ensure the following tools are installed on your Linux system:

- **Go**: Version 1.26+
- **Node.js**: Version 18+ and `npm`
- **PostgreSQL**: Running locally on port `5432` with pre-created database `os_browser` and user `osbrowser1user`.

---

## Setup Instructions

1. **Clone the repository**:

   ```bash
   git clone https://github.com/wtasg/os-browser.git
   cd os-browser
   ```

2. **Configure environment variables**:

   ```bash
   cp .env.example .env
   ```

3. **Install frontend dependencies**:

   ```bash
   npm install
   ```

---

## Development & Running Commands

### Start Backend Server

```bash
go run ./src/server/cmd/server
```

The backend server runs on `http://127.0.0.1:25001`.

### Start Frontend Server

```bash
npm run dev
```

The SolidJS frontend runs on `http://127.0.0.1:25002`. Open this URL in your web browser.

---

## Build & Testing Commands

### Type Checking & Production Frontend Build

```bash
npx tsc --noEmit
npm run build
```

### Backend Build & Static Analysis

```bash
go vet ./...
go build -o server.exe ./src/server/cmd/server
```

### Full Go Server Test Suite

```bash
go test -count=1 ./src/server/...
```

---

## Features

- **Filesystem Navigation**: Browse home directory files with breadcrumb navigation, back/forward history, client-side sorting, and "Load More" pagination.
- **Multiple View Modes**: Switch seamlessly between **List**, **Tree** (with ASCII branch connectors), and **Directory Grid** layout modes.
- **Rich File Previews**:
  - **Text Files**: Bounded plain text viewer with 1 MiB truncation indicators.
  - **Markdown Documents**: Tabbed toolbar supporting **Source**, **Rendered** (sanitized HTML renderer), and **Split** side-by-side view modes.
  - **PDF Documents**: Native browser PDF rendering via read-only raw streaming endpoint (`/api/filesystem/raw`).
  - **Images & SVG**: Image viewer supporting PNG, JPEG, GIF, WebP, BMP, AVIF, and SVG. SVG files are isolated in `<img>` contexts with response-level `Content-Security-Policy: default-src 'none'; script-src 'none'`.
- **Search UI**: Filename (`find`-like) and Content (`grep`-like) search with whole-home vs current-folder scope toggling and 200-item result capping notices.
- **Git Integration**: Automatic detection of Git repositories with status badges (`[git] [<branch> • clean|changes]`).
- **Recent Files View**: PostgreSQL-backed history tracking recently opened files newest-first with timestamp upserts.
- **Disks Information**: OS disk/filesystem table with in-root mount navigation.
- **Linux Network View**: Four structured tables displaying LAN Interfaces, Wi-Fi networks, Bluetooth devices, and USB peripherals.
- **Real-Time WebSocket Events**: Live UI updates on `filesystem.changed`, `disk.changed`, `network.changed`, `usb.changed`, and `bluetooth.changed` events with visual connection health indicators.
