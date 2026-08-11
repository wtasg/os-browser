# Step 06 Execution Log: Disk Provider

Status: **Complete** — Date: 2026-08-10

## Why This Step Exists

The Disk view (plan §45) needs read-only storage information for the current system, and plan §24 mandates that platform specifics hide behind a neutral interface. This step builds the Linux implementation (`/proc` + `statfs` + `/sys`) behind a `Provider` interface, with the pseudo-filesystem filtering and parsing logic extracted into testable helpers, since spinning up real mounted volumes in tests is impractical (§6 task 4).

## What Changed (see git log for the diff)

- `src/server/disk/provider.go` (new): `Provider` interface (`ListDisks`) + `Disk` struct (exactly the §6 fields) with JSON tags for the API layer.
- `src/server/disk/linux_provider.go` (new): `LinuxProvider` (`New`, `ListDisks`), `mountEntry`, `parseMounts`, `unescapeMountField`/`parseOctal`, `diskFromMount`, `removableBlock`/`baseBlockDevice`/`allDigits`, `skipFilesystems` set, `statfsDefault`.
- `src/server/disk/linux_provider_test.go` (new): 9 test functions.

## The WHY Behind Each Decision

1. **`/proc/self/mounts` over `/proc/mounts`.** The `self` variant reflects the current mount namespace exactly — the correct semantics when the binary is (or will be) running in a container. Same data in the common case, but namespace-correct by construction.

2. **The parser decodes octal escapes instead of relying on split-on-space.** `/proc` fields escape spaces/tabs/backslashes/newlines as `\040 \011 \134 \012`. Splitting on raw spaces alone is wrong the moment any mountpoint contains a space (`/media/My Drive`); the parser must split then unescape, or the escape decode corrupts the split. I initially wrote a char-scanning splitter that tried to keep backslash-escapes together — that doubled every backslash in an octal sequence — and replaced it with plain `strings.Split(line, " ")` + per-field `unescapeMountField`. This works because the kernel always encodes embedded spaces as `\040` (a literal space never appears in a field), so field boundaries are unambiguous single spaces.

3. **`statfs` computation is a pure function.** `diskFromMount(mountEntry, Statfs_t, bool) Disk` takes the syscall result and returns the Disk — testable with a hand-built `Statfs_t` and no real mounts. `bsize` is cast from `int64` to `uint64` before multiplying (field type differs on the platform). `Used = (Blocks-Bfree)*Bsize` (matches `df`), `Available = Bavail*Bsize` (unprivileged free space, what `df`/users actually see), `Total = Blocks*Bsize`, `UsagePercent = Used/Total*100` clamped to `[0,100]` for degenerate statfs values.

4. **`ReadOnly` comes from the mount *options*, not the device.** The `ro` flag lives in the options field (mutable via `remount`), so `contains(options, "ro")` — the same `contains` helper as the fs package's `paginate`-era pattern. `ro,noatime` must yield `true` (tested), and the "rw" default must yield `false`.

5. **The skip set is an explicit denylist of pseudo/synthetic filesystems, and only that.** `proc`, `sysfs`, `devtmpfs`, `devpts`, `tmpfs`, `ramfs`, `cgroup`, `cgroup2`, debug/trace/config/pstore/securityfs, `mqueue`, `bpf`, `autofs`, `rpc_pipefs`, `efivarfs`, `nsfs`, `binfmt_misc` — every entry is a mount that has no real backing store. Everything else (ext4, xfs, btrfs, vfat, squashfs snaps, real FUSE) is *kept*, because plan §41 says represent real state without inventing values: hiding user data-mounts would be inventing absence. `gvfsd-fuse` earns a place only because it reports `total=0` (pure noise) — discovered by probing the real system, not guessed.

6. **Removable is derived from sysfs, with unknown → false (plan §41).** `/sys/block/<name>/removable` is the authoritative, unprivileged source (`1` = removable). The `p<digits>` partition heuristic (`nvme0n1p2` → `nvme0n1`, `mmcblk0p1` → `mmcblk0`, `loop0p1` → `loop0`) only runs as a *fallback candidate* after the exact device name is tried, so a mangled guess is harmless. My first attempt — `TrimRight(digits)` then blind `TrimSuffix("p")` — stripped the trailing `p` from `loop0` → `loop` → `loo`; the current version only treats `p<digits>` as a partition marker when a digit precedes the `p`. A device without a sysfs entry, or not under `/dev/`, is simply not removable: unknown state is reported as `false`, never fabricated.

7. **`LinuxProvider` is constructor-injected for the three touch points.** `mountsPath`, `sysBlockDir`, and a `statfs func(path) (Statfs_t, error)` (defaulting to `syscall.Statfs`) let `ListDisks` itself be tested end-to-end against a fixture `/proc` file with a fake statfs — no real mounts needed, while `New()` gives production defaults.

8. **Individual mount failures are skipped, not fatal.** A mountpoint that vanishes between reading `/proc` and calling `statfs` (or is in a namespace we can't reach) drops that entry; the list still returns. Only the two structural failures — `ctx` cancelled and the mounts file missing/unparseable — propagate. This keeps `ListDisks` resilient in exactly the way a status view must be.

9. **Results are sorted by mountpoint.** Stable, deterministic output for tests, the API, and the UI; the kernel's mount order is an implementation detail.

10. **JSON tags on `Disk` now, not at the API step.** The struct is the wire contract (plan §6 defines its fields); tagging here means step 10 marshals it directly without a mapping type.

## Verification

- `go vet ./...` — clean.
- `go test ./src/server/...` — pass (disk 9 tests + config 7 + filesystem 27).
- Live probe on this machine (temporary `cmd/diskprobe`, removed after): output matches `df` — root ext4 69.6% used, `/boot`, `/boot/efi`, squashfs snaps `ro=true`, NVMe/LVM partitions `rm=false`, `tmpfs`/`proc`/`sysfs`/`gvfsd-fuse` absent after adding `fuse.gvfsd-fuse` to the skip set.
- `go build ./...` — pass; `server.exe` removed after build.

## Notes for Next Steps

- API mapping (step 10): `GET /api/disk` → `disk.Provider.ListDisks(ctx)`; the `Disk` struct serializes as-is. Mountpoint-based sorting is already stable for the UI.
- Squashfs snap mounts are legitimately visible; if the UI wants to fold them under a "snaps" group later, that's a presentation concern, not a provider change.
- `skipFilesystems` is package-level; if plan §38-style config-driven filtering is wanted later, it's the one list to lift into options.
