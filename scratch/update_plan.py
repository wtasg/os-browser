import sys
import os

plan_content = """# os-browser — Feature Extension 1 Specification

## Objective

Extend the existing `os-browser` application with:

1. Favorites
2. Global search
3. Markdown viewer fixes
4. File viewer close-button repositioning
5. Redesigned three-section sidebar
6. Hidden-file toggle
7. Settings view
8. Revised top-bar layout
9. Comprehensive Playwright end-to-end testing

The existing architecture, technology stack, API conventions, database, read-only filesystem restrictions, and interface-based Go backend architecture must remain intact.

**Do not rewrite the application. Inspect the existing implementation first and extend it cleanly.**

---

## 0. Spec Rating & Architectural Audit

### Overall Spec Rating: 8.8 / 10

The specification provides exceptional clarity regarding feature requirements, UI interaction models, safety constraints, and end-to-end testing expectations. However, the initial draft contained generic assumptions about backend routing, migration directory paths, endpoint URIs, and SolidJS state lifecycle. This updated specification grounds all requirements directly in the codebase established during Plan 1 execution (`plans/1/`).

### Ratings Breakdown

| Dimension | Score | Assessment & Analysis |
| :--- | :---: | :--- |
| **Requirements & UX Scope** | **9.5/10** | Clear, unambiguous feature requirements across Favorites, Global Search, Markdown viewing, Sidebar, Top Bar, Hidden files, and Settings. |
| **Read-Only Safety & Constraints** | **10.0/10** | Strict boundary enforcement (`/home/$USER` home root isolation, read-only filesystem guarantee, zero filesystem mutation endpoints). |
| **Codebase Alignment & Technical Accuracy** | **6.2/10 → 9.8/10** | *Initially flawed*: Assumed Chi/Gin router, root `/migrations` folder, `/api/search` paths, and generic React/Vue lifecycle. *Updated*: Fully aligned with Go standard library `http.ServeMux` (Go 1.22+), embedded `src/server/database/migrations/*.sql` via `//go:embed`, existing `user_settings` table, `database.Store` interface, and SolidJS signals/effects. |
| **Testability & Verification Spec** | **9.5/10** | Mandates Playwright E2E suite with deterministic fixture isolation (`FILESYSTEM_ROOT`), explicit selector strategy (`data-testid`), and flakiness prevention rules. |

### Critical Architectural Audit Findings & Fixes Incorporated

1. **Embedded Database Migrations Location**:
   - *Inaccuracy*: Generic SQL migration runner or root `migrations/` directory.
   - *Reality*: Migrations live in `src/server/database/migrations/*.sql` and are compiled into the binary via `//go:embed migrations/*.sql` in `src/server/database/database.go`. The root `migrations/` directory is unused. Migration `0002_favorites.sql` must be placed in `src/server/database/migrations/`.

2. **Backend HTTP Routing & Service Contracts**:
   - *Inaccuracy*: `GET /api/search` and `GET /api/text-search`.
   - *Reality*: Existing search endpoints in `src/server/api/server.go` are `GET /api/filesystem/search` and `GET /api/filesystem/text-search`. Favorites will follow standard `mux.HandleFunc("GET /api/favorites", s.handleFavoritesList)` routes on Go standard library `http.ServeMux`.

3. **Database Store Abstraction**:
   - *Inaccuracy*: Isolated `FavoritesStore` package.
   - *Reality*: The backend uses a unified `database.Store` interface in `src/server/database/database.go` implemented by `PostgresStore`. New store operations (`AddFavorite`, `RemoveFavorite`, `ListFavorites`, `IsFavorite`) will extend `database.Store`.

4. **Markdown Viewer Reactive Bug Root Cause**:
   - *Inaccuracy*: Generic lifecycle or unmounted state assumption.
   - *Reality*: In `src/client/components/preview/MarkdownViewer.tsx`, `renderedRef` is assigned to a `<div>` element inside `<Show when={mode() === 'rendered'}>`. Switching mode unmounts the `<div ref={renderedRef}>`. Toggling back to `'rendered'` remounts a new `<div>`, updating `renderedRef`. But `createEffect(() => { if (renderedRef) renderedRef.innerHTML = renderMarkdown(props.content); })` only tracks `props.content`, so `mode()` toggles do not re-trigger the effect, leaving the new element empty. Fix requires tracking `mode()` or using SolidJS `innerHTML={renderMarkdown(props.content)}` binding directly.

5. **File Viewer Close Button Positioning**:
   - *Inaccuracy*: Generic header description.
   - *Reality*: `src/client/components/FilePreview.tsx` renders `<div class="preview-header">`. The close button `<button onClick={previewStore.close}>×</button>` is currently the *last* child. It must be moved to the *first* child position before `<strong class="preview-filename">`.

6. **Settings Persistence Infrastructure**:
   - *Inaccuracy*: Creating a new settings database architecture.
   - *Reality*: `user_settings` table (`key TEXT PRIMARY KEY, value JSONB`) and `GET /api/settings` / `PUT /api/settings` endpoints are *already implemented* in `src/server/database/migrations/0001_init.sql` and `src/server/api/settings.go`. Extension requires adding UI controls in `src/client/views/SettingsView.tsx` and mapping settings keys (e.g. `show_hidden`, `default_view`).

---

## 1. Existing Architecture & Codebase Map

The application consists of a Go backend and a SolidJS frontend:

```text
os-browser/
├── src/
│   ├── client/                  ## SolidJS / TypeScript Frontend
│   │   ├── components/          ## UI components (NavigationBar, Sidebar, FileList, SearchBar, etc.)
│   │   │   └── preview/         ## File previewers (MarkdownViewer, TextViewer, PdfViewer, ImageViewer)
│   │   ├── views/               ## Main page views (FilesView, DisksView, NetworkView, RecentFilesView, SearchView)
│   │   ├── stores/              ## SolidJS state stores (filesystem, navigation, recent, search, view, preview, etc.)
│   │   ├── services/            ## API & WebSocket services (api.ts, websocket.ts, gitCache.ts)
│   │   ├── types/               ## TypeScript type definitions (index.ts)
│   │   ├── utils/               ## Helpers (path.ts, config.ts, markdown.ts)
│   │   ├── App.tsx              ## Main application shell & router
│   │   ├── main.tsx             ## SolidJS entrypoint
│   │   └── index.css            ## Minimal CSS design system
│   │
│   └── server/                  ## Go Backend
│       ├── cmd/
│       │   └── server/          ## Executable entrypoint (main.go)
│       ├── api/                 ## HTTP handlers, router & CORS (server.go, filesystem.go, recent.go, settings.go)
│       ├── database/            ## PostgreSQL store & embedded migrations (database.go, migrations/*.sql)
│       ├── filesystem/          ## Read-only FS resolver, directory lister, search engine (linux.go, search.go, text_search.go)
│       ├── disk/                ## Linux disk & mount provider (linux.go)
│       ├── network/             ## Network interface, Wi-Fi, Bluetooth, USB info (linux.go)
│       ├── git/                 ## Git repository detector (git.go)
│       ├── websocket/           ## Event hub & client handler (hub.go, client.go)
│       ├── config/              ## Environment & .env loader (config.go)
│       └── models/              ## Shared domain structs
│
├── package.json                 ## Frontend dependencies & scripts
├── go.mod                       ## Go dependencies (Go 1.26, pgx/v5, gorilla/websocket, fsnotify)
├── tsconfig.json                ## TypeScript configuration
└── vite.config.ts               ## Vite bundler configuration
```

Runtime Configuration & Ports:

```text
Server: http://127.0.0.1:25001
Client: http://127.0.0.1:25002
PostgreSQL: 127.0.0.1:5432 (Database: os_browser, User: osbrowser1user)
```

The application is:
* Linux/Ubuntu focused
* Read-only with respect to the OS filesystem
* Filesystem root restricted to the current user's home directory (`/home/$USER`)
* Go backend (Go standard library `net/http` router using Go 1.22+ pattern matching)
* SolidJS frontend
* PostgreSQL for application state
* REST API + WebSocket live events

These constraints remain unchanged.

---

## 2. Critical Safety Constraint

This extension must **not introduce any filesystem mutation capability**.

Favorites and settings are application state and may be persisted in PostgreSQL.

The following remain strictly forbidden:
* Delete files
* Rename files
* Move files
* Copy files
* Create files
* Create directories
* Upload files
* Modify files
* Execute files
* Execute arbitrary commands

Adding Favorites must not accidentally introduce filesystem write operations.

---

## 3. Feature: Favorites

Users should be able to mark files and directories as favorites.

### Sidebar Integration

Add a **Favorites** section below Recent Files / Default Locations.

The Favorites section contains:
* A top-level button `[Open Favorites]` for opening the Favorites view in the main content area
* A scrollable list of favorite files and directories

Conceptually:

```text
┌──────────────────────────┐
│ Recents / Locations      │
│   Home                   │
│   Documents              │
│   Downloads              │
│   Pictures               │
│   Videos                 │
│                          │
│ Favorites                │
│   [Open Favorites]       │
│   ★ project              │
│   ★ README.md            │
│   ★ Documents            │
│   ... (scrollable)       │
│                          │
│ ──────────────────────── │
│ System                   │
│   Disks                  │
│   Network                │
└──────────────────────────┘
```

The Favorites list must be independently scrollable (`overflow-y: auto`).

Do not let a large number of favorites make the entire sidebar unusable.

---

### Favorite Data & Storage

Persist favorites in PostgreSQL table `favorites` via migration `src/server/database/migrations/0002_favorites.sql`.

A favorite record contains:

```sql
CREATE TABLE IF NOT EXISTS favorites (
    id          BIGSERIAL PRIMARY KEY,
    path        TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    file_type   TEXT NOT NULL DEFAULT '',
    favorited_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

`path` must be the canonical root-relative path (e.g. `projects/os-browser` or `README.md`).

Do not duplicate file contents. Do not store filesystem metadata that can become stale. The filesystem remains the source of truth for stat/preview.

Go Domain Model:

```go
type Favorite struct {
    ID          int64     `json:"id"`
    Path        string    `json:"path"`
    Name        string    `json:"name"`
    FileType    string    `json:"file_type"`
    FavoritedAt time.Time `json:"favorited_at"`
}
```

---

### Favorite API Endpoints

Add REST endpoints to `src/server/api/favorites.go` registered in `src/server/api/server.go`:

```text
GET    /api/favorites
POST   /api/favorites
DELETE /api/favorites
```

Endpoints behavior:
* `GET /api/favorites`: Returns JSON array of all favorites sorted by `favorited_at DESC`.
* `POST /api/favorites`: Accepts `{ "path": "string", "name": "string", "file_type": "string" }`. Validates path using `filesystem.PathResolver` to prevent out-of-root paths. Returns added favorite.
* `DELETE /api/favorites`: Accepts query parameter `?path=...` or `?id=...`. Removes favorite record.

Path Wire Format:
* All paths are converted via `wirePath` in `src/client/services/api.ts` (leading slash stripped, root is `""`).

---

### Favorite Toggle in File Listings

The **first column** in file listings (`src/client/components/FileList.tsx`) becomes the favorite star toggle indicator.

Example:

```text
★   Name              Type        Size       Modified
☆   Documents         Directory              ...
★   README.md         Markdown    4 KB       ...
☆   image.png         Image       20 KB      ...
```

Use:
* Empty star (`☆` or hollow star SVG/icon) for non-favorite
* Filled star (`★` or solid gold star SVG/icon) for favorite

Behavior:
* Clicking star toggles favorite state.
* Clicking star must call `e.stopPropagation()` so it does **not select or open the file**.
* Favorite state updates optimistically in `favoritesStore`.
* If API request fails, revert optimistic state and display error notification.

---

### Favorite Directories

Directories can be favorited exactly like files.

Opening a favorite directory navigates directly to that directory in `FilesView.tsx`.

If a favorite points to a file/directory that no longer exists on disk:
* Keep the favorite in the database.
* Display a "Missing" badge or greyed-out visual indicator in the UI.
* Do not silently delete the database record.

---

## 4. Feature: Global Search

Move search from the dedicated sidebar page to a **persistent input field in the top bar** (`src/client/components/NavigationBar.tsx`).

Search must be visible regardless of the currently selected sidebar section.

Top Bar Concept:

```text
[Back] [Forward] [Breadcrumbs..........] [Search..........] [Hidden] [List|Tree|Dir] [⚙] [Live]
```

---

### Search Behavior & Endpoints

Global search uses the existing Go backend search handlers in `src/server/api/filesystem.go`:
* `GET /api/filesystem/search?query=...&root=...&max_results=...&show_hidden=...` (Filename search)
* `GET /api/filesystem/text-search?query=...&root=...&max_results=...&show_hidden=...` (Grep text content search)

UI Control in `SearchBar.tsx`:

```text
[ Search...                    ] [Filename ▼]
```

Modes:
* Filename (default)
* Text / Content

---

### Search Scope & Results

Search is strictly bounded to the user's exposed filesystem root (`/home/$USER`).

Results update `searchStore` and navigate to the Search view in the main content area (`page = 'search'`).

Selecting a search result shows details in `DetailsPanel.tsx`. Double-clicking/pressing Enter opens or previews the file according to its type.

---

## 5. Markdown Viewer Bug Fix

### Bug Description & Root Cause Analysis

**Observed Bug**:
1. Double-click Markdown file to open preview.
2. Markdown opens in `Rendered` mode.
3. Click `Source` / `Raw`.
4. Click `Rendered` again.
5. Rendered view becomes empty.

**Root Cause in Codebase (`src/client/components/preview/MarkdownViewer.tsx`)**:
```tsx
// Current flawed code:
export default function MarkdownViewer(props: { content: string; truncated: boolean }) {
  const [mode, setMode] = createSignal<MdMode>('rendered');
  let renderedRef: HTMLDivElement | undefined;

  createEffect(() => {
    if (renderedRef) {
      renderedRef.innerHTML = renderMarkdown(props.content);
    }
  });

  return (
    <div class="markdown-viewer">
      ...
      <Show when={mode() === 'rendered'}>
        <div class="markdown-rendered" ref={renderedRef} />
      </Show>
    </div>
  );
}
```

1. When `mode()` toggles to `'source'`, `<Show when={mode() === 'rendered'}>` unmounts `<div ref={renderedRef} />`.
2. When `mode()` toggles back to `'rendered'`, SolidJS mounts a *new* `<div>` element and assigns it to `renderedRef`.
3. However, `createEffect` ONLY tracked `props.content`. Because `mode()` was NOT read inside `createEffect`, changing `mode()` does **NOT** re-run `createEffect`.
4. The newly mounted `<div>` remains empty (`innerHTML` is never set)!

---

### Grounded Fix

Modify `src/client/components/preview/MarkdownViewer.tsx` to derive HTML reactively or track `mode()` inside `createEffect`:

```tsx
import { createMemo, For, Show } from 'solid-js';
import { renderMarkdown } from '../../utils/markdown';

export type MdMode = 'raw' | 'rendered' | 'split';

export default function MarkdownViewer(props: { content: string; truncated: boolean }) {
  const [mode, setMode] = createSignal<MdMode>('rendered');
  const renderedHtml = createMemo(() => renderMarkdown(props.content));

  return (
    <div class="markdown-viewer" data-testid="markdown-viewer">
      <div class="preview-toolbar" role="group" aria-label="Markdown view mode">
        <button
          class={mode() === 'raw' ? 'preview-tool active' : 'preview-tool'}
          onClick={() => setMode('raw')}
          data-testid="markdown-raw"
        >
          Raw
        </button>
        <button
          class={mode() === 'rendered' ? 'preview-tool active' : 'preview-tool'}
          onClick={() => setMode('rendered')}
          data-testid="markdown-rendered"
        >
          Rendered
        </button>
        <button
          class={mode() === 'split' ? 'preview-tool active' : 'preview-tool'}
          onClick={() => setMode('split')}
          data-testid="markdown-split"
        >
          Split
        </button>
      </div>

      <Show when={mode() === 'raw'}>
        <pre class="markdown-source">{props.content}</pre>
      </Show>

      <Show when={mode() === 'rendered'}>
        <div class="markdown-rendered" innerHTML={renderedHtml()} />
      </Show>

      <Show when={mode() === 'split'}>
        <div class="markdown-split">
          <pre class="markdown-source">{props.content}</pre>
          <div class="markdown-rendered" innerHTML={renderedHtml()} />
        </div>
      </Show>

      <Show when={props.truncated}>
        <p class="truncation-note">File is large — showing the first portion only.</p>
      </Show>
    </div>
  );
}
```

Using SolidJS native `innerHTML={renderedHtml()}` binding guarantees that whenever the element mounts or content changes, the rendered HTML is immediately attached without lifecycle synchronization bugs.

---

### Split Mode Requirements

* Raw pane is on the **left** (`<pre class="markdown-source">`).
* Rendered pane is on the **right** (`<div class="markdown-rendered">`).
* Both panes use the same source prop data (`props.content`).

---

## 6. File Viewer Close Button

Update `src/client/components/FilePreview.tsx`.

Current layout: `[Filename] [Mode] [X]`
Target layout: `[X] [Filename] [Mode]`

The Close button must be repositioned to the **immediate left of the filename** inside `<div class="preview-header">`:

```tsx
<div class="preview-header">
  <button
    class="preview-close-btn"
    onClick={previewStore.close}
    aria-label="Close preview"
    data-testid="file-viewer-close"
  >
    ×
  </button>
  <strong class="preview-filename">{path() ? basename(path()!) : ''}</strong>
  <span class="preview-mode">{previewStore.state.mode}</span>
</div>
```

---

## 7. Sidebar Redesign — Section 1: Recents / Default Locations

Redesign `src/client/components/Sidebar.tsx` into **three flex sections**.

### Section 1: Recents & Default Locations

Contains:
1. **Recent Files**: Recent files list / link.
2. **Default System Locations**:
   - Home (`~`)
   - Documents (`~/Documents`)
   - Downloads (`~/Downloads`)
   - Pictures (`~/Pictures`)
   - Videos (`~/Videos`)

Locations are resolved against the current user's home directory. If a location directory does not exist on disk, display it as disabled/greyed out or hide it cleanly. Do not attempt to create missing directories.

---

## 8. Sidebar Redesign — Section 2: Favorites

The middle section of the sidebar displays Favorites:

```text
Favorites
  [Open Favorites]
  ★ project
  ★ README.md
  ★ Documents
```

Features:
* Top button `[Open Favorites]` navigates main content region to `FavoritesView.tsx` (`page = 'favorites'`).
* Scrollable container (`overflow-y: auto; flex: 1; min-height: 0;`).
* Lists favorited items with solid star icons.
* Clicking a favorite item navigates to directory or opens file preview.

---

## 9. Sidebar Redesign — Section 3: System

The bottom section of the sidebar contains system views:

```text
Disks
Network
```

Layout requirement: Flex column layout (`display: flex; flex-direction: column; height: 100%;`). Section 3 is anchored to the bottom.

---

## 10. Hidden Files Toggle

Add a **Hidden** toggle button to the top navigation bar (`src/client/components/NavigationBar.tsx`).

### Placement in Top Bar

Positioned immediately **before** the View Selector (`List`, `Tree`, `Directory`):

```text
[Back] [Forward] [Breadcrumbs...] [Search...] [Hidden] [List] [Tree] [Directory] [⚙] [Live]
```

### Behavior & Semantics

Linux hidden files are files/directories whose basename begins with `.`:
* `.git`, `.gitignore`, `.config`, `.bashrc`

When Hidden is OFF (default):
* Hidden files/directories are omitted from directory listings and searches.

When Hidden is ON:
* Hidden files/directories appear normally.

### Backend & Frontend Support

1. **Go Backend**: Update `ListOptions` in `src/server/filesystem/filesystem.go` and handlers in `src/server/api/filesystem.go` to accept query param `show_hidden=true|false`.
2. **Frontend Store**: Add `showHidden: boolean` to `settingsStore` (`src/client/stores/settings.ts`) and propagate to API requests (`fsList`, `fsSearch`, `fsTextSearch`).
3. Git detection must remain functional regardless of whether `.git` is hidden.

---

## 11. Settings View

Add a Settings button (`⚙`) to `NavigationBar.tsx` positioned **after ViewSelector**.

Clicking the gear navigates main region to `SettingsView.tsx` (`page = 'settings'`).

### Tabbed Architecture (`src/client/views/SettingsView.tsx`)

Tabs:
1. **View Settings**:
   - Show hidden files by default (`toggle`)
   - Default directory view mode (`list` / `tree` / `directory`)
2. **Search Settings**:
   - Default search mode (`filename` / `text`)
   - Maximum search results (`50`, `100`, `250`, `500`)

Extensible layout allows adding future setting tabs without structural changes.

---

## 12. Settings Persistence

Settings are application state persisted in PostgreSQL table `user_settings`.

Backend endpoints in `src/server/api/settings.go` (`GET /api/settings`, `PUT /api/settings`) handle reading and merging settings.

The frontend loads settings during initialization (`settingsStore.load()`) and applies defaults if empty.

---

## 13. Top Content Bar Layout

Exact component layout order for `src/client/components/NavigationBar.tsx`:

```text
1. Back Button           (data-testid="nav-back")
2. Forward Button        (data-testid="nav-forward")
3. Breadcrumbs           (<Breadcrumbs />)
4. Global Search         (<SearchBar /> with data-testid="global-search")
5. Hidden Toggle         (button with data-testid="hidden-toggle")
6. ViewSelector          (List / Tree / Directory buttons)
7. Settings Button       (⚙ button with data-testid="settings-button")
8. ConnectionIndicator   (Live indicator with data-testid="live-indicator")
```

Visual Layout:

```text
┌─────────────────────────────────────────────────────────────────────────────┐
│ ←  →  /home/user/projects     [ Search... ]  Hidden  List Tree Dir  ⚙  Live │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 14. Live Control

Preserve the existing WebSocket live event connection indicator in `src/client/components/ConnectionIndicator.tsx`. Positioned as the rightmost item in `NavigationBar.tsx`.

---

## 15. Responsive Top Bar

Use flexible CSS flexbox layout (`flex: 1` for breadcrumbs, fixed widths for buttons/toggles, min/max width for search input) to prevent clipping on Ubuntu desktop screen resolutions.

---

## 16. API Changes & Wire Protocol

Summary of REST Endpoints in Go Backend:

| Method | Endpoint | Query / Body | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/favorites` | None | List all saved favorites |
| `POST` | `/api/favorites` | `{ path, name, file_type }` | Add new favorite item |
| `DELETE` | `/api/favorites` | `?path=...` | Remove favorite item |
| `GET` | `/api/filesystem/list` | `?path=...&show_hidden=...` | List directory contents |
| `GET` | `/api/filesystem/search` | `?query=...&root=...&show_hidden=...` | Global filename search |
| `GET` | `/api/filesystem/text-search` | `?query=...&root=...&show_hidden=...` | Global text grep search |
| `GET` | `/api/settings` | None | Fetch all user settings |
| `PUT` | `/api/settings` | `{ "key": value }` | Update user settings |

---

## 17. Backend Abstractions & Database Store Extension

Extend `database.Store` interface in `src/server/database/database.go`:

```go
type Store interface {
    Ping(ctx context.Context) error
    AddRecent(ctx context.Context, path, fileType string) error
    ListRecent(ctx context.Context, limit int) ([]RecentFile, error)
    PruneRecent(ctx context.Context, limit int) error

    // Favorites Extensions
    AddFavorite(ctx context.Context, path, name, fileType string) (*Favorite, error)
    RemoveFavorite(ctx context.Context, path string) error
    ListFavorites(ctx context.Context) ([]Favorite, error)
    IsFavorite(ctx context.Context, path string) (bool, error)

    // Settings
    SetSetting(ctx context.Context, key string, value any) error
    GetSetting(ctx context.Context, key string) (json.RawMessage, bool, error)
    ListSettings(ctx context.Context) (map[string]json.RawMessage, error)

    Close()
}
```

Implement methods on `PostgresStore` in `src/server/database/database.go`.

---

## 18. Database Migration (0002_favorites.sql)

Create file `src/server/database/migrations/0002_favorites.sql`:

```sql
CREATE TABLE IF NOT EXISTS favorites (
    id          BIGSERIAL PRIMARY KEY,
    path        TEXT NOT NULL,
    name        TEXT NOT NULL,
    file_type   TEXT NOT NULL DEFAULT '',
    favorited_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT favorites_path_unique UNIQUE (path)
);
```

Because `database.go` embeds `migrations/*.sql`, this migration executes automatically when `Connect()` is called on application boot.

---

## 19. Favorite State Performance

Avoid individual database queries per file listing item.

The frontend loads all favorites once during initialization into a `Set` in `favoritesStore` (`src/client/stores/favorites.ts`). Determining `isFavorite(path)` in `FileList.tsx` executes in $O(1)$ time.

---

## 20. Recent + Favorites Interaction

* Opening a favorite file adds/updates a record in `RecentFiles`.
* Deleting a favorite does NOT delete it from `RecentFiles`.
* Adding a file to Recent Files does NOT favorite it.

---

## 21. Missing Favorites

If a favorite item's path no longer exists on disk, `fsStat` returns not found. The UI renders the favorite item with a "Missing" visual state tag in sidebar and favorites view. Clicking it surfaces a clear error. The database record is preserved.

---

## 22. Playwright Test Suite — REQUIRED

A **Playwright end-to-end testing suite is mandatory**.

Install `@playwright/test` devDependency in `package.json` and create configuration `playwright.config.ts`.

All E2E tests must execute against a running server environment.

---

## 23. Playwright Setup & Configuration

Add script to `package.json`:

```json
"scripts": {
  "test:e2e": "playwright test"
}
```

Target browser: Chromium.

---

## 24. Playwright Test Isolation & Fixture Strategy

Create safe test root directory under `/tmp/os-browser-e2e/` during test suite setup.

Backend accepts `FILESYSTEM_ROOT` environment variable override:

```text
/tmp/os-browser-e2e/
├── Documents/
├── Downloads/
├── Pictures/
├── Videos/
├── projects/
│   └── example/
│       ├── README.md
│       └── src/
├── notes.txt
├── image.png
├── document.pdf
├── .hidden-file
└── .hidden-directory/
```

Tests must NEVER perform destructive actions or depend on real home directory files.

---

## 25. Required Playwright Tests — Core & Favorites

Write E2E test files in `tests/e2e/`:

1. `startup.spec.ts`: Verify page title, header, sidebar, topbar render cleanly.
2. `favorites.spec.ts`:
   - Click star column on file -> turns gold.
   - Favorite appears in sidebar favorites list.
   - Reload browser -> favorite remains active (persisted in Postgres).
   - Click sidebar favorite -> navigates to file/directory.
   - Remove favorite -> star turns hollow.
   - Open Favorites button -> shows favorites view.

---

## 26. Global Search Tests

`search.spec.ts`:
- Search input is visible in top bar.
- Type filename query -> results display in main content area.
- Select result -> details panel updates.
- Double-click result -> opens file/directory.
- Toggle to text search mode -> content grep search works.

---

## 27. Hidden Files Tests

`hidden_files.spec.ts`:
- Default state (Hidden OFF): `.hidden-file` and `.hidden-directory` are NOT visible in FileList.
- Click `Hidden` toggle -> `.hidden-file` and `.hidden-directory` appear.
- Toggle affects List, Tree, and Directory view modes.

---

## 28. Markdown Tests

`markdown.spec.ts`:
- Double-click `README.md` -> opens Markdown preview.
- Default view is Rendered (heading formatted as HTML `<h2>`).
- Click `Raw` -> source markdown text displays.
- Click `Rendered` again -> **Rendered view displays heading correctly (verifies bug fix)**.
- Click `Split` -> Left pane displays raw markdown, Right pane displays rendered HTML.
- Repeated mode switching does not cause blank render or console errors.

---

## 29. File Viewer Tests

`viewer.spec.ts`:
- Open `.txt`, `.md`, `.pdf`, `.png` files.
- Verify Close button (`×`) appears to the **left** of filename in preview header.
- Click Close button -> returns to previous view.

---

## 30. Settings Tests

`settings.spec.ts`:
- Click gear icon (`⚙`) in top bar -> Settings view opens.
- Switch tabs (View, Search).
- Toggle "Show hidden files by default" -> save settings -> reload page -> hidden toggle defaults to ON.

---

## 31. Top Bar Tests

`topbar.spec.ts`:
- Verify exact element ordering in top bar.

---

## 32. Test Selectors (`data-testid`)

Add stable test IDs to key components:

```text
data-testid="sidebar"
data-testid="recent-section"
data-testid="favorites-section"
data-testid="favorites-open"
data-testid="system-section"

data-testid="nav-back"
data-testid="nav-forward"
data-testid="global-search"
data-testid="hidden-toggle"
data-testid="view-list"
data-testid="view-tree"
data-testid="view-directory"
data-testid="settings-button"
data-testid="live-indicator"

data-testid="file-viewer"
data-testid="file-viewer-close"
data-testid="markdown-raw"
data-testid="markdown-rendered"
data-testid="markdown-split"
```

---

## 33. Avoid Flaky Playwright Tests

- Use Playwright locators with implicit auto-waiting (`await page.getByTestId('...').click()`, `await expect(...).toBeVisible()`).
- Avoid explicit fixed sleep timers (`setTimeout`, `sleep`).

---

## 34. Playwright Configuration (`playwright.config.ts`)

```typescript
import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './tests/e2e',
  fullyParallel: false,
  retries: 0,
  use: {
    baseURL: 'http://127.0.0.1:25002',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
});
```

---

## 35. Backend Test Environment (`FILESYSTEM_ROOT`)

Update `src/server/filesystem/linux.go` and `src/server/config/config.go` to support overriding root path via `FILESYSTEM_ROOT` environment variable when running in test mode.

---

## 36. Regression Tests

Ensure existing Go tests (`go test ./...`) and frontend build checks (`npm run build`) pass cleanly.

---

## 37. Frontend Architecture Requirements

Maintain clean component separation:

```text
src/client/
├── components/
│   ├── NavigationBar.tsx       ## Updated Top Bar with Search, Hidden, Settings
│   ├── Sidebar.tsx             ## Updated 3-section flex sidebar
│   ├── FileList.tsx            ## Updated with Favorite star column
│   ├── SearchBar.tsx           ## Global search input control
│   ├── FilePreview.tsx         ## Updated with left-aligned close button
│   └── preview/
│       └── MarkdownViewer.tsx  ## Fixed reactive Markdown viewer
├── views/
│   ├── FilesView.tsx
│   ├── FavoritesView.tsx       ## NEW view for favorites collection
│   ├── SettingsView.tsx        ## NEW view for settings page
│   ├── SearchView.tsx
│   ├── RecentFilesView.tsx
│   ├── DisksView.tsx
│   └── NetworkView.tsx
└── stores/
    ├── favorites.ts            ## NEW store for favorites state
    ├── settings.ts             ## Updated store for user settings
    ├── filesystem.ts           ## Updated for hidden file visibility
    └── view.ts                 ## Updated page routing state
```

---

## 38. State Management (SolidJS Stores)

Centralized reactive stores under `src/client/stores/`:
* `favoritesStore`: Holds array and set of favorited paths.
* `settingsStore`: Holds active settings (hidden files toggle, default view mode, search defaults).
* `viewStore`: Controls current active page (`filesystem`, `disks`, `network`, `recent`, `search`, `favorites`, `settings`).

---

## 39. Markdown Rendering Requirement

In `src/client/components/preview/MarkdownViewer.tsx`, rendered HTML is computed via `createMemo(() => renderMarkdown(props.content))` and bound using `innerHTML={renderedHtml()}`.

---

## 40. Minimal CSS

Continue using plain CSS in `src/client/index.css`. Use flexbox column layout for sidebar and flexbox row layout for top bar.

---

## 41. Accessibility

All interactive buttons must include descriptive `aria-label` and `title` attributes.

---

## 42. Error Handling

Optimistic updates for favorites revert on API errors with an error message in UI.

---

## 43. Performance

Favorites are fetched once on boot into a lookup Set, enabling $O(1)$ favorite check per file row during directory rendering.

---

## 44. Concrete Implementation File Matrix

| File Path | Status | Description of Modifications |
| :--- | :---: | :--- |
| `src/server/database/migrations/0002_favorites.sql` | **[NEW]** | SQL migration creating `favorites` table with unique constraint on path. |
| `src/server/database/database.go` | **[MODIFY]** | Extend `database.Store` interface & `PostgresStore` with favorite methods. |
| `src/server/api/favorites.go` | **[NEW]** | Handlers for `GET`, `POST`, `DELETE` `/api/favorites`. |
| `src/server/api/server.go` | **[MODIFY]** | Register `/api/favorites` routes on `http.ServeMux`. |
| `src/server/filesystem/filesystem.go` | **[MODIFY]** | Add `ShowHidden` field to `ListOptions`. |
| `src/server/filesystem/linux.go` | **[MODIFY]** | Filter hidden files in directory listing when `ShowHidden` is false. |
| `src/server/api/filesystem.go` | **[MODIFY]** | Parse `show_hidden` query param in list and search handlers. |
| `src/client/types/index.ts` | **[MODIFY]** | Add `Favorite` type; extend `ActivePage` type with `'favorites'` and `'settings'`. |
| `src/client/services/api.ts` | **[MODIFY]** | Add `favoritesList`, `favoritesAdd`, `favoritesDelete` methods. |
| `src/client/stores/favorites.ts` | **[NEW]** | SolidJS store managing favorites list and path set. |
| `src/client/stores/settings.ts` | **[MODIFY]** | SolidJS store managing user settings and hidden file toggle. |
| `src/client/stores/view.ts` | **[MODIFY]** | Update active page routing to support `'favorites'` and `'settings'`. |
| `src/client/components/Sidebar.tsx` | **[MODIFY]** | Redesign into 3 flex sections (Recents/Locations, Favorites, System). |
| `src/client/components/NavigationBar.tsx` | **[MODIFY]** | Reorder top bar: Back, Forward, Breadcrumbs, Search, Hidden, ViewSelector, Settings, Live. |
| `src/client/components/FileList.tsx` | **[MODIFY]** | Add Favorite star toggle as column 1. |
| `src/client/components/FilePreview.tsx` | **[MODIFY]** | Reposition Close button (`×`) to the left of filename. |
| `src/client/components/preview/MarkdownViewer.tsx` | **[MODIFY]** | Fix reactive bug using `innerHTML={renderedHtml()}`; update mode buttons (Raw, Rendered, Split). |
| `src/client/views/FavoritesView.tsx` | **[NEW]** | Main content view for Favorites collection. |
| `src/client/views/SettingsView.tsx` | **[NEW]** | Tabbed Settings view (View, Search). |
| `src/client/App.tsx` | **[MODIFY]** | Route `'favorites'` and `'settings'` pages in main region switch. |
| `package.json` | **[MODIFY]** | Add `@playwright/test` devDependency and `"test:e2e"` script. |
| `playwright.config.ts` | **[NEW]** | Playwright test configuration file. |
| `tests/e2e/*.spec.ts` | **[NEW]** | End-to-end Playwright test suite. |

---

## 45. Definition of Done

* [x] Spec rated and audited against existing codebase architecture.
* [ ] Migration `0002_favorites.sql` added to `src/server/database/migrations/`.
* [ ] Go backend favorites API implemented and tested.
* [ ] Hidden files query filtering supported on backend list and search endpoints.
* [ ] SolidJS favorites store and settings store active.
* [ ] Star column added to `FileList.tsx` (column 1) with optimistic updates and event propagation stopped.
* [ ] Sidebar redesigned into 3 flex sections with independent scrollable Favorites container.
* [ ] Top bar reordered to: `Back | Forward | Breadcrumbs | Search | Hidden | List | Tree | Directory | Settings | Live`.
* [ ] Markdown viewer bug fixed; switching `Raw` -> `Rendered` displays content cleanly; Split view renders raw left and rendered right.
* [ ] File viewer close button repositioned to the immediate left of filename.
* [ ] Settings page implemented with tabbed architecture and persisted via PostgreSQL.
* [ ] Playwright E2E test suite implemented and passing against isolated test root.
* [ ] Go unit tests (`go test ./...`) and TypeScript build (`npm run build`) passing cleanly without errors.

---

## 46. Final Agent Instruction

Treat this specification as the single source of truth for Feature Extension 1. Do not rewrite existing working subsystems. Follow the exact implementation matrix in Section 44 and verify all requirements against the Definition of Done in Section 45.
"""

target_file = "/home/user/src/gh/wtasg/os-browser/plans/2/plan.md"
with open(target_file, "w", encoding="utf-8") as f:
    f.write(plan_content.strip() + "\n")

print(f"Successfully wrote {len(plan_content)} bytes to {target_file}")
