# Server Network Package (`src/server/network/`)

This package provides Linux network interfaces, Wi-Fi networks, Bluetooth adapters, and USB device inspection capabilities.

---

## Provider Specification

- **Interface (`network.go`)**:
  ```go
  type Provider interface {
      Interfaces(ctx context.Context) ([]NetworkInterface, error)
      Connections(ctx context.Context) ([]NetworkConnection, error)
      Bluetooth(ctx context.Context) ([]BluetoothDevice, error)
      USB(ctx context.Context) ([]USBDevice, error)
  }
  ```

- **Linux Implementation (`linux.go` / `linux_provider.go`)**:
  - **Interfaces**: Reads network interfaces via `net.Interfaces()`, extracting MAC addresses, IPv4/IPv6 address lists, and operational flags (Up/Down).
  - **Wi-Fi**: Queries `/sys/class/net/` and Linux wireless sysfs/procfs attributes to detect wireless interfaces, connection state, SSID, and signal strength (dBm).
  - **Bluetooth**: Scans `/sys/class/bluetooth/` or Linux Bluetooth subsystem paths to inspect adapters and connected Bluetooth peripherals.
  - **USB Devices**: Inspects `/sys/bus/usb/devices/` to enumerate connected USB peripherals (bus, device ID, product name, vendor).
  - **Wire Safety**: Guarantees non-nil slices (`[]`) are returned for missing or unconfigured subsystems so API endpoints marshal JSON arrays rather than `null`.
