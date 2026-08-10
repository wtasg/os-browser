package models

// Event is the WebSocket envelope delivered to connected clients (plan.md §22).
type Event struct {
	Type string `json:"type"`
	Path string `json:"path,omitempty"`
}

// Event type identifiers shared by the WebSocket hub, watchers, and pollers.
const (
	EventFilesystemChanged = "filesystem.changed"
	EventDiskChanged       = "disk.changed"
	EventNetworkChanged    = "network.changed"
	EventUSBChanged        = "usb.changed"
	EventBluetoothChanged  = "bluetooth.changed"
)
