package websocket

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/wtasg/os-browser/src/server/disk"
	"github.com/wtasg/os-browser/src/server/models"
	"github.com/wtasg/os-browser/src/server/network"
)

type pollerDisk struct {
	disks []disk.Disk
	err   error
}

func (p *pollerDisk) ListDisks(_ context.Context) ([]disk.Disk, error) {
	return p.disks, p.err
}

type pollerNetwork struct {
	ifaces []network.NetworkInterface
	usb    []network.USBDevice
	bt     []network.BluetoothDevice
	err    error
}

func (p *pollerNetwork) Interfaces(_ context.Context) ([]network.NetworkInterface, error) {
	return p.ifaces, p.err
}

func (p *pollerNetwork) Connections(_ context.Context) ([]network.NetworkConnection, error) {
	return nil, p.err
}

func (p *pollerNetwork) Bluetooth(_ context.Context) ([]network.BluetoothDevice, error) {
	return p.bt, p.err
}

func (p *pollerNetwork) USB(_ context.Context) ([]network.USBDevice, error) {
	return p.usb, p.err
}

func startPoller(hub *Hub, pd *pollerDisk, pn *pollerNetwork) (context.CancelFunc, *httptest.Server) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ServeWS(hub, discardLogger(), nil, w, r)
	})
	ts := httptest.NewServer(mux)

	p := NewPoller(hub, pd, pn, 20*time.Millisecond, nil)
	ctx, cancel := context.WithCancel(context.Background())
	go p.Run(ctx)
	return cancel, ts
}

// expectEventType reads events until one of the wanted type arrives.
func expectEventType(t *testing.T, conn *websocket.Conn, want string) {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		ev := readEvent(t, conn)
		if ev.Type == want {
			return
		}
	}
}

func TestPollerBroadcastsOnChangeAndDedupes(t *testing.T) {
	hub := NewHub(nil)
	pd := &pollerDisk{}
	pn := &pollerNetwork{}
	cancel, ts := startPoller(hub, pd, pn)
	defer cancel()

	conn := dial(t, wsURL(ts), nil)
	waitFor(t, func() bool { return hub.ClientCount() == 1 }, "client should register")

	pd.disks = []disk.Disk{{Device: "/dev/sda1", MountPoint: "/home/user"}}
	expectEventType(t, conn, models.EventDiskChanged)

	// State unchanged: no further event should arrive in a quiet window.
	_ = conn.SetReadDeadline(time.Now().Add(250 * time.Millisecond))
	if _, _, err := conn.ReadMessage(); err == nil {
		t.Error("unexpected event when state did not change")
	}
}

func TestPollerSurvivesUnavailableSubsystem(t *testing.T) {
	hub := NewHub(nil)
	pd := &pollerDisk{err: errors.New("disk probe failed")}
	pn := &pollerNetwork{err: errors.New("network probe failed")}
	cancel, ts := startPoller(hub, pd, pn)
	defer cancel()

	conn := dial(t, wsURL(ts), nil)
	waitFor(t, func() bool { return hub.ClientCount() == 1 }, "client should register")

	// Several poll cycles with everything erroring must produce no events and
	// no panic.
	_ = conn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	if _, _, err := conn.ReadMessage(); err == nil {
		t.Error("unexpected event from unavailable subsystem")
	}
}

func TestPollerEmitsUSBAndBluetooth(t *testing.T) {
	hub := NewHub(nil)
	pd := &pollerDisk{}
	pn := &pollerNetwork{}
	cancel, ts := startPoller(hub, pd, pn)
	defer cancel()

	conn := dial(t, wsURL(ts), nil)
	waitFor(t, func() bool { return hub.ClientCount() == 1 }, "client should register")

	// State changes after the initial poll so dedupe does not swallow them.
	pn.usb = []network.USBDevice{{Bus: "1", Device: "2", Name: "Keyboard"}}
	pn.bt = []network.BluetoothDevice{{Name: "Speaker"}}

	expectEventType(t, conn, models.EventUSBChanged)
	expectEventType(t, conn, models.EventBluetoothChanged)
}
