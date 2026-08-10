package websocket

import (
	"context"
	"log/slog"
	"reflect"
	"time"

	"github.com/wtasg/os-browser/src/server/disk"
	"github.com/wtasg/os-browser/src/server/models"
	"github.com/wtasg/os-browser/src/server/network"
)

// Poller periodically samples the platform providers and broadcasts a
// *.changed event only when the observed state actually differs from the
// previous sample. A subsystem that errors or is unavailable is skipped and
// never takes the bus down (plan.md §22: optional; must not break).
type Poller struct {
	hub      *Hub
	disks    disk.Provider
	network  network.Provider
	interval time.Duration
	logger   *slog.Logger

	lastDisks     []disk.Disk
	lastIfaces    []network.NetworkInterface
	lastUSB       []network.USBDevice
	lastBluetooth []network.BluetoothDevice
}

func NewPoller(hub *Hub, disks disk.Provider, netw network.Provider, interval time.Duration, logger *slog.Logger) *Poller {
	if hub == nil {
		return nil
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Poller{
		hub:      hub,
		disks:    disks,
		network:  netw,
		interval: interval,
		logger:   logger,
	}
}

// Run polls until the context is cancelled. The first poll happens
// immediately so current state is available without waiting a full interval.
func (p *Poller) Run(ctx context.Context) {
	p.poll(ctx)
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.poll(ctx)
		}
	}
}

func (p *Poller) poll(ctx context.Context) {
	p.pollDisks(ctx)
	p.pollNetwork(ctx)
}

func (p *Poller) pollDisks(ctx context.Context) {
	if p.disks == nil {
		return
	}
	disks, err := p.disks.ListDisks(ctx)
	if err != nil {
		p.logger.Debug("disk poll failed", "error", err)
		return
	}
	if reflect.DeepEqual(disks, p.lastDisks) {
		return
	}
	p.lastDisks = disks
	p.hub.Broadcast(models.Event{Type: models.EventDiskChanged})
}

func (p *Poller) pollNetwork(ctx context.Context) {
	if p.network == nil {
		return
	}
	ifaces, err := p.network.Interfaces(ctx)
	if err != nil {
		p.logger.Debug("network poll failed", "error", err)
		return
	}
	if !reflect.DeepEqual(ifaces, p.lastIfaces) {
		p.lastIfaces = ifaces
		p.hub.Broadcast(models.Event{Type: models.EventNetworkChanged})
	}

	usb, err := p.network.USB(ctx)
	if err != nil {
		p.logger.Debug("usb poll failed", "error", err)
	} else if !reflect.DeepEqual(usb, p.lastUSB) {
		p.lastUSB = usb
		p.hub.Broadcast(models.Event{Type: models.EventUSBChanged})
	}

	bt, err := p.network.Bluetooth(ctx)
	if err != nil {
		p.logger.Debug("bluetooth poll failed", "error", err)
	} else if !reflect.DeepEqual(bt, p.lastBluetooth) {
		p.lastBluetooth = bt
		p.hub.Broadcast(models.Event{Type: models.EventBluetoothChanged})
	}
}
