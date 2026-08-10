package disk

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

var skipFilesystems = map[string]bool{
	"proc":            true,
	"sysfs":           true,
	"devtmpfs":        true,
	"devpts":          true,
	"tmpfs":           true,
	"ramfs":           true,
	"cgroup":          true,
	"cgroup2":         true,
	"pstore":          true,
	"securityfs":      true,
	"debugfs":         true,
	"tracefs":         true,
	"configfs":        true,
	"fusectl":         true,
	"hugetlbfs":       true,
	"mqueue":          true,
	"bpf":             true,
	"autofs":          true,
	"rpc_pipefs":      true,
	"efivarfs":        true,
	"nsfs":            true,
	"binfmt_misc":     true,
	"fuse.gvfsd-fuse": true,
}

type mountEntry struct {
	Device     string
	MountPoint string
	Filesystem string
	Options    []string
}

type LinuxProvider struct {
	mountsPath  string
	sysBlockDir string
	statfs      func(path string) (syscall.Statfs_t, error)
}

func New() *LinuxProvider {
	return &LinuxProvider{
		mountsPath:  "/proc/self/mounts",
		sysBlockDir: "/sys/block",
		statfs:      statfsDefault,
	}
}

func statfsDefault(path string) (syscall.Statfs_t, error) {
	var st syscall.Statfs_t
	err := syscall.Statfs(path, &st)
	return st, err
}

func (p *LinuxProvider) ListDisks(ctx context.Context) ([]Disk, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f, err := os.Open(p.mountsPath)
	if err != nil {
		return nil, fmt.Errorf("open mounts: %w", err)
	}
	defer f.Close()

	entries, err := parseMounts(f)
	if err != nil {
		return nil, fmt.Errorf("parse mounts: %w", err)
	}

	disks := make([]Disk, 0, len(entries))
	for _, e := range entries {
		if skipFilesystems[e.Filesystem] {
			continue
		}
		st, err := p.statfs(e.MountPoint)
		if err != nil {
			continue
		}
		disks = append(disks, diskFromMount(e, st, p.removable(e)))
	}
	sort.Slice(disks, func(i, j int) bool {
		return disks[i].MountPoint < disks[j].MountPoint
	})
	return disks, nil
}

func diskFromMount(e mountEntry, st syscall.Statfs_t, removable bool) Disk {
	bsize := uint64(st.Bsize)
	total := st.Blocks * bsize
	used := (st.Blocks - st.Bfree) * bsize
	available := st.Bavail * bsize

	var percent float64
	if total > 0 {
		percent = float64(used) / float64(total) * 100
		if percent < 0 {
			percent = 0
		}
		if percent > 100 {
			percent = 100
		}
	}

	return Disk{
		Device:         e.Device,
		MountPoint:     e.MountPoint,
		Filesystem:     e.Filesystem,
		TotalBytes:     total,
		UsedBytes:      used,
		AvailableBytes: available,
		UsagePercent:   percent,
		ReadOnly:       contains(e.Options, "ro"),
		Removable:      removable,
	}
}

func (p *LinuxProvider) removable(e mountEntry) bool {
	if !strings.HasPrefix(e.Device, "/dev/") {
		return false
	}
	name := strings.TrimPrefix(e.Device, "/dev/")
	return removableBlock(name, p.sysBlockDir)
}

func removableBlock(name, sysBlockDir string) bool {
	candidates := []string{name}
	if stripped := baseBlockDevice(name); stripped != name {
		candidates = append(candidates, stripped)
	}
	for _, c := range candidates {
		data, err := os.ReadFile(filepath.Join(sysBlockDir, c, "removable"))
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(data)) == "1" {
			return true
		}
	}
	return false
}

func baseBlockDevice(name string) string {
	if i := strings.LastIndexByte(name, 'p'); i > 0 && i+1 < len(name) {
		if allDigits(name[i+1:]) && strings.ContainsAny(name[:i], "0123456789") {
			return name[:i]
		}
	}
	return strings.TrimRight(name, "0123456789")
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func parseMounts(r io.Reader) ([]mountEntry, error) {
	scanner := bufio.NewScanner(r)
	var entries []mountEntry
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), " ")
		if len(fields) < 4 {
			continue
		}
		entries = append(entries, mountEntry{
			Device:     unescapeMountField(fields[0]),
			MountPoint: unescapeMountField(fields[1]),
			Filesystem: unescapeMountField(fields[2]),
			Options:    strings.Split(unescapeMountField(fields[3]), ","),
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func unescapeMountField(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '\\' && i+4 <= len(s) {
			if v, ok := parseOctal(s[i+1 : i+4]); ok {
				b.WriteByte(v)
				i += 4
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func parseOctal(s string) (byte, bool) {
	var v int
	for i := 0; i < 3; i++ {
		c := s[i]
		if c < '0' || c > '7' {
			return 0, false
		}
		v = v*8 + int(c-'0')
	}
	return byte(v), true
}

func contains(s []string, want string) bool {
	for _, v := range s {
		if v == want {
			return true
		}
	}
	return false
}
