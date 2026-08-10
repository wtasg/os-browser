package disk

import "context"

type Provider interface {
	ListDisks(ctx context.Context) ([]Disk, error)
}

type Disk struct {
	Device         string  `json:"device"`
	MountPoint     string  `json:"mount_point"`
	Filesystem     string  `json:"filesystem"`
	TotalBytes     uint64  `json:"total_bytes"`
	UsedBytes      uint64  `json:"used_bytes"`
	AvailableBytes uint64  `json:"available_bytes"`
	UsagePercent   float64 `json:"usage_percent"`
	ReadOnly       bool    `json:"read_only"`
	Removable      bool    `json:"removable"`
}
