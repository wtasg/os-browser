# Step 07: Network Provider

## Objective

Implement the Linux network/device information provider behind a platform-neutral interface.

## References

- plan.md: §16 (Network Information), §24 (Platform Architecture), §45 (Network and Disk Views)

## Prerequisites

- plans/step_02.md (config)

## Tasks

1. Define the interface + types in `src/server/network/provider.go`:
   ```go
   type Provider interface {
       Interfaces(ctx context.Context) ([]NetworkInterface, error)
       Connections(ctx context.Context) ([]NetworkConnection, error)
       Bluetooth(ctx context.Context) ([]BluetoothDevice, error)
       USB(ctx context.Context) ([]USBDevice, error)
   }
   ```
   Types:
   - `NetworkInterface`: name, MAC, IPv4/IPv6 addresses, state (up/down), link info, Wi-Fi fields (SSID, connected, signal) where available.
   - `NetworkConnection`: type, address, status, peer where available.
   - `BluetoothDevice`: adapter, name, address, connected state.
   - `USBDevice`: bus/device IDs, name, vendor where discoverable.

2. Implement `src/server/network/linux_provider.go`:
   - Interfaces from `net.Interfaces()` + `net.InterfaceAddrs()`.
   - Wi-Fi/SSID: read from `/proc/net/wireless` or `/sys/class/net/<iface>/wireless` where available; otherwise leave empty — never invent values.
   - Bluetooth: parse `/sys/class/bluetooth` (adapters/devices) and/or use `bluetoothctl`-style reads only if read-only and safe; represent unavailability as empty, never block the app.
   - USB: parse `/sys/bus/usb/devices` descriptors read-only.
   - No elevated privileges; no mutating calls (no `iw dev connect`, no `bluetoothctl connect`, etc.).

3. Unavailable subsystems must return empty data + nil (or clean errors), never crash. plan.md §41 (health) must not fail because Bluetooth is unavailable.

4. Tests for parsers (sysfs/proc parsing) with fixtures.

## Acceptance Criteria

- `Interfaces`, `Connections`, `Bluetooth`, `USB` return structured data or clean empties.
- All reads are read-only system introspection.
- Missing subsystems do not error the whole provider.
- Parsing helpers are unit-tested.
