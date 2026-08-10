# os-browser

Build a Linux/Ubuntu desktop-style web application called **`os-browser`**.

The application is a **read-only browser for the current user's filesystem**, exposed through a Go backend and SolidJS frontend.

The implementation should prioritize:

* Correctness
* Simple UI
* Clean abstractions
* Read-only safety
* Linux-first functionality
* Extensibility
* Minimal CSS
* Small, understandable components

Do not over-engineer the UI or introduce unnecessary frameworks.

---

## 1. Technology Stack

### Backend

* Go
* REST API
* WebSocket
* PostgreSQL
* `.env` configuration
* Linux-specific filesystem/network implementations
* Interface/struct-based abstractions

Server port:

```text
25001
```

### Frontend

* SolidJS
* TypeScript
* Vite
* REST client
* WebSocket client

Frontend development server:

```text
25002
```

The frontend is an independent application and communicates with the backend over HTTP/WebSocket.

### Database

PostgreSQL is already running.

Do **not** create the PostgreSQL database or user.

Use:

```text
Host: localhost
Port: 5432
Database: os_browser
Username: osbrowser1user
Password: osbrowser1password
```

Put database configuration in `.env`.

Do not hard-code credentials.

Example:

```env
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_NAME=os_browser
DATABASE_USER=osbrowser1user
DATABASE_PASSWORD=osbrowser1password

SERVER_HOST=127.0.0.1
SERVER_PORT=25001

CLIENT_HOST=127.0.0.1
CLIENT_PORT=25002
```

Provide `.env.example`.

Do not commit `.env`.

---

## 2. Repository Structure

The project root is:

```text
os-browser/
```

Application source code must live under:

```text
src/
├── client/
└── server/
```

Other supporting files may live at the project root.

Recommended structure:

```text
os-browser/
├── src/
│   ├── client/
│   │   ├── components/
│   │   ├── views/
│   │   ├── services/
│   │   ├── stores/
│   │   ├── types/
│   │   ├── utils/
│   │   ├── App.tsx
│   │   ├── main.tsx
│   │   └── ...
│   │
│   └── server/
│       ├── cmd/
│       │   └── server/
│       ├── api/
│       ├── filesystem/
│       ├── network/
│       ├── git/
│       ├── database/
│       ├── websocket/
│       ├── config/
│       ├── models/
│       └── ...
│
├── migrations/
├── scripts/
├── .env.example
├── .gitignore
├── README.md
├── go.mod
├── package.json
├── tsconfig.json
├── vite.config.ts
└── ...
```

Do not blindly follow this exact tree if a simpler structure is better. The important requirement is separation of concerns and keeping all application code under `src/client` and `src/server`.

---

## 3. Core Safety Requirement

`os-browser` is **READ ONLY**.

The server must never modify the user's filesystem.

The application must NOT provide:

* Delete
* Rename
* Move
* Copy
* Upload
* Create file
* Create directory
* Write file
* Edit file
* chmod
* chown
* Mount
* Unmount
* Execute arbitrary files
* Execute arbitrary shell commands

Do not expose APIs that could indirectly perform these operations.

The server should only perform filesystem operations necessary for:

* Listing
* Stat'ing
* Reading
* Searching
* Detecting Git repositories
* Detecting filesystem/disk information
* Watching for changes

If a library provides write-capable functionality, do not expose it through the application.

The backend must run with the normal permissions of the current Linux user.

Do not use `sudo`.

Do not attempt privilege escalation.

---

## 4. Filesystem Security Boundary

The only exposed filesystem root is:

```text
/home/$USER
```

Determine the current user/home directory from the running process rather than hard-coding a username.

For example:

```go
os.UserHomeDir()
```

The effective filesystem root should be represented by an abstraction such as:

```go
type Filesystem interface {
    Root() string
    List(...)
    Stat(...)
    Read(...)
    Search(...)
}
```

All paths coming from the frontend must be validated.

The backend must prevent path traversal such as:

```text
../../../etc/passwd
```

and equivalent encoded/normalized variants.

Symlinks require special care.

A path inside `/home/$USER` must not allow the browser to escape the filesystem boundary through a symlink pointing outside the home directory.

Resolve and validate paths before accessing them.

The frontend should never be trusted for path security.

The server is the security boundary.

---

## 5. Filesystem Capabilities

The server should expose filesystem information available to the current Linux process.

The main filesystem browser is restricted to:

```text
/home/$USER
```

The application should also be able to discover general disk/filesystem information from the operating system.

Do not expose arbitrary filesystem browsing outside the home directory.

---

## 6. Disk Information

Create a Linux-specific disk information implementation behind an abstraction.

For example:

```go
type DiskProvider interface {
    ListDisks(ctx context.Context) ([]Disk, error)
}
```

Use structs for data:

```go
type Disk struct {
    Device       string
    MountPoint   string
    Filesystem   string
    TotalBytes   uint64
    UsedBytes    uint64
    AvailableBytes uint64
    UsagePercent float64
    ReadOnly     bool
    Removable    bool
}
```

Additional fields may be added where practical.

Display general disk information such as:

* Device
* Mount point
* Filesystem
* Total capacity
* Used capacity
* Available capacity
* Usage
* Read-only state
* Removable state where available

Do not make disk information unnecessarily hardware-specific.

---

## 7. Filesystem Browser

The primary UI is a traditional desktop/file-manager-style filesystem browser.

Users can browse:

```text
/home/$USER
```

Directories can be opened using:

* Double click
* Enter key

Single click selects an item.

Selecting a file or directory opens a **details sidebar inside the main content area**.

The details sidebar should display appropriate information.

For files:

* Name
* Path
* Type
* Size
* Modified time
* Created time if available
* Git status if applicable

For directories:

* Name
* Path
* Number of visible/direct children if available
* Modified time if available
* Git status if applicable

Do not perform expensive recursive calculations simply to populate details.

---

## 8. Views

The application must support three global views:

1. List view
2. Tree view
3. Directory/grid/button view

The selected view is global.

The same view mode is used whenever appropriate for filesystem/network/directory listings.

Do not implement per-directory view preferences in the MVP.

Example:

```text
List:

Name          Type       Size       Modified
Documents     Directory             ...
file.txt      Text       12 KB      ...

Tree:

Home
├── Documents
│   ├── notes.md
│   └── report.pdf
└── Pictures
    └── image.png

Directory:

┌──────────┐ ┌──────────┐ ┌──────────┐
│ Documents│ │ Pictures │ │ file.txt │
└──────────┘ └──────────┘ └──────────┘
```

Keep the visual implementation extremely simple.

Do not build a highly stylized file manager.

---

## 9. Navigation

Implement:

* Breadcrumb navigation
* Back
* Forward
* Directory opening
* File opening
* Basic keyboard navigation
* Enter to open
* Double click to open
* Selection

Keyboard behavior should remain simple.

Do not attempt to reproduce every keyboard shortcut from Nautilus, Windows Explorer, Finder, etc.

---

## 10. Sorting

Sorting is performed on the frontend.

Supported sorting should include at least:

* Name
* Size
* Type
* Modified time

Allow ascending/descending order.

The backend normally returns the complete directory listing.

The frontend sorts the returned data.

---

## 11. Large Directories

Normal directories can be returned completely.

For directories with approximately 100+ entries, use:

* Server-side pagination
* Lazy loading

Do not load an enormous directory into the browser at once.

The API should support pagination parameters such as:

```text
?page=1&page_size=100
```

or preferably a cursor-based mechanism if it makes the implementation cleaner.

The API response should indicate:

```json
{
  "items": [],
  "next_cursor": "...",
  "has_more": true
}
```

Frontend sorting should apply to normal complete datasets.

For streamed/paginated datasets where complete ordering is not available, do not pretend that frontend sorting represents the entire directory.

---

## 12. File Search

Implement two distinct search capabilities.

### Filename/path search

A `find`-like search.

Example:

```text
Search:
report
```

Search within the exposed home filesystem.

Results should contain:

* Path
* Name
* Type
* Size
* Modified time

### Text search

A `grep`-like search.

Initially support:

* txt
* md
* source/text content where explicitly supported

Do not recursively read arbitrary binary files.

Text search should:

* Be bounded
* Respect the filesystem root
* Avoid following unsafe symlinks
* Handle unreadable files gracefully
* Avoid crashing on invalid encodings
* Provide useful errors

Example:

```text
Search text:
TODO
```

Result:

```text
/home/user/project/src/main.go:42
/home/user/project/README.md:18
```

---

## 13. Recent Files

Recent files are **application-level recent files**.

A file becomes recent when the user successfully opens it through `os-browser`.

Do not attempt to infer recent files from the Linux desktop environment.

Store recent-file information in PostgreSQL.

Suggested information:

```text
path
opened_at
file_type
```

Limit the number of recent entries to a sensible configurable amount.

Repeatedly opening a file should update its recent timestamp rather than creating unlimited duplicate entries.

---

## 14. File Preview

The MVP supports only:

* `.txt`
* `.md`
* `.pdf`
* `.png`
* `.jpg`
* `.jpeg`
* `.svg`

Do not add support for additional file formats unless the implementation naturally requires it.

### Text

Display text directly in the application.

### Markdown

Provide:

* Source mode
* Rendered mode
* Split mode

Example:

```text
┌──────────────────────┬──────────────────────┐
│ Markdown source      │ Rendered markdown    │
│                      │                      │
│ ## Hello              │ Hello                │
│                      │                      │
└──────────────────────┴──────────────────────┘
```

### PDF

Prefer the browser's native PDF viewer.

Do not implement a custom PDF rendering engine for the MVP.

### Images

Display images directly.

SVG should be treated carefully and should not allow arbitrary active content to compromise the application.

---

## 15. Git Detection

The application should detect whether a directory is Git-backed.

The UI needs a simple Git indicator/badge.

Example:

```text
my-project   [git]
```

Also display whether the current branch is:

```text
clean
```

or:

```text
changes
```

For example:

```text
my-project  [git] [main • clean]
```

or:

```text
my-project  [git] [main • changes]
```

Do not implement Git operations.

Do not expose:

* commit
* checkout
* reset
* pull
* push
* branch creation
* merge

The implementation should use a Git abstraction:

```go
type GitProvider interface {
    RepositoryInfo(ctx context.Context, path string) (*GitInfo, error)
}
```

Linux implementation can inspect the filesystem and invoke/read Git information as appropriate.

Do not expose arbitrary command execution through the API.

---

## 16. Network Information

The Network section should provide Linux network information.

However, define a platform-independent interface first.

For example:

```go
type NetworkProvider interface {
    Interfaces(ctx context.Context) ([]NetworkInterface, error)
    Connections(ctx context.Context) ([]NetworkConnection, error)
    Bluetooth(ctx context.Context) ([]BluetoothDevice, error)
    USB(ctx context.Context) ([]USBDevice, error)
}
```

Linux implementation should provide whatever information is reasonably available without elevated privileges.

Include, where available:

### LAN / interfaces

* Interface name
* MAC address
* IPv4
* IPv6
* State
* Link information

### Wi-Fi

* Interface
* SSID
* Connection state
* Signal strength where available

### Bluetooth

* Adapter
* Connected devices where available

### USB

* Connected devices where discoverable without elevated privileges

Do not require every field to be available.

Represent unavailable information as null/empty rather than inventing values.

---

## 17. Sidebar

The application has a left navigation sidebar.

It should contain sections such as:

```text
Disks
Recent Files
Network
```

The exact navigation can be expanded later.

The sidebar has an expand/collapse button positioned at the **top-right inside the sidebar**.

Expanded:

```text
┌──────────────────────┐
│ os-browser        <  │
│                      │
│ Disks                │
│ Recent Files         │
│ Network              │
│                      │
└──────────────────────┘
```

Collapsed:

```text
┌────┐
│  > │
│ 💾 │
│ 🕘 │
│ 🌐 │
└────┘
```

Do not spend significant effort on sidebar styling.

---

## 18. Main Content Layout

The main application should have three logical regions:

```text
┌───────────────┬──────────────────────────┬───────────────────┐
│               │                          │                   │
│ Navigation    │ Main content             │ Details           │
│ sidebar       │                          │ sidebar           │
│               │                          │                   │
│               │                          │                   │
└───────────────┴──────────────────────────┴───────────────────┘
```

The details sidebar is inside the content area and appears when an item is selected.

It can be closed/dismissed.

Do not make it a separate browser-level sidebar.

---

## 19. Disks Page

Selecting **Disks** should show the disks/filesystems discovered by the server.

The UI should present useful general disk information.

Selecting a filesystem that is accessible through the home directory should allow appropriate navigation.

Do not allow the user to use the disk page as a way to bypass the `/home/$USER` filesystem boundary.

---

## 20. Network Page

Selecting **Network** displays:

* Network interfaces
* Wi-Fi
* Ethernet/LAN
* IP addresses
* Bluetooth
* USB
* Other useful Linux network/device information

Use the same global view system:

* List
* Tree
* Directory/card-style view

The data model should remain structured rather than forcing everything into filesystem-specific components.

---

## 21. REST API

Use REST for filesystem queries and application operations.

Suggested endpoints:

```text
GET /api/health

GET /api/filesystem/root
GET /api/filesystem/list
GET /api/filesystem/stat
GET /api/filesystem/read
GET /api/filesystem/search
GET /api/filesystem/text-search

GET /api/disks
GET /api/network/interfaces
GET /api/network/connections
GET /api/network/bluetooth
GET /api/network/usb

GET /api/git/info

GET /api/recent
POST /api/recent

GET /api/settings
PUT /api/settings
```

Adjust endpoint naming if a cleaner REST design is appropriate.

Important:

There must be **no destructive filesystem endpoint**.

Do not implement:

```text
DELETE /api/files/*
PUT /api/files/*
POST /api/files/create
POST /api/files/move
POST /api/files/copy
```

or equivalent functionality.

---

## 22. WebSocket

Use WebSocket for live events.

Suggested endpoint:

```text
/ws
```

Possible events:

```json
{
  "type": "filesystem.changed",
  "path": "/home/user/project"
}
```

Other event types can include:

```text
disk.changed
network.changed
usb.changed
bluetooth.changed
```

The initial implementation does not need perfect real-time coverage.

Build the event architecture so filesystem/network watchers can be added without redesigning the API.

---

## 23. Backend Architecture

Use interfaces for high-level capabilities.

Do NOT put all logic into one large Go server file.

Prefer:

```text
filesystem/
    filesystem.go
    linux.go
    path.go
    search.go
    watcher.go

network/
    network.go
    linux.go

disk/
    disk.go
    linux.go

git/
    git.go
    git_linux.go

database/
    database.go
    recent.go
    settings.go
```

Example:

```go
type Filesystem interface {
    Root() string
    List(ctx context.Context, path string, options ListOptions) (DirectoryListing, error)
    Stat(ctx context.Context, path string) (FileInfo, error)
    Read(ctx context.Context, path string) (io.ReadCloser, error)
    Search(ctx context.Context, options SearchOptions) ([]SearchResult, error)
}
```

Then:

```go
type LinuxFilesystem struct {
    root string
}
```

The HTTP handlers should depend on interfaces rather than Linux implementation details.

For example:

```go
type Server struct {
    filesystem filesystem.Filesystem
    disks      disk.Provider
    network    network.Provider
    git        git.Provider
    database   database.Store
}
```

This is a core architectural requirement.

The implementation behind each interface must be replaceable.

---

## 24. Platform Architecture

Linux is the only supported platform for the MVP.

Nevertheless, separate platform-neutral interfaces from Linux implementations.

Example:

```text
network/
    provider.go
    linux_provider.go

disk/
    provider.go
    linux_provider.go
```

This makes future macOS/Windows implementations possible without redesigning the API.

Do not implement fake cross-platform support.

---

## 25. Database

PostgreSQL stores only **application working information**.

Never duplicate OS filesystem contents into PostgreSQL.

Do not store:

* File contents
* Directory contents
* File copies
* PDF contents
* Image data

Database can store:

* User settings
* UI settings
* Recent files
* Application configuration
* Interaction history if useful
* Other application state

Suggested tables:

```text
user_settings
recent_files
```

Additional tables should only be introduced if actually required.

Do not introduce an application authentication/users table for the MVP.

---

## 26. Frontend Architecture

Use SolidJS components and stores.

Suggested separation:

```text
components/
    Sidebar
    Breadcrumbs
    FileList
    FileTree
    DirectoryView
    DetailsPanel
    FilePreview
    SortControls
    SearchBar

views/
    DisksView
    FilesView
    RecentFilesView
    NetworkView

services/
    api.ts
    websocket.ts

stores/
    navigation.ts
    filesystem.ts
    settings.ts
    recent.ts
```

Do not put REST calls directly throughout UI components.

Create a small API/service layer.

---

## 27. Frontend State

Maintain application state for:

```text
current location
navigation history
selected item
view mode
sort field
sort direction
sidebar expanded/collapsed
details panel open/closed
search state
file preview state
recent files
network state
disk state
```

Use SolidJS primitives/stores appropriately.

Do not introduce Redux or another large state-management library unless there is a compelling reason.

---

## 28. Server/Client Separation

The frontend on:

```text
25002
```

must communicate with:

```text
25001
```

through HTTP/WebSocket.

Configure CORS on the Go server for the frontend origin.

Example development origin:

```text
http://localhost:25002
```

Do not rely on Vite's proxy as the only mechanism.

The client should have configurable API/WebSocket base URLs.

---

## 29. HTTPS

HTTPS is not required for the local development MVP.

Do not create unnecessary TLS complexity.

The application should be structured so HTTPS can later be provided by:

* reverse proxy
* deployment environment
* TLS configuration

Do not generate self-signed certificates unless explicitly required.

---

## 30. Error Handling

Backend errors must be structured JSON.

Example:

```json
{
  "error": {
    "code": "permission_denied",
    "message": "Permission denied",
    "path": "/home/user/example"
  }
}
```

The frontend should display useful errors without exposing internal stack traces.

Expected filesystem problems include:

* Permission denied
* File disappeared during listing
* Broken symlink
* Invalid path
* Directory inaccessible
* File too large
* Unsupported file type
* Search error

These should not crash the application.

---

## 31. Streaming

Normal directory listings should return complete data.

Large datasets may use pagination/lazy loading.

Streaming should be used only where appropriate, such as:

* Large text files
* Search results
* Large directory datasets
* WebSocket event streams

When data is streamed or paginated and complete ordering is unavailable, do not claim that frontend sorting applies globally.

---

## 32. File Reading

File reads must be bounded.

Do not blindly read a multi-gigabyte file into memory.

Implement appropriate limits for:

* Text preview
* Search
* Metadata
* API responses

For example, a text preview can read the first configurable portion of a large file.

The exact limit should be configurable.

---

## 33. Path Representation

The frontend should work with normalized logical filesystem paths.

Do not allow the frontend to construct arbitrary filesystem paths and bypass backend validation.

The backend should normalize and validate every incoming path.

Consider representing paths relative to the configured home root:

```text
/
Documents
Documents/report.pdf
Projects/os-browser
```

Internally map these to:

```text
/home/<user>/Documents
/home/<user>/Documents/report.pdf
/home/<user>/Projects/os-browser
```

This makes the filesystem boundary easier to enforce.

---

## 34. Git Detection Details

Git detection should be efficient.

Do not run expensive recursive Git operations for every file in a directory.

Prefer determining the nearest Git repository root and caching where appropriate.

For each relevant directory/file, expose:

```text
is_git_repository
repository_root
branch
working_tree_clean
```

The frontend can then render:

```text
[git]
[main • clean]
```

or:

```text
[git]
[main • changes]
```

If Git is unavailable, simply omit Git information.

Git integration must never prevent normal filesystem browsing.

---

## 35. UI Design Requirements

Keep CSS minimal.

The goal is functional desktop/file-manager UX, not a visual showcase.

Use:

* Basic layout
* Borders
* Spacing
* Typography
* Hover/selected states
* Simple icons where useful

Avoid:

* Elaborate gradients
* Excessive animations
* Glassmorphism
* Large card systems
* Complex responsive design
* Decorative backgrounds
* Excessive shadows
* Over-designed dashboards

Prioritize usable information density.

The UI should look like a practical developer/system utility.

---

## 36. Noop Where Appropriate

If an interaction is useful architecturally but has no implementation in the read-only MVP, a noop/disabled implementation is acceptable.

For example, a future file-action abstraction may exist internally but should not expose destructive operations.

Do not build fake functionality that appears to modify files.

---

## 37. Configuration

Configuration should be environment-driven.

At minimum:

```env
DATABASE_HOST
DATABASE_PORT
DATABASE_NAME
DATABASE_USER
DATABASE_PASSWORD

SERVER_HOST
SERVER_PORT

CLIENT_HOST
CLIENT_PORT

FILESYSTEM_ROOT
```

`FILESYSTEM_ROOT` should default to the current user's home directory.

Do not require the user to manually specify `/home/<username>`.

---

## 38. Logging

Use structured, useful server logging.

Log:

* Server startup
* Configuration errors
* HTTP errors
* WebSocket connection/disconnection
* Filesystem errors
* Search errors
* Database errors

Do not log:

* File contents
* Database passwords
* Sensitive credentials

---

## 39. Testing

Implement meaningful tests for the backend.

At minimum test:

### Path security

Test that:

```text
../
../../
../../../etc
```

and symlink-based escapes cannot leave the configured filesystem root.

### Filesystem

Test:

* List
* Stat
* Read
* Directory handling
* Missing files
* Permission errors

### Search

Test:

* Filename search
* Text search
* Excluded/binary files
* Root boundary

### Git

Test Git detection using temporary test repositories where practical.

### API

Test important REST endpoints.

Do not write tests that require modifying the real user's home directory.

Use temporary directories.

---

## 40. Development Commands

Provide simple commands in the README.

Expected workflow:

```bash
## Backend
go run ./src/server/cmd/server

## Frontend
npm install
npm run dev
```

The frontend should run on:

```text
http://localhost:25002
```

The backend:

```text
http://localhost:25001
```

Add appropriate scripts if needed.

---

## 41. Health Check

Implement:

```text
GET /api/health
```

Response:

```json
{
  "status": "ok"
}
```

Optionally include:

```json
{
  "status": "ok",
  "database": "ok",
  "filesystem": "ok"
}
```

Do not make the health check fail simply because an optional subsystem such as Bluetooth is unavailable.

---

## 42. Initial Application Flow

On startup:

1. Load environment configuration.
2. Determine current user/home directory.
3. Validate configured filesystem root.
4. Connect to PostgreSQL.
5. Run required application migrations.
6. Initialize filesystem provider.
7. Initialize disk provider.
8. Initialize Linux network provider.
9. Initialize Git provider.
10. Initialize WebSocket/event system.
11. Start HTTP server on `25001`.

Frontend:

1. Start on `25002`.
2. Connect to backend.
3. Check health.
4. Load application settings.
5. Load recent files.
6. Show main application.
7. Default to filesystem/home view.

---

## 43. Initial UI

Default application:

```text
┌────────────────────────────────────────────────────────────────────┐
│ Sidebar        │ Breadcrumb / Navigation                           │
│                ├───────────────────────────────────┬───────────────┤
│ Disks          │                                   │               │
│ Recent Files   │                                   │ Details       │
│ Network        │          File Browser             │               │
│                │                                   │               │
│                │                                   │               │
│                │                                   │               │
└────────────────┴───────────────────────────────────┴───────────────┘
```

The details panel is initially closed.

Clicking an item selects it and opens the details panel.

Double-click/Enter opens it.

---

## 44. File Preview Flow

When the user opens:

```text
README.md
```

show the Markdown viewer.

When opening:

```text
notes.txt
```

show the text viewer.

When opening:

```text
document.pdf
```

use the browser PDF viewer.

When opening:

```text
image.png
```

show the image.

When opening an unsupported file:

```text
Unsupported file type
```

Do not attempt to execute or download automatically.

---

## 45. Network and Disk Views

The same global view selector should work across pages.

For example:

```text
List | Tree | Directory
```

When viewing disks:

```text
Disk
Mount Point
Filesystem
Capacity
Used
Available
```

When viewing network:

```text
Interface
Type
Address
Status
```

The view component should be generic where practical, but do not force unrelated data into an artificial filesystem abstraction.

---

## 46. Important Architectural Principle

Do not implement the entire project as a collection of handlers and UI components tightly coupled to Linux.

Use layers:

```text
                    ┌───────────────────┐
                    │    HTTP / WS API  │
                    └─────────┬─────────┘
                              │
                    ┌─────────▼─────────┐
                    │ Application Layer │
                    └─────────┬─────────┘
                              │
              ┌───────────────┼────────────────┐
              │               │                │
       ┌──────▼──────┐ ┌──────▼──────┐ ┌──────▼──────┐
       │ Filesystem  │ │ Disk        │ │ Network     │
       │ Interface   │ │ Interface   │ │ Interface   │
       └──────┬──────┘ └──────┬──────┘ └──────┬──────┘
              │               │                │
       ┌──────▼──────┐ ┌──────▼──────┐ ┌──────▼──────┐
       │ Linux impl. │ │ Linux impl. │ │ Linux impl. │
       └─────────────┘ └─────────────┘ └─────────────┘
```

This separation is intentional.

The high-level application should depend on interfaces.

Linux-specific implementation details should remain in Linux-specific files.

---

## 47. What NOT To Build

Do not implement:

* Authentication
* User management
* File modification
* File upload
* File deletion
* File rename
* File copy/move
* Terminal
* Shell execution
* Arbitrary command execution
* Remote filesystem access
* Cloud storage
* Docker management
* Process manager
* System settings editor
* Package manager
* Complex dashboard
* Elaborate CSS/design system
* Mobile-first UI
* Cross-platform implementation

These are outside the MVP.

---

## 48. MVP Definition

The MVP is complete when a user can start the two applications and:

1. Open `http://localhost:25002`.
2. See the os-browser interface.
3. Browse their home directory.
4. Navigate directories.
5. Use breadcrumbs.
6. Use back/forward navigation.
7. Select files/directories.
8. See file/directory details.
9. Switch between list/tree/directory views.
10. Sort listings.
11. Open TXT files.
12. Open Markdown files.
13. Switch Markdown between source/rendered/split modes.
14. Open PDFs using the browser PDF viewer.
15. Open supported images.
16. See Git repository indicators.
17. See Git branch clean/changed status.
18. See recent files.
19. Search for files.
20. Search text inside supported text files.
21. See disk information.
22. See Linux network information.
23. Receive appropriate filesystem/network events over WebSocket where implemented.
24. Use the application without authentication.
25. Be unable to access anything outside `/home/$USER`.
26. Have no UI or API operation capable of modifying/deleting files.

---

## 49. Agent Implementation Rules

You are an autonomous coding agent implementing this repository.

Before writing substantial code:

1. Inspect the repository.
2. Determine what already exists.
3. Reuse existing configuration/build infrastructure where sensible.
4. Do not unnecessarily rewrite working code.
5. Keep dependencies minimal.
6. Prefer standard Go libraries where practical.
7. Use established SolidJS patterns.
8. Keep abstractions explicit.
9. Keep Linux-specific code isolated.
10. Never weaken filesystem security to make a feature work.

When an implementation decision is ambiguous, prefer:

```text
simple + explicit + testable
```

over:

```text
clever + highly abstract + dependency-heavy
```

---

## 50. Definition of Done

Do not consider the task complete merely because the application compiles.

Verify:

```text
Backend builds.
Frontend builds.
Backend starts on :25001.
Frontend starts on :25002.
PostgreSQL connection works.
Filesystem root is correctly restricted.
Path traversal is blocked.
Symlink escapes are blocked.
Directory browsing works.
Large directory pagination works.
File preview works.
Markdown modes work.
PDF preview works.
Image preview works.
Recent files persist.
Git detection works.
Disk information works.
Network information works.
REST API works.
WebSocket connects.
CORS works.
No filesystem mutation endpoint exists.
Tests pass.
README explains setup and architecture.
```
