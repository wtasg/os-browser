# Server Models Package (`src/server/models/`)

This package contains backend domain data models and JSON response structs.

---

## Domain Structs

- **`FileInfo`**: File and directory metadata (Name, Path, Type, Size, Modified, Created, SymlinkTarget, ChildrenCount).
- **`ListResponse`**: Standard JSON pagination envelope (`Items`, `Total`, `Offset`, `Limit`, `HasMore`).
- **`ListOptions`**: Listing request parameters (Path, Offset, Limit, SortField, SortOrder).
- **`SearchOptions`**: Search request parameters (Root, Query, MaxResults).
- **`SearchResult`**: Single search match entry (Path, Name, Type, Size, Modified, Line, LineText).
- **`RecentFile`**: Database recent file entity (ID, Path, FileType, OpenedAt).
- **`GitInfo`**: Git repository status response (IsRepo, Branch, Dirty, Clean).
- **`Event`**: WebSocket event notification payload (Type, Path, Timestamp).
