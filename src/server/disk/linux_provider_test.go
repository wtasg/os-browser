package disk

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestParseMounts(t *testing.T) {
	fixture := strings.Join([]string{
		"/dev/sda1 / ext4 rw,relatime 0 0",
		"proc /proc proc rw,nosuid,nodev,noexec 0 0",
		"/dev/disk/by-uuid/abc /media/My\\040Drive vfat ro,noatime 0 0",
		"\\040device /mount/with\\134backslash xfs rw 0 0",
		"short line",
		"",
	}, "\n")

	entries, err := parseMounts(strings.NewReader(fixture))
	if err != nil {
		t.Fatalf("parseMounts: %v", err)
	}
	if len(entries) != 4 {
		t.Fatalf("got %d entries, want 4", len(entries))
	}

	if got := entries[0].Device; got != "/dev/sda1" {
		t.Errorf("entry 0 device = %q", got)
	}
	if got := entries[0].MountPoint; got != "/" {
		t.Errorf("entry 0 mountpoint = %q", got)
	}
	if got := entries[0].Filesystem; got != "ext4" {
		t.Errorf("entry 0 fstype = %q", got)
	}
	if got := strings.Join(entries[0].Options, ","); got != "rw,relatime" {
		t.Errorf("entry 0 options = %q", got)
	}

	if got := entries[2].MountPoint; got != "/media/My Drive" {
		t.Errorf("escaped space mountpoint = %q, want %q", got, "/media/My Drive")
	}
	if got := entries[3].Device; got != " device" {
		t.Errorf("escaped octal device = %q, want %q", got, " device")
	}
	if got := entries[3].MountPoint; got != "/mount/with\\backslash" {
		t.Errorf("escaped backslash mountpoint = %q, want %q", got, "/mount/with\\backslash")
	}
}

func TestDiskFromMount(t *testing.T) {
	st := syscall.Statfs_t{
		Bsize:  1024,
		Blocks: 1000,
		Bfree:  200,
		Bavail: 100,
	}
	e := mountEntry{
		Device:     "/dev/sda1",
		MountPoint: "/",
		Filesystem: "ext4",
		Options:    []string{"rw", "relatime"},
	}
	d := diskFromMount(e, st, false)

	if d.TotalBytes != 1024000 {
		t.Errorf("TotalBytes = %d, want 1024000", d.TotalBytes)
	}
	if d.UsedBytes != 819200 {
		t.Errorf("UsedBytes = %d, want 819200", d.UsedBytes)
	}
	if d.AvailableBytes != 102400 {
		t.Errorf("AvailableBytes = %d, want 102400", d.AvailableBytes)
	}
	if d.UsagePercent != 80 {
		t.Errorf("UsagePercent = %v, want 80", d.UsagePercent)
	}
	if d.ReadOnly {
		t.Error("ReadOnly = true, want false")
	}
	if d.Removable {
		t.Error("Removable = true, want false")
	}

	ro := mountEntry{Device: "/dev/sdb1", MountPoint: "/mnt/usb", Filesystem: "vfat", Options: []string{"ro", "noatime"}}
	if d := diskFromMount(ro, st, true); !d.ReadOnly || !d.Removable {
		t.Errorf("ro mount: ReadOnly=%v Removable=%v, want true/true", d.ReadOnly, d.Removable)
	}
}

func TestDiskFromMountZeroTotal(t *testing.T) {
	d := diskFromMount(mountEntry{}, syscall.Statfs_t{}, false)
	if d.UsagePercent != 0 {
		t.Errorf("UsagePercent = %v, want 0 for zero total", d.UsagePercent)
	}
}

func TestBaseBlockDevice(t *testing.T) {
	cases := map[string]string{
		"sda":       "sda",
		"sda1":      "sda",
		"nvme0n1p2": "nvme0n1",
		"mmcblk0p1": "mmcblk0",
		"loop0":     "loop",
		"loop0p1":   "loop0",
	}
	for in, want := range cases {
		if got := baseBlockDevice(in); got != want {
			t.Errorf("baseBlockDevice(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRemovableBlock(t *testing.T) {
	dir := t.TempDir()
	removable := filepath.Join(dir, "sda", "removable")
	fixed := filepath.Join(dir, "sdb", "removable")
	if err := os.MkdirAll(filepath.Dir(removable), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(fixed), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(removable, []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fixed, []byte("0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if !removableBlock("sda", dir) {
		t.Error("removableBlock(sda) = false, want true")
	}
	if removableBlock("sdb", dir) {
		t.Error("removableBlock(sdb) = true, want false")
	}
	if removableBlock("missing", dir) {
		t.Error("removableBlock(missing) = true, want false")
	}
}

func TestRemovableBlockPartitionFallsBackToParent(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sda"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sda", "removable"), []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !removableBlock("sda1", dir) {
		t.Error("partition of removable device not detected via parent")
	}
}

func TestListDisks(t *testing.T) {
	fixture := strings.Join([]string{
		"/dev/sda1 / ext4 rw,relatime 0 0",
		"proc /proc proc rw,nosuid,nodev,noexec 0 0",
		"sysfs /sys sysfs rw,nosuid 0 0",
		"tmpfs /run tmpfs rw,nosuid 0 0",
		"/dev/sdb1 /mnt/usb vfat ro,noatime 0 0",
		"/dev/mapper/vg-root /home ext4 rw 0 0",
	}, "\n")
	mounts := filepath.Join(t.TempDir(), "mounts")
	if err := os.WriteFile(mounts, []byte(fixture), 0o644); err != nil {
		t.Fatal(err)
	}

	st := syscall.Statfs_t{
		Bsize:  1024,
		Blocks: 1000,
		Bfree:  200,
		Bavail: 100,
	}
	p := &LinuxProvider{
		mountsPath:  mounts,
		sysBlockDir: t.TempDir(),
		statfs: func(string) (syscall.Statfs_t, error) {
			return st, nil
		},
	}

	disks, err := p.ListDisks(context.Background())
	if err != nil {
		t.Fatalf("ListDisks: %v", err)
	}
	if len(disks) != 3 {
		t.Fatalf("got %d disks, want 3 (pseudo fs filtered)", len(disks))
	}

	wantOrder := []string{"/", "/home", "/mnt/usb"}
	for i, want := range wantOrder {
		if disks[i].MountPoint != want {
			t.Errorf("disk %d mountpoint = %q, want %q", i, disks[i].MountPoint, want)
		}
	}

	if disks[0].Device != "/dev/sda1" {
		t.Errorf("disk 0 device = %q", disks[0].Device)
	}
	if disks[0].Filesystem != "ext4" {
		t.Errorf("disk 0 fstype = %q", disks[0].Filesystem)
	}
	if disks[0].UsagePercent != 80 {
		t.Errorf("disk 0 usage = %v, want 80", disks[0].UsagePercent)
	}
	if !disks[2].ReadOnly {
		t.Error("disk 2 (vfat ro) ReadOnly = false, want true")
	}
}

func TestListDisksContextCancelled(t *testing.T) {
	p := &LinuxProvider{mountsPath: "/does/not/matter", statfs: statfsDefault}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := p.ListDisks(ctx); err == nil {
		t.Fatal("ListDisks with cancelled context: expected error")
	}
}

func TestListDisksMissingMounts(t *testing.T) {
	p := &LinuxProvider{mountsPath: "/does/not/exist", statfs: statfsDefault}
	if _, err := p.ListDisks(context.Background()); err == nil {
		t.Fatal("ListDisks with missing mounts file: expected error")
	}
}
