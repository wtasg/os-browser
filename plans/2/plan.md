# os-browser — Feature Extension Specification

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

## 1. Existing Architecture

The application currently consists of:

```text
os-browser/
├── src/
│   ├── client/       ## SolidJS / TypeScript
│   └── server/       ## Go
├── migrations/
├── ...
```

Ports:

```text
Server: 25001
Client: 25002
PostgreSQL: 5432
```

The application is:

* Linux/Ubuntu focused
* Read-only with respect to the OS filesystem
* Filesystem root restricted to the current user's home directory
* Go backend
* SolidJS frontend
* PostgreSQL for application state
* REST API
* WebSocket live events

These constraints remain unchanged.

---

## 2. Critical Safety Constraint

This extension must **not introduce any filesystem mutation capability**.

Favorites and settings are application state and may be persisted in PostgreSQL.

The following remain forbidden:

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

### Sidebar

Add a **Favorites** section below Recent Files.

The Favorites section contains:

* A top-level button for opening the Favorites page/list in the main content area
* A scrollable list of favorite files/directories

Conceptually:

```text
┌──────────────────────────┐
│ Recent                   │
│   Home                   │
│   Documents              │
│   Downloads              │
│   Pictures               │
│   Videos                 │
│                          │
│ Favorites                │
│   ★ Project              │
│   ★ README.md            │
│   ★ Documents             │
│   ...                     │
│                          │
│                          │
│ ──────────────────────── │
│ Disks                    │
│ Network                  │
└──────────────────────────┘
```

The Favorites list must be independently scrollable.

Do not let a large number of favorites make the entire sidebar unusable.

---

### Favorite data

Persist favorites in PostgreSQL.

A favorite should contain at minimum:

```text
id
path
name
type
created_at / favorited_at
```

`path` must be the canonical/full filesystem path or the application's existing canonical path representation.

Do not duplicate file contents.

Do not store filesystem metadata that can become stale unless it is needed for UI performance.

The filesystem remains the source of truth.

Recommended model:

```go
type Favorite struct {
    ID          int64
    Path        string
    Name        string
    Type        string
    FavoritedAt time.Time
}
```

Adapt this to the existing project's model conventions.

---

### Favorite API

Add appropriate REST endpoints.

For example:

```text
GET    /api/favorites
POST   /api/favorites
DELETE /api/favorites/:id
```

Or use a path-based delete endpoint if that fits the existing API better.

The API must:

* Validate paths
* Respect the existing filesystem root
* Prevent invalid/out-of-root paths from becoming favorites
* Avoid duplicate favorites

A favorite should be uniquely identified by its path.

---

### Favorite toggle in file listings

The **first column** in file listings should become the favorite indicator.

Example:

```text
★   Name              Type        Size       Modified
☆   Documents         Directory              ...
★   README.md         Markdown    4 KB       ...
☆   image.png         Image       20 KB      ...
```

Use:

* Empty star for non-favorite
* Filled star for favorite

The star should be interactive.

Clicking it toggles favorite state.

Clicking the star must **not open/select the file** accidentally.

Stop event propagation where necessary.

The favorite state should update immediately in the UI.

Handle API failure by reverting the optimistic state and displaying an appropriate error.

---

### Favorite directories

Directories can be favorites exactly like files.

Opening a favorite directory should navigate to that directory.

If a favorite points to a file that no longer exists:

* Keep the favorite in the database unless there is an explicit cleanup action.
* Display it as unavailable/missing.
* Do not silently delete it from the database.

This allows the user to understand what happened to the favorite.

---

## 4. Feature: Global Search

Move search from the current content-specific location to the **global top bar**.

Search must be visible regardless of the currently selected sidebar section.

The top bar should contain one persistent search field.

Conceptually:

```text
[Back] [Forward] [Breadcrumbs................] [Search................]
```

Search should work from all major application views.

---

### Search behavior

The existing:

* filename/path search
* text/grep-like search

functionality remains.

The global search UI should expose the existing search capabilities rather than implementing an entirely separate search engine.

If the current search API needs minor restructuring, refactor it rather than duplicating search logic.

Search should be capable of:

* Filename/path search
* Text/content search where supported

The exact search mode can be represented through a simple control.

For example:

```text
[ Search...                    ] [Filename ▼]
```

or:

```text
[ Search...                    ] [Name | Content]
```

Keep the UI minimal.

---

### Search scope

The search scope remains the user's exposed filesystem:

```text
/home/$USER
```

Do not allow global search to bypass the existing filesystem security boundary.

---

### Search results

Search results should appear in the main content area.

Results should use the application's existing list/tree/directory presentation system where appropriate.

Selecting a result should show its details.

Double-clicking/Enter should open it according to its type.

---

## 5. Markdown Viewer Bug

There is currently a bug in Markdown viewing.

Current behavior:

1. Double-click Markdown file.
2. Markdown opens in rendered mode.
3. Click Raw.
4. Click Rendered again.
5. Rendered view becomes empty.
6. Console has no obvious error.

This must be fixed.

---

### Markdown modes

The Markdown viewer has three modes:

```text
Rendered
Raw
Split
```

Expected behavior:

#### Rendered

```text
┌──────────────────────────────┐
│ Rendered Markdown             │
│                              │
│ ## Heading                    │
│                              │
│ Paragraph...                 │
└──────────────────────────────┘
```

#### Raw

```text
┌──────────────────────────────┐
│ ## Heading                    │
│                              │
│ Paragraph...                 │
└──────────────────────────────┘
```

#### Split

Split must actually render both panes:

```text
┌─────────────────────┬─────────────────────┐
│ Raw Markdown        │ Rendered Markdown   │
│                     │                     │
│ ## Heading           │ Heading             │
│                     │                     │
│ Paragraph...        │ Paragraph...        │
└─────────────────────┴─────────────────────┘
```

The raw pane is on the **left**.

The rendered pane is on the **right**.

---

### Required investigation

Do not simply add a workaround.

Inspect the current SolidJS Markdown viewer implementation and determine why the rendered component loses its content when switching modes.

Likely areas to investigate:

* Conditional rendering
* Component lifecycle
* Markdown parser state
* Signals/stores
* `innerHTML`
* DOM ownership
* Effects that execute only once
* Component remounting
* `onMount`
* `createEffect`
* Keyed rendering
* Stale derived state

The fix should ensure that rendered Markdown is derived reliably from the current raw Markdown source.

Prefer a pure data flow:

```text
rawMarkdown
     │
     ▼
markdown parser
     │
     ▼
rendered HTML / AST
     │
     ▼
RenderedMarkdown component
```

Mode switching should not destroy the underlying Markdown source.

---

### Split mode implementation

Do not implement split mode as a special case that happens to render two copies of the viewer.

Create reusable components such as:

```text
MarkdownViewer
MarkdownRawView
MarkdownRenderedView
MarkdownSplitView
```

or an equivalent clean architecture.

All three modes should use the same source data.

---

## 6. File Viewer Close Button

Current file viewer layout:

```text
Name | X | ...
```

Change it to:

```text
X | Name | ...
```

The close button must appear immediately to the **left of the file name**.

Example:

```text
┌────────────────────────────────────────────┐
│  X   README.md              Raw Rendered   │
├────────────────────────────────────────────┤
│                                            │
│                                            │
└────────────────────────────────────────────┘
```

The close button should:

* Close the viewer
* Return to the previous content state appropriately
* Not affect navigation history incorrectly

Reuse the existing viewer/navigation state rather than creating a second navigation mechanism.

---

## 7. Sidebar Redesign

The left sidebar must be divided into **three logical sections**.

### Section 1 — Recents / Default Locations

The top section contains:

#### Recent files

Keep the existing Recent Files behavior.

Also provide default filesystem locations:

* Home
* Documents
* Downloads
* Pictures
* Videos

These should be resolved from the current user's home directory.

Do not assume the directories exist.

If a directory does not exist:

* It may be hidden/disabled, or
* Displayed as unavailable

Do not create missing directories.

Example:

```text
Recent
  file.md
  report.pdf

Home
Documents
Downloads
Pictures
Videos
```

Keep this section compact.

---

## 8. Sidebar Section 2 — Favorites

The middle section is Favorites.

It contains:

```text
Favorites
  [Open Favorites]
  ★ project
  ★ README.md
  ★ Documents
  ★ notes.md
  ...
```

The list must be scrollable independently.

The top button should open the Favorites collection in the main content area.

The button is not itself a favorite.

Clicking a favorite item should navigate/open it appropriately.

---

## 9. Sidebar Section 3 — System

The bottom section contains:

```text
Disks
Network
```

This section should remain anchored toward the bottom of the sidebar where practical.

The implementation should use a flex-column layout so that the Favorites section can consume available middle space.

Conceptually:

```text
┌──────────────────────────┐
│ Recents / Locations      │
│                          │
│                          │
├──────────────────────────┤
│ Favorites                │
│                          │
│ ★ ...                    │
│ ★ ...                    │
│ ★ ...                    │
│      scrollable          │
│                          │
├──────────────────────────┤
│ Disks                    │
│ Network                  │
└──────────────────────────┘
```

Do not over-style these sections.

---

## 10. Hidden Files Toggle

Add a **Hidden** toggle to the top content bar.

The toggle must appear:

* Before List
* Before Tree
* Before Directory

Example:

```text
[Hidden] [List] [Tree] [Directory] [⚙]
```

Linux hidden files are files/directories whose basename begins with:

```text
.
```

Examples:

```text
.git
.gitignore
.config
.local
.bashrc
```

---

### Hidden-file behavior

When Hidden is OFF:

```text
.git
.config
.bashrc
```

must not appear in normal directory listings.

When Hidden is ON:

they appear normally.

The toggle should affect:

* List view
* Tree view
* Directory view
* Directory counts where appropriate
* Search results if the search is intended to reflect the current hidden-file preference

Do not confuse hidden files with Git metadata.

A Git repository should still be detected even if `.git` itself is hidden.

---

### Backend vs frontend filtering

Prefer filtering hidden files at the appropriate layer based on the existing listing architecture.

For normal complete directory listings, either backend filtering or frontend filtering is acceptable, but:

* The API must not accidentally expose hidden files when the UI expects them hidden.
* Pagination must account for hidden-file filtering correctly.

For paginated directories, do not fetch 100 entries, remove hidden entries in the frontend, and then show only 50 when the backend could correctly paginate the filtered dataset.

The backend should support a hidden-file visibility option where necessary.

Example:

```text
show_hidden=true
```

---

## 11. Settings View

Add a Settings control to the top bar.

Place it **after the List/Tree/Directory view controls**.

Example:

```text
[Hidden] [List] [Tree] [Directory] [⚙] [Live]
```

Clicking the gear opens a dedicated Settings view/page.

---

### Settings architecture

Settings should be tabbed.

Initial tabs:

```text
View
Search
...
```

The architecture must allow additional tabs to be added later without redesigning the settings page.

For example:

```text
┌─────────────────────────────────────────────────────┐
│ Settings                                            │
├──────────────┬──────────────────────────────────────┤
│ View         │                                      │
│ Search       │ View settings                        │
│ Files        │                                      │
│ General      │                                      │
│ ...          │                                      │
└──────────────┴──────────────────────────────────────┘
```

Do not implement a large number of settings merely for the sake of filling the page.

Create the tab architecture and implement useful initial settings.

---

### View settings

Potential initial settings:

* Default view mode
* Show hidden files by default
* Details panel behavior

Use the existing global view state.

Persist settings in PostgreSQL where appropriate.

---

### Search settings

Potential settings:

* Default search mode
* Search scope
* Case sensitivity
* Maximum results

Only expose settings that are actually supported by the backend.

Do not create fake controls.

---

## 12. Settings Persistence

Settings continue to be application state and belong in PostgreSQL.

Do not write settings to the OS filesystem.

Extend the existing settings database/API implementation.

The frontend should load settings during application initialization.

Use sensible defaults when settings do not exist.

---

## 13. Top Content Bar

The content-area top bar should now have this layout:

```text
Back | Forward | Breadcrumbs | Search | Hidden | List | Tree | Directory | Settings | Live
```

More precisely:

```text
┌─────────────────────────────────────────────────────────────────────────────┐
│ ←  →  /home/user/projects     [ Search... ]  Hidden  List Tree Dir  ⚙  Live │
└─────────────────────────────────────────────────────────────────────────────┘
```

The exact spacing can vary.

The ordering is important:

1. Back
2. Forward
3. Breadcrumbs
4. Global Search
5. Hidden toggle
6. View options
7. Settings
8. Live

---

## 14. Live Control

Preserve the existing Live functionality.

Do not remove or redesign its underlying WebSocket/event architecture.

It should remain the final control in the top bar.

If the current application uses a different visual representation, retain its behavior while fitting it into the new layout.

---

## 15. Responsive Top Bar

The top bar may become crowded.

Do not immediately introduce complicated responsive UI.

Prefer:

* Flexible breadcrumb area
* Fixed-size controls
* Search field with sensible minimum/maximum width
* Overflow handling

The primary target is desktop Ubuntu usage.

---

## 16. API Changes

Extend the existing API rather than creating duplicate service implementations.

Expected additions/changes include:

```text
GET    /api/favorites
POST   /api/favorites
DELETE /api/favorites/:id

GET    /api/search
GET    /api/text-search

GET    /api/settings
PUT    /api/settings
```

The exact endpoint structure should follow the project's existing conventions.

Do not break existing API consumers unnecessarily.

---

## 17. Backend Abstractions

Maintain the existing interface-oriented architecture.

Favorites should have a persistence abstraction.

For example:

```go
type FavoritesStore interface {
    List(ctx context.Context) ([]Favorite, error)
    Add(ctx context.Context, favorite Favorite) error
    Remove(ctx context.Context, id int64) error
    IsFavorite(ctx context.Context, path string) (bool, error)
}
```

Settings:

```go
type SettingsStore interface {
    Get(ctx context.Context) (Settings, error)
    Update(ctx context.Context, settings Settings) error
}
```

Filesystem listing should support hidden-file visibility.

For example:

```go
type ListOptions struct {
    ShowHidden bool
    Page       int
    PageSize   int
}
```

Use the project's existing abstractions if equivalent interfaces already exist.

Do not duplicate interfaces unnecessarily.

---

## 18. Database Migration

Add a migration for favorites.

Example conceptual schema:

```sql
CREATE TABLE favorites (
    id BIGSERIAL PRIMARY KEY,
    path TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    file_type TEXT NOT NULL,
    favorited_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

Use the project's existing migration conventions.

If the project already has an application-user/settings concept, follow that model.

There is currently no authentication requirement, so do not introduce user authentication simply for Favorites.

---

## 19. Favorite State Performance

Avoid issuing an individual database request for every file in a directory.

Do **not** do:

```text
GET directory
GET favorite(file1)
GET favorite(file2)
GET favorite(file3)
...
```

Instead, retrieve favorite paths efficiently.

Possible approaches:

```text
GET /api/favorites
```

once and maintain a frontend favorite-path set.

Or provide a batch endpoint if the existing architecture requires it.

The file listing UI should be able to determine:

```text
isFavorite(path)
```

in O(1) or approximately O(1) time using a Set/map.

---

## 20. Recent + Favorites Interaction

Opening a favorite file should also behave like any other file:

* It becomes/updates a Recent File.
* It remains a Favorite.

Removing a favorite must not remove it from Recent Files.

Opening a recent file must not automatically favorite it.

These are separate concepts.

---

## 21. Missing Favorites

A favorite can refer to a file/directory that has subsequently disappeared.

Represent this state.

Example:

```text
★ old-project
  Missing
```

Do not silently remove the database record.

Opening it should result in a useful filesystem error.

---

## 22. Playwright Test Suite — REQUIRED

A **Playwright end-to-end testing suite is mandatory**.

Do not consider the feature implementation complete without it.

The test suite must test actual browser functionality through the running application.

Do not replace E2E tests with unit tests.

Unit tests are useful, but Playwright tests are required.

---

## 23. Playwright Setup

Add Playwright to the project using the existing frontend tooling conventions.

The suite must be capable of:

1. Starting/connecting to the frontend.
2. Connecting to the real Go backend.
3. Exercising REST/WebSocket-backed behavior.
4. Creating deterministic test fixtures.
5. Cleaning up after tests.

Tests should not depend on arbitrary files existing in the developer's real home directory.

---

## 24. Playwright Test Isolation

The tests must use deterministic fixture data.

Create a dedicated test fixture directory under a safe temporary location or otherwise configure the backend to use a test filesystem root.

For example:

```text
/tmp/os-browser-playwright/
```

or an equivalent temporary directory.

The test filesystem should contain:

```text
test-root/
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

Do not point destructive test setup at the user's real home directory.

Since the application is read-only, tests should nevertheless follow strict isolation.

---

## 25. Required Playwright Tests

At minimum, implement the following test groups.

### Application startup

Verify:

* Frontend loads
* Backend health is reachable
* Main UI appears
* Sidebar appears
* Top bar appears

---

### Sidebar

Verify:

* Recent section exists
* Default locations exist
* Favorites section exists
* Favorites section is scrollable
* System section exists
* Disks exists
* Network exists
* Sidebar expand/collapse works

---

### Navigation

Verify:

* Home opens
* Directory double-click works
* Directory Enter key works
* Breadcrumb navigation works
* Back works
* Forward works

---

### Views

Verify:

* List view
* Tree view
* Directory view

Switching views must actually change the displayed representation.

---

### Favorites

Verify:

1. Non-favorite item displays empty star.
2. Clicking star favorites the item.
3. Star becomes filled.
4. Favorite is persisted.
5. Reloading page retains favorite state.
6. Favorite appears in sidebar.
7. Clicking sidebar favorite navigates correctly.
8. Favorite can be removed.
9. Removing favorite changes star back to empty.
10. Favorite file and favorite directory both work.
11. Missing favorite is represented correctly.

Do not only test DOM state immediately after a click.

At least one test must reload the browser and verify persistence through PostgreSQL/backend state.

---

## 26. Global Search Tests

Verify:

* Search input is visible from the main application.
* Search remains visible while navigating between major sections.
* Filename search works.
* Search results appear.
* Result can be selected.
* Result can be opened.
* Text search works if supported by the current implementation.
* Search respects the filesystem boundary.
* Search does not expose hidden files when Hidden is disabled, if that is the intended behavior.
* Hidden files become searchable/visible when the hidden option is enabled, according to the defined search semantics.

---

## 27. Hidden Files Tests

Fixture should include:

```text
.hidden-file
.hidden-directory/
```

Verify:

#### Hidden OFF

Hidden files/directories are absent.

#### Hidden ON

Hidden files/directories appear.

Verify this in:

* List view
* Tree view
* Directory view

Also verify that toggling the setting does not break navigation.

---

## 28. Markdown Tests

Create a deterministic Markdown fixture.

Example content:

```markdown
## Test Heading

This is a test paragraph.

### Section

- One
- Two
```

Verify:

1. Double-click Markdown file opens viewer.
2. Default rendered view contains `Test Heading`.
3. Raw view contains `## Test Heading`.
4. Switching Raw → Rendered restores rendered content.
5. Switching Rendered → Raw works.
6. Split view displays two panes.
7. Left pane contains raw Markdown.
8. Right pane contains rendered HTML.
9. Switching among all three modes repeatedly does not lose content.
10. Closing viewer works.

This test is particularly important because it reproduces the reported bug.

The test should perform multiple mode transitions, not merely check each mode independently.

---

## 29. File Viewer Tests

Verify:

* TXT opens
* Markdown opens
* PDF opens
* Image opens
* Close button exists
* Close button appears to the left of filename
* Clicking close returns to the previous application state

For PDF, avoid brittle assertions against browser-native PDF internals. Verify that the application initiates the correct PDF viewer/navigation behavior.

---

## 30. Settings Tests

Verify:

* Gear button exists
* Clicking gear opens Settings
* Settings tabs appear
* View tab works
* Search tab works
* Settings can be changed
* Settings persist after reload
* Default values are correctly applied

If a setting affects UI behavior, test the actual behavior.

For example:

```text
Set default hidden files = ON
Reload
Open directory
Hidden files are visible
```

---

## 31. Top Bar Tests

Verify ordering and presence of:

```text
Back
Forward
Breadcrumbs
Search
Hidden
List
Tree
Directory
Settings
Live
```

Do not rely exclusively on CSS selectors.

Use accessible roles, labels, and stable `data-testid` attributes where appropriate.

---

## 32. Test Selectors

Add stable selectors to important controls.

For example:

```text
data-testid="sidebar"
data-testid="sidebar-toggle"

data-testid="recent-section"
data-testid="favorites-section"
data-testid="favorites-open"

data-testid="global-search"
data-testid="hidden-toggle"

data-testid="view-list"
data-testid="view-tree"
data-testid="view-directory"

data-testid="settings-button"
data-testid="live-toggle"

data-testid="file-viewer"
data-testid="file-viewer-close"

data-testid="markdown-raw"
data-testid="markdown-rendered"
data-testid="markdown-split"
```

Do not add `data-testid` to every DOM node.

Use semantic selectors where possible and stable test IDs for application-specific controls.

---

## 33. Avoid Flaky Playwright Tests

Tests must not depend on:

* Arbitrary timeouts
* `sleep(5000)`
* Exact rendering timing
* Random filesystem contents
* Developer-specific home paths
* Current date/time unless controlled
* Network access
* External websites

Prefer:

```ts
await expect(locator).toBeVisible();
await expect(locator).toContainText(...);
await page.waitForResponse(...);
await page.waitForURL(...);
```

Use Playwright's built-in waiting behavior.

---

## 34. Playwright Configuration

Configure:

* Chromium at minimum
* Base URL
* Web server behavior or documented startup requirements
* Test timeout
* Trace on failure
* Screenshot on failure
* Video only if useful
* HTML report

A useful default is:

```text
trace: retain-on-failure
screenshot: only-on-failure
```

Do not make tests unnecessarily slow.

---

## 35. Backend Test Environment

The Playwright suite needs a safe backend configuration.

Allow environment variables to override:

```text
FILESYSTEM_ROOT
DATABASE_NAME
SERVER_PORT
```

For E2E testing, use an isolated filesystem root.

If the existing database layer supports a dedicated test database, use it.

If not, isolate test records carefully and clean them up.

Never let the Playwright suite modify the developer's normal application data unexpectedly.

---

## 36. Regression Tests

Do not remove existing tests.

Every new feature should include regression coverage.

Especially protect:

* Filesystem path security
* Read-only behavior
* Directory navigation
* Existing Markdown functionality
* Recent files
* Git indicators
* Disk information
* Network information
* WebSocket/live functionality

---

## 37. Frontend Architecture Requirements

Keep feature logic separated.

Recommended conceptual components:

```text
Sidebar
├── RecentSection
├── DefaultLocations
├── FavoritesSection
└── SystemSection

TopBar
├── NavigationControls
├── Breadcrumbs
├── GlobalSearch
├── HiddenToggle
├── ViewSelector
├── SettingsButton
└── LiveControl

FileBrowser
├── ListView
├── TreeView
├── DirectoryView
└── DetailsPanel

FileViewer
├── TextViewer
├── MarkdownViewer
│   ├── RawView
│   ├── RenderedView
│   └── SplitView
├── PdfViewer
└── ImageViewer

Settings
├── ViewSettings
├── SearchSettings
└── ...
```

Do not blindly create every component listed above if the existing project has an equivalent clean structure.

Reuse existing components where appropriate.

---

## 38. State Management

Avoid duplicated sources of truth.

In particular:

#### Favorites

Have one authoritative frontend favorite state.

#### Hidden files

Have one authoritative hidden-file visibility state.

#### View mode

Have one authoritative global view mode.

#### Markdown source

Have one authoritative Markdown source.

Do not let individual Markdown subcomponents maintain independent copies of the source.

---

## 39. Markdown Rendering Requirement

The rendered Markdown component must react whenever the Markdown source changes.

Do not depend on a one-time mount operation such as:

```ts
onMount(...)
```

for content that can change.

Use SolidJS reactive primitives correctly.

The rendered output must be recomputed when the source changes.

If `innerHTML` is used, ensure it is assigned reactively.

Do not introduce unsafe HTML behavior beyond what is necessary for the existing Markdown renderer.

---

## 40. Minimal CSS

Continue the existing project's minimal styling philosophy.

The new sidebar should primarily use:

```css
display: flex;
flex-direction: column;
overflow: hidden;
```

and appropriate section sizing.

Favorites:

```css
overflow-y: auto;
```

The top bar should use a straightforward flex layout.

Do not introduce a new CSS framework just for these features.

---

## 41. Accessibility

Important controls should have accessible names.

Examples:

```text
Back
Forward
Search
Toggle hidden files
List view
Tree view
Directory view
Settings
Live updates
Favorite
Close
```

The favorite star must have an accessible label such as:

```text
Add to favorites
Remove from favorites
```

depending on state.

The settings gear must not rely solely on its visual icon.

---

## 42. Error Handling

Favorite failures should not leave the UI permanently inconsistent.

For example:

```text
User clicks ☆
      ↓
Optimistically display ★
      ↓
POST /favorites
      ↓
Success → remain ★
Failure → revert to ☆ + error
```

Similarly, settings persistence failures should be visible to the user.

Search failures should not destroy the current directory state.

---

## 43. Performance

Avoid:

* One API call per file
* One database query per favorite
* Re-rendering the entire file browser when one star changes
* Re-parsing Markdown unnecessarily
* Reloading the entire sidebar after every favorite toggle

Use keyed lists and appropriate SolidJS reactivity.

For large directories, preserve the existing pagination/lazy-loading behavior.

---

## 44. Implementation Order

Implement in this order:

#### Phase 1 — Inspect existing code

Understand:

* Current routing
* File browser
* Sidebar
* Top bar
* Markdown viewer
* Settings/state
* Database layer
* REST API
* WebSocket
* Existing tests

Do not modify anything until the architecture is understood.

#### Phase 2 — Database/backend

Implement:

1. Favorites schema
2. Favorites repository/store
3. Favorites API
4. Settings extensions
5. Hidden-file listing support
6. Search API adjustments if necessary

#### Phase 3 — Frontend state/services

Implement:

1. Favorites store
2. Global search state
3. Hidden-file state
4. Settings state
5. Markdown rendering fix

#### Phase 4 — UI

Implement:

1. Sidebar redesign
2. Global search
3. Favorite indicators
4. Hidden toggle
5. Settings button/view
6. File viewer close-button change
7. Top-bar redesign
8. Markdown split view

#### Phase 5 — Playwright

Build the complete E2E suite.

#### Phase 6 — Regression

Run:

* Go tests
* Frontend tests
* Playwright
* Build
* Lint/type checks

Fix regressions before considering the task complete.

---

## 45. Definition of Done

The feature extension is complete only when all of the following work.

### Favorites

* [ ] Favorite files
* [ ] Favorite directories
* [ ] Favorite state persisted in PostgreSQL
* [ ] Star is first file-list column
* [ ] Filled/empty star state works
* [ ] Favorite sidebar section
* [ ] Scrollable favorites
* [ ] Open Favorites button
* [ ] Missing favorites handled
* [ ] No duplicate favorites

### Search

* [ ] Search is permanently visible in top bar
* [ ] Filename search works
* [ ] Text search works
* [ ] Search works from different application sections
* [ ] Search respects filesystem boundary

### Markdown

* [ ] Rendered view works
* [ ] Raw view works
* [ ] Raw → Rendered works
* [ ] Rendered → Raw works
* [ ] Split view works
* [ ] Raw is on left
* [ ] Rendered is on right
* [ ] Repeated mode switching works
* [ ] No console errors
* [ ] Regression test reproduces/fixes original bug

### File Viewer

* [ ] Close button is left of filename
* [ ] Close behavior works

### Sidebar

* [ ] Recent section
* [ ] Home
* [ ] Documents
* [ ] Downloads
* [ ] Pictures
* [ ] Videos
* [ ] Favorites section
* [ ] Scrollable favorites
* [ ] System section
* [ ] Disks
* [ ] Network

### Hidden Files

* [ ] Hidden toggle exists
* [ ] Hidden files hidden by default
* [ ] Hidden files visible when enabled
* [ ] Works across list/tree/directory views
* [ ] Pagination handles hidden filtering correctly
* [ ] Git detection remains functional

### Settings

* [ ] Settings button
* [ ] Settings view
* [ ] View tab
* [ ] Search tab
* [ ] Extensible tab architecture
* [ ] Settings persisted
* [ ] Settings restored after reload

### Top Bar

* [ ] Back
* [ ] Forward
* [ ] Breadcrumbs
* [ ] Global search
* [ ] Hidden toggle
* [ ] List
* [ ] Tree
* [ ] Directory
* [ ] Settings
* [ ] Live

### Testing

* [ ] Playwright configured
* [ ] Deterministic filesystem fixtures
* [ ] Favorites E2E tests
* [ ] Search E2E tests
* [ ] Markdown regression tests
* [ ] Split-view tests
* [ ] Hidden-file tests
* [ ] Sidebar tests
* [ ] Settings tests
* [ ] Navigation tests
* [ ] Viewer tests
* [ ] Top-bar tests
* [ ] Persistence tests
* [ ] Tests do not touch user's real filesystem
* [ ] No arbitrary sleeps/timeouts
* [ ] Tests pass from a clean checkout

---

## 46. Final Agent Instruction

Treat this as an **extension to a working application**, not a greenfield rewrite.

Before implementing anything:

1. Inspect the current code.
2. Identify existing abstractions.
3. Identify existing database migration conventions.
4. Identify existing frontend state management.
5. Identify existing routing/navigation.
6. Identify the Markdown rendering implementation.
7. Identify the current Playwright/test infrastructure, if any.
8. Preserve working behavior.
9. Make the smallest architectural changes necessary.
10. Add regression tests for every bug fixed.

The final implementation should feel like a natural continuation of the existing `os-browser` codebase.

**Most importantly: the Playwright suite is part of the feature implementation, not an optional follow-up. The agent must implement the features and prove them through browser-level automated tests.**
