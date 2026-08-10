package network

import (
	"bufio"
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type LinuxProvider struct {
	sysClassNet       string
	sysClassBluetooth string
	sysBusUSB         string
	wirelessPath      string
	ifaces            func() ([]net.Interface, error)
}

func New() *LinuxProvider {
	return &LinuxProvider{
		sysClassNet:       "/sys/class/net",
		sysClassBluetooth: "/sys/class/bluetooth",
		sysBusUSB:         "/sys/bus/usb/devices",
		wirelessPath:      "/proc/net/wireless",
		ifaces:            net.Interfaces,
	}
}

func (p *LinuxProvider) Interfaces(ctx context.Context) ([]NetworkInterface, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ifaces, err := p.ifaces()
	if err != nil {
		return nil, err
	}
	wifi, err := readWireless(p.wirelessPath)
	if err != nil {
		wifi = map[string]wirelessStatus{}
	}

	infos := make([]NetworkInterface, 0, len(ifaces))
	for _, i := range ifaces {
		addrs, _ := i.Addrs()
		infos = append(infos, interfaceInfo(i, addrs, wifi, p.sysClassNet))
	}
	sort.Slice(infos, func(a, b int) bool {
		return infos[a].Name < infos[b].Name
	})
	return infos, nil
}

func interfaceInfo(i net.Interface, addrs []net.Addr, wifi map[string]wirelessStatus, sysClassNet string) NetworkInterface {
	info := NetworkInterface{
		Name:            i.Name,
		HardwareAddress: i.HardwareAddr.String(),
		Up:              i.Flags&net.FlagUp != 0,
		Type:            classifyInterface(i, sysClassNet),
		Wireless:        wirelessInterface(sysClassNet, i.Name),
		// Empty slices, not nil: a nil []string marshals to null and the
		// client models address lists as arrays (§16).
		IPv4: make([]string, 0, len(addrs)),
		IPv6: make([]string, 0, len(addrs)),
	}
	global := false
	for _, a := range addrs {
		ipNet, ok := a.(*net.IPNet)
		if !ok || ipNet.IP == nil {
			continue
		}
		if v4 := ipNet.IP.To4(); v4 != nil {
			info.IPv4 = append(info.IPv4, v4.String())
			if !v4.IsLoopback() && !v4.IsLinkLocalUnicast() {
				global = true
			}
		} else {
			info.IPv6 = append(info.IPv6, ipNet.IP.String())
		}
	}
	if st, ok := wifi[i.Name]; ok {
		info.Connected = st.Status != 0 || global
		info.Signal = st.Level
		info.SignalAvailable = true
	}
	return info
}

func (p *LinuxProvider) Connections(ctx context.Context) ([]NetworkConnection, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ifaces, err := p.ifaces()
	if err != nil {
		return nil, err
	}
	wifi, err := readWireless(p.wirelessPath)
	if err != nil {
		wifi = map[string]wirelessStatus{}
	}
	return connectionsFromIfaces(ifaces, wifi, p.sysClassNet), nil
}

func connectionsFromIfaces(ifaces []net.Interface, wifi map[string]wirelessStatus, sysClassNet string) []NetworkConnection {
	var conns []NetworkConnection
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := i.Addrs()
		if err != nil {
			continue
		}
		addr := primaryAddress(addrs)
		if addr == "" {
			continue
		}
		conns = append(conns, NetworkConnection{
			Type:    classifyInterface(i, sysClassNet),
			Address: addr,
			Status:  "connected",
			Peer:    "",
		})
	}
	sort.Slice(conns, func(a, b int) bool {
		if conns[a].Type != conns[b].Type {
			return conns[a].Type < conns[b].Type
		}
		return conns[a].Address < conns[b].Address
	})
	return conns
}

func primaryAddress(addrs []net.Addr) string {
	var ipv4, ipv6, fallback string
	for _, a := range addrs {
		ipNet, ok := a.(*net.IPNet)
		if !ok || ipNet.IP == nil {
			continue
		}
		ip := ipNet.IP
		if v4 := ip.To4(); v4 != nil {
			if fallback == "" {
				fallback = v4.String()
			}
			if !v4.IsLoopback() && !v4.IsLinkLocalUnicast() {
				return v4.String()
			}
		} else {
			if ipv6 == "" && !ip.IsLinkLocalUnicast() {
				ipv6 = ip.String()
			}
		}
	}
	if ipv4 != "" {
		return ipv4
	}
	if ipv6 != "" {
		return ipv6
	}
	return fallback
}

func classifyInterface(i net.Interface, sysClassNet string) string {
	if i.Flags&net.FlagLoopback != 0 {
		return "loopback"
	}
	if wirelessInterface(sysClassNet, i.Name) {
		return "wireless"
	}
	switch {
	case strings.HasPrefix(i.Name, "docker"),
		strings.HasPrefix(i.Name, "veth"),
		strings.HasPrefix(i.Name, "br-"),
		strings.HasPrefix(i.Name, "virbr"),
		strings.HasPrefix(i.Name, "vnet"),
		strings.HasPrefix(i.Name, "tap"),
		strings.HasPrefix(i.Name, "tun"),
		strings.HasPrefix(i.Name, "vxlan"):
		return "virtual"
	}
	return "ethernet"
}

func wirelessInterface(sysClassNet, name string) bool {
	_, err := os.Stat(filepath.Join(sysClassNet, name, "wireless"))
	return err == nil
}

func (p *LinuxProvider) Bluetooth(ctx context.Context) ([]BluetoothDevice, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return readBluetooth(p.sysClassBluetooth)
}

func readBluetooth(root string) ([]BluetoothDevice, error) {
	adapters, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var devices []BluetoothDevice
	for _, a := range adapters {
		name := a.Name()
		if !strings.HasPrefix(name, "hci") {
			continue
		}
		adapterDir := filepath.Join(root, name)
		entries, err := os.ReadDir(adapterDir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			en := e.Name()
			if !strings.Contains(en, ":") {
				continue
			}
			d := BluetoothDevice{Adapter: name, Address: en}
			if data, err := os.ReadFile(filepath.Join(adapterDir, en, "name")); err == nil {
				d.Name = strings.TrimSpace(string(data))
			}
			devices = append(devices, d)
		}
	}
	sort.Slice(devices, func(a, b int) bool {
		if devices[a].Adapter != devices[b].Adapter {
			return devices[a].Adapter < devices[b].Adapter
		}
		return devices[a].Address < devices[b].Address
	})
	return devices, nil
}

func (p *LinuxProvider) USB(ctx context.Context) ([]USBDevice, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return readUSB(p.sysBusUSB)
}

var usbRootHub = regexp.MustCompile(`^usb[0-9]+$`)

func readUSB(root string) ([]USBDevice, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var devices []USBDevice
	for _, e := range entries {
		if usbRootHub.MatchString(e.Name()) {
			continue
		}
		dir := filepath.Join(root, e.Name())
		if _, err := os.Stat(filepath.Join(dir, "idVendor")); err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, "idProduct")); err != nil {
			continue
		}
		devices = append(devices, USBDevice{
			Bus:    readSysfsText(filepath.Join(dir, "busnum")),
			Device: readSysfsText(filepath.Join(dir, "devnum")),
			Name:   readSysfsText(filepath.Join(dir, "product")),
			Vendor: readSysfsText(filepath.Join(dir, "manufacturer")),
		})
	}
	sort.Slice(devices, func(a, b int) bool {
		if devices[a].Bus != devices[b].Bus {
			return compareNumeric(devices[a].Bus, devices[b].Bus)
		}
		return compareNumeric(devices[a].Device, devices[b].Device)
	})
	return devices, nil
}

func compareNumeric(a, b string) bool {
	ia, ea := strconv.Atoi(a)
	ib, eb := strconv.Atoi(b)
	if ea == nil && eb == nil && ia != ib {
		return ia < ib
	}
	return a < b
}

func readSysfsText(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

type wirelessStatus struct {
	Status int
	Link   int
	Level  int
	Noise  int
}

var wirelessLine = regexp.MustCompile(`^(\S+?):\s+([0-9a-fA-F]+)\s+(\d+)\.\s+(-?\d+)\.\s+(-?\d+)`)

func readWireless(path string) (map[string]wirelessStatus, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return parseWireless(f)
}

func parseWireless(r io.Reader) (map[string]wirelessStatus, error) {
	statuses := map[string]wirelessStatus{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "Inter-") || strings.HasPrefix(line, " face") {
			continue
		}
		m := wirelessLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		status, err := strconv.ParseUint(m[2], 16, 16)
		if err != nil {
			continue
		}
		link, _ := strconv.Atoi(m[3])
		level, _ := strconv.Atoi(m[4])
		noise, _ := strconv.Atoi(m[5])
		statuses[m[1]] = wirelessStatus{
			Status: int(status),
			Link:   link,
			Level:  level,
			Noise:  noise,
		}
	}
	return statuses, scanner.Err()
}
