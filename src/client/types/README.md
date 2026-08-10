# Frontend TypeScript Types (`src/client/types/`)

This directory contains TypeScript interface declarations and type aliases that mirror backend domain models and API wire formats (`src/client/types/index.ts`).

---

## Core Type Interfaces

- **`EntryType`**: `'directory' | 'file' | 'symlink' | 'special'`
- **`FileInfo`**: Represents a file or directory entry (Name, Path, Type, Size, Modified ISO timestamp, optional Created timestamp, Symlink Target, Direct Children Count).
- **`ListResponse`**: Backend `/api/filesystem/list` JSON envelope containing `items: FileInfo[]`, `total`, `offset`, `limit`, and `has_more`.
- **`Disk`**: Represents a system disk partition (Device, MountPoint, Filesystem, TotalBytes, UsedBytes, AvailableBytes, UsagePercent, ReadOnly, Removable, RootRelativePath).
- **`NetworkInterface`**: Represents a network interface (Name, Type, MAC, IPv4[], IPv6[], Up, Wireless, Connected, SSID, SignalAvailable, SignalDBm).
- **`BluetoothDevice`**: Represents a Bluetooth adapter or connected device (Adapter, Name, Address, Connected).
- **`USBDevice`**: Represents a USB device (Bus, Device, Name, Vendor).
- **`GitInfo`**: Represents Git repository status (`is_repo`, `branch`, `dirty`, `clean`).
- **`RecentFile`**: Represents a PostgreSQL-backed recent file record (`id`, `path`, `file_type`, `opened_at`).
- **`SearchResult`**: Represents a search match entry (Path, Name, Type, Size, Modified, Line, LineText).
- **`EventMessage`**: Represents a WebSocket broadcast message payload (`type`, `path`, `timestamp`).
