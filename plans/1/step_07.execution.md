# Step 07 Execution Log: Network Provider

Status: **Complete** — Date: 2026-08-10

## Why This Step Exists

The Network view (plan §45) needs four read-only capabilities — interfaces, active connections, Bluetooth, USB — and §16 requires them behind a platform-neutral interface, representing unavailable information as empty rather than inventing values (§16, §41: Bluetooth absence must never break health). Like step 06, this isolates every OS touchpoint behind injectable seams so parsers are fixture-testable, and it deliberately avoids all mutating and privileged operations (§16 "without elevated privileges").

## What Changed (see git log for the diff)

- `src/server/network/provider.go` (new): `Provider` interface (`Interfaces`, `Connections`, `Bluetooth`, `USB`) + `NetworkInterface`, `NetworkConnection`, `BluetoothDevice`, `USBDevice` types (JSON-tagged).
- `src/server/network/linux_provider.go` (new): `LinuxProvider` (`New`, four methods), `interfaceInfo`, `classifyInterface`, `wirelessInterface`, `connectionsFromIfaces`, `primaryAddress`, `readBluetooth`, `readUSB`, `parseWireless`/`readWireless`, `wirelessStatus`, `compareNumeric`.
- `src/server/network/linux_provider_test.go` (new): 11 test functions.

## The WHY Behind Each Decision

1. **Addresses come from `iface.Addrs()` per interface, not the global `InterfaceAddrs()`.** The global call returns a flat `[]Addr` with no interface index — associating them requires fragile matching. Each `net.Interface` already carries its own addresses. Per-interface failures are ignored (`addrs, _`); a single bad interface must not blank the whole list.

2. **Wi-Fi detection is sysfs-based, not guessed.** An interface is `Wireless` iff `/sys/class/net/<name>/wireless` exists — the kernel's own marker. `Type` (loopback/wireless/ethernet/virtual) then composes flags + this marker + a name-prefix list for the virtual bridge/veth/docker family. The name heuristics are a *classification*, clearly best-effort, and only used when no kernel signal exists.

3. **`/proc/net/wireless` parsing extracts only what the format guarantees.** The regex matches `name: status link. level. noise` and records `Status` (hex), `Link`, `Level`, `Noise`. Signal = `Level` (dBm); `SignalAvailable` exists precisely because a bare `0` is ambiguous (real 0 dBm vs unknown) and §16 forbids inventing values. Header/garbage lines are skipped silently.

4. **Wi-Fi `Connected` = status-bit OR has a global IP — and this was forced by reality.** On this machine `/proc/net/wireless` reports status `0000` (bit-0 = associated is 0) yet `wlp0s20f3` holds `192.168.1.75`. Status alone would claim "disconnected" for an actively-DHCP'd link. The OR with "has a non-loopback, non-link-local IPv4" is derived from real state (you have an IP ⇒ you're on a network), not fabricated. `Signal` still comes only from the wireless file.

5. **Connections are derived, and loopback is excluded.** Without privileges/D-Bus, "connections" honestly equals "up non-loopback interfaces with an address". Each becomes a `NetworkConnection` (type, primary address, `status:"connected"`, empty peer — no ARP data without root). `primaryAddress` prefers a global IPv4, then global IPv6, then anything; loopback was excluded after the live probe showed a `loopback ::1 connected` entry that is noise, not a network link.

6. **Bluetooth is pure sysfs, empty on absence.** Adaptors are `hciN` entries under `/sys/class/bluetooth`; devices are sub-directories whose names contain `:` (BR/EDR MACs like `AA:BB:CC:DD:EE:FF` or LE handles like `hci0:42`) — the `:` filter is what separates real device dirs from the `device`/`power`/`rfkillN`/`subsystem` noise without relying on dir-type. `Connected` stays `false`: the kernel does not expose connection state in sysfs, and D-Bus is out of scope, so per §16 the field is unknown→false. A missing `/sys/class/bluetooth` returns `nil, nil` — the exact §41 behaviour.

7. **USB detection = "has `idVendor` + `idProduct`", skipping root hubs.** The classic sysfs trap surfaced here: **every entry under `/sys/bus/usb/devices` is a *symlink*, so `DirEntry.IsDir()` is `false` for all of them** — my first version silently returned zero devices on the live probe. The fix drops the dir-type check entirely: the kernel's `idVendor`/`idProduct` file presence *is* the "real device" predicate, and the `^usb[0-9]+$` regex removes the Linux-Foundation root hubs. Interface subdirs (`1-1:1.0`) have no IDs and fall out naturally. A symlinked fixture entry locks the regression in the test.

8. **Sysfs files read with `strings.TrimSpace`; missing files are empty strings.** Sysfs text files carry trailing newlines; `manufacturer`/`product` can be absent (probe showed Intel/Synaptics devices with no strings) — "where discoverable" (§16) means those fields are simply empty, and that's the honest rendering.

9. **Deterministic ordering everywhere.** Interfaces and connections sort by name/type+address, USB devices by numeric `busnum`/`devnum` (string-compare puts `"9"` before `"2"`; `compareNumeric` fixes that), Bluetooth by adapter+address. Stable output for tests, API, and the UI.

10. **`LinuxProvider` keeps the step-06 injection pattern** — `sysClassNet`, `sysClassBluetooth`, `sysBusUSB`, `wirelessPath`, and `ifaces` are all overrideable fields, so every subsystem's parser is tested against fixtures and the whole provider is testable without touching real hardware.

## Verification

- `go vet ./...` — clean.
- `go test ./src/server/network/` — 11 tests pass; full `go test ./src/server/...` — 58 tests pass (config 7, disk 9, filesystem 27, network 11).
- Live probe on this machine (temporary `cmd/netprobe`, removed after): wifi iface reports `wireless=true connected=true signal=-40` with `192.168.1.75`; connections exclude loopback and include the wireless link; Bluetooth returns 0 (no devices — no error); USB lists Logitech `USB Receiver`, Chicony `FJ Camera`, plus Intel/Synaptics devices with honest empty vendor/name.
- `go build ./...` — pass; `server.exe` removed after build.

## Notes for Next Steps

- API mapping (step 10): `GET /api/network/interfaces`, `/api/network/connections`, `/api/network/bluetooth`, `/api/network/usb` → the four `Provider` methods; structs serialize as-is.
- The BT `Connected` field and SSID stay empty/`false` until a D-Bus integration is justified; the UI must render "unknown" for those, not "no".
- `classifyInterface`'s name-prefix list and `skipFilesystems` (step 06) are the two places a future config-driven tuning pass would touch.
