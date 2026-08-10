package network

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseWireless(t *testing.T) {
	fixture := strings.Join([]string{
		"Inter-| sta-|   Quality        |   Discarded packets               | Missed | WE",
		" face | tus | link level noise |  nwid  crypt   frag  retry   misc | beacon | 22",
		"wlan0: 0000   70.  -39.  -256        0      0      0      0      0        0",
		"wlp2s0: 0004   54.  -47.  -256        0      0      0      0      0        0",
		"garbage line",
		"",
	}, "\n")

	statuses, err := parseWireless(strings.NewReader(fixture))
	if err != nil {
		t.Fatalf("parseWireless: %v", err)
	}

	if got := statuses["wlan0"].Status; got != 0 {
		t.Errorf("wlan0 status = %v, want 0 (disconnected)", got)
	}
	if got := statuses["wlan0"].Level; got != -39 {
		t.Errorf("wlan0 level = %v, want -39", got)
	}
	if got := statuses["wlp2s0"].Status; got != 4 {
		t.Errorf("wlp2s0 status = %v, want 4 (connected)", got)
	}
	if got := statuses["wlp2s0"].Link; got != 54 {
		t.Errorf("wlp2s0 link = %v, want 54", got)
	}
	if _, ok := statuses["wlan9"]; ok {
		t.Error("garbage line produced a status entry")
	}
}

func TestInterfaceInfo(t *testing.T) {
	sysClassNet := t.TempDir()
	iface := net.Interface{
		Index:        1,
		MTU:          1500,
		Name:         "enp0s3",
		HardwareAddr: net.HardwareAddr{0x08, 0x00, 0x27, 0xaa, 0xbb, 0xcc},
		Flags:        net.FlagUp | net.FlagBroadcast | net.FlagMulticast,
	}
	addrs := []net.Addr{
		&net.IPNet{IP: net.ParseIP("192.168.1.5"), Mask: net.CIDRMask(24, 32)},
		&net.IPNet{IP: net.ParseIP("fe80::1"), Mask: net.CIDRMask(64, 128)},
		&net.IPNet{IP: net.ParseIP("2001:db8::7"), Mask: net.CIDRMask(64, 128)},
	}

	info := interfaceInfo(iface, addrs, nil, sysClassNet)

	if info.Name != "enp0s3" {
		t.Errorf("Name = %q", info.Name)
	}
	if info.HardwareAddress != "08:00:27:aa:bb:cc" {
		t.Errorf("MAC = %q", info.HardwareAddress)
	}
	if !info.Up {
		t.Error("Up = false")
	}
	if info.Type != "ethernet" {
		t.Errorf("Type = %q, want ethernet", info.Type)
	}
	if info.Wireless {
		t.Error("Wireless = true for plain ethernet")
	}
	if len(info.IPv4) != 1 || info.IPv4[0] != "192.168.1.5" {
		t.Errorf("IPv4 = %v", info.IPv4)
	}
	if len(info.IPv6) != 2 {
		t.Errorf("IPv6 = %v, want 2", info.IPv6)
	}
	if info.Connected || info.SignalAvailable {
		t.Error("wifi fields set for non-wireless interface")
	}
}

func TestInterfaceInfoWireless(t *testing.T) {
	sysClassNet := t.TempDir()
	if err := os.MkdirAll(filepath.Join(sysClassNet, "wlp0s1", "wireless"), 0o755); err != nil {
		t.Fatal(err)
	}
	iface := net.Interface{Index: 2, Name: "wlp0s1", HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}}
	wifi := map[string]wirelessStatus{"wlp0s1": {Status: 4, Link: 54, Level: -47, Noise: -256}}

	info := interfaceInfo(iface, nil, wifi, sysClassNet)

	if !info.Wireless {
		t.Error("Wireless = false for iface with /sys/class/net/<name>/wireless")
	}
	if info.Type != "wireless" {
		t.Errorf("Type = %q, want wireless", info.Type)
	}
	if !info.Connected {
		t.Error("Connected = false for status 4")
	}
	if info.Signal != -47 {
		t.Errorf("Signal = %d, want -47", info.Signal)
	}
	if !info.SignalAvailable {
		t.Error("SignalAvailable = false")
	}
}

func TestClassifyVirtual(t *testing.T) {
	sysClassNet := t.TempDir()
	for _, name := range []string{"docker0", "vethabc", "br-4ab902eb", "lo"} {
		iface := net.Interface{Name: name}
		want := "virtual"
		if name == "lo" {
			iface.Flags = net.FlagLoopback
			want = "loopback"
		}
		if got := classifyInterface(iface, sysClassNet); got != want {
			t.Errorf("classifyInterface(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestConnectionsFromIfaces(t *testing.T) {
	lo, err := net.InterfaceByIndex(1)
	if err != nil {
		t.Skipf("no loopback interface: %v", err)
	}
	conns := connectionsFromIfaces([]net.Interface{*lo}, nil, t.TempDir())

	for _, c := range conns {
		if c.Type == "loopback" {
			t.Error("loopback should be excluded from connections")
		}
	}
}

func TestPrimaryAddress(t *testing.T) {
	addrs := []net.Addr{
		&net.IPNet{IP: net.ParseIP("127.0.0.1"), Mask: net.CIDRMask(8, 32)},
		&net.IPNet{IP: net.ParseIP("fe80::1"), Mask: net.CIDRMask(64, 128)},
	}
	if got := primaryAddress(addrs); got != "127.0.0.1" {
		t.Errorf("primaryAddress(loopback) = %q", got)
	}

	addrs = []net.Addr{
		&net.IPNet{IP: net.ParseIP("fe80::1"), Mask: net.CIDRMask(64, 128)},
		&net.IPNet{IP: net.ParseIP("2001:db8::7"), Mask: net.CIDRMask(64, 128)},
	}
	if got := primaryAddress(addrs); got != "2001:db8::7" {
		t.Errorf("primaryAddress(global v6) = %q, want 2001:db8::7", got)
	}

	if got := primaryAddress(nil); got != "" {
		t.Errorf("primaryAddress(nil) = %q, want empty", got)
	}
}

func TestReadBluetooth(t *testing.T) {
	root := t.TempDir()
	hci := filepath.Join(root, "hci0")
	if err := os.MkdirAll(filepath.Join(hci, "AA:BB:CC:DD:EE:FF"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(hci, "hci0:42"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(hci, "power"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(hci, "rfkill0"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hci, "AA:BB:CC:DD:EE:FF", "name"), []byte("My Headphones\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "not-an-adapter"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	devices, err := readBluetooth(root)
	if err != nil {
		t.Fatalf("readBluetooth: %v", err)
	}
	if len(devices) != 2 {
		t.Fatalf("got %d devices, want 2", len(devices))
	}
	if devices[0].Adapter != "hci0" {
		t.Errorf("device 0 adapter = %q", devices[0].Adapter)
	}
	if devices[0].Name != "My Headphones" {
		t.Errorf("device 0 name = %q", devices[0].Name)
	}
	if devices[0].Connected {
		t.Error("device 0 Connected = true, want false (not exposed by sysfs)")
	}
}

func TestReadBluetoothMissing(t *testing.T) {
	devices, err := readBluetooth(filepath.Join(t.TempDir(), "missing"))
	if err != nil {
		t.Fatalf("readBluetooth(missing): %v", err)
	}
	if devices != nil {
		t.Error("expected nil devices for missing subsystem")
	}
}

func TestReadUSB(t *testing.T) {
	root := t.TempDir()

	mkDeviceAt := func(dir, vendor, product, bus, dev, manufacturer, prodname string) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		write := func(fn, val string) {
			if val == "" {
				return
			}
			if err := os.WriteFile(filepath.Join(dir, fn), []byte(val+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("idVendor", vendor)
		write("idProduct", product)
		write("busnum", bus)
		write("devnum", dev)
		write("manufacturer", manufacturer)
		write("product", prodname)
	}
	mkDevice := func(name, vendor, product string) {
		mkDeviceAt(filepath.Join(root, name), vendor, product, "", "", "", "")
	}

	mkDevice("usb1", "1d6b", "0002")
	mkDevice("1-1", "046d", "c52b")
	if err := os.WriteFile(filepath.Join(root, "1-1", "busnum"), []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "1-1", "devnum"), []byte("2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "1-1", "manufacturer"), []byte("Logitech\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "1-1", "product"), []byte("USB Receiver\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mkDevice("1-1:1.0", "", "")

	realDir := filepath.Join(t.TempDir(), "1-2")
	mkDeviceAt(realDir, "1234", "5678", "1", "9", "Acme", "Widget")
	if err := os.Symlink(realDir, filepath.Join(root, "1-2")); err != nil {
		t.Fatal(err)
	}

	devices, err := readUSB(root)
	if err != nil {
		t.Fatalf("readUSB: %v", err)
	}
	if len(devices) != 2 {
		t.Fatalf("got %d devices, want 2 (symlink entries included; root hub and interface dirs skipped)", len(devices))
	}
	d := devices[0]
	if d.Bus != "1" || d.Device != "2" {
		t.Errorf("bus/dev = %q/%q, want 1/2", d.Bus, d.Device)
	}
	if d.Name != "USB Receiver" {
		t.Errorf("name = %q", d.Name)
	}
	if d.Vendor != "Logitech" {
		t.Errorf("vendor = %q", d.Vendor)
	}
	if got := devices[1]; got.Bus != "1" || got.Device != "9" || got.Vendor != "Acme" {
		t.Errorf("symlinked device = %+v, want bus 1 dev 9 vendor Acme", got)
	}
}

func TestReadUSBMissing(t *testing.T) {
	devices, err := readUSB(filepath.Join(t.TempDir(), "missing"))
	if err != nil {
		t.Fatalf("readUSB(missing): %v", err)
	}
	if devices != nil {
		t.Error("expected nil devices for missing subsystem")
	}
}

func TestProviderMissingSubsystemsReturnEmpty(t *testing.T) {
	p := &LinuxProvider{
		sysClassNet:       filepath.Join(t.TempDir(), "missing"),
		sysClassBluetooth: filepath.Join(t.TempDir(), "missing"),
		sysBusUSB:         filepath.Join(t.TempDir(), "missing"),
		wirelessPath:      filepath.Join(t.TempDir(), "missing"),
	}
	if bt, err := p.Bluetooth(context.Background()); err != nil || bt != nil {
		t.Errorf("Bluetooth = %v, %v; want nil, nil", bt, err)
	}
	if usb, err := p.USB(context.Background()); err != nil || usb != nil {
		t.Errorf("USB = %v, %v; want nil, nil", usb, err)
	}
	if ctx, cancel := context.WithCancel(context.Background()); cancel != nil {
		cancel()
		if _, err := p.Bluetooth(ctx); err == nil {
			t.Error("Bluetooth with cancelled ctx: expected error")
		}
	}
}
