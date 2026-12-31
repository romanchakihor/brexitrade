//go:build linux

package main

import "syscall"

func getDiskUsage(path string) DiskUsage {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil || stat.Blocks == 0 {
		return DiskUsage{}
	}
	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bavail * uint64(stat.Bsize)
	usedPct := 0
	if total > 0 && total >= free {
		usedPct = int(((total - free) * 100) / total)
	}
	return DiskUsage{
		FreeBytes:  free,
		TotalBytes: total,
		FreeHuman:  formatBytes(int64(free)),
		TotalHuman: formatBytes(int64(total)),
		UsedPct:    usedPct,
	}
}
