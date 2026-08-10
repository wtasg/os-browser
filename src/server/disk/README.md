# Server Disk Package (`src/server/disk/`)

This package provides system disk and partition information interfaces and Linux implementations.

---

## Provider Specification

- **Interface (`disk.go`)**:

  ```go
  type Provider interface {
      ListDisks(ctx context.Context) ([]Disk, error)
  }
  ```

- **Linux Implementation (`linux.go`)**:
  - Reads Linux mount information from `/proc/mounts` or `/etc/mtab`.
  - Executes `syscall.Statfs` on active mount points to retrieve total capacity, used space, available bytes, and read-only flags.
  - Queries sysfs (`/sys/block/`) to identify removable storage media (USB flash drives, SD cards).
  - Handles missing or unreadable system mounts gracefully without throwing runtime crashes.
