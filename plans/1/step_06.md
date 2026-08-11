# Step 06: Disk Provider

## Objective

Implement the Linux disk/filesystem information provider behind a platform-neutral interface.

## References

- plan.md: §6 (Disk Information), §24 (Platform Architecture), §45 (Network and Disk Views)

## Prerequisites

- plans/step_03.md (filesystem root concept), plans/step_02.md (config)

## Tasks

1. Define the interface + types in `src/server/disk/provider.go`:
   ```go
   type Provider interface {
       ListDisks(ctx context.Context) ([]Disk, error)
   }

   type Disk struct {
       Device          string
       MountPoint      string
       Filesystem      string
       TotalBytes      uint64
       UsedBytes       uint64
       AvailableBytes  uint64
       UsagePercent    float64
       ReadOnly        bool
       Removable       bool
   }
   ```

2. Implement `src/server/disk/linux_provider.go`:
   - Read `/proc/mounts` (or `/proc/self/mounts`) for device/mountpoint/filesystem/read-only.
   - Obtain capacity via `statfs` (use `syscall.Statfs` or `golang.org/x/sys/unix`).
   - Compute used/available/usage percent.
   - Determine removable state where reasonably available (e.g., device path hints); represent unknown as false/null, do not invent values.
   - Skip pseudo/synthetic filesystems (`proc`, `sysfs`, `devtmpfs`, `cgroup`, etc.) unless useful — keep the list practical.

3. No elevated privileges: only read-only OS introspection.

4. Tests using a temp dir mounted view is impractical — instead test parsing helpers (`/proc/mounts` line parsing, statfs field computation) with fixtures.

## Acceptance Criteria

- `ListDisks` returns structured disk information for the current system.
- Implementation is confined to Linux-specific files behind the interface.
- No write operations are performed.
- Parsing helpers are unit-tested.
