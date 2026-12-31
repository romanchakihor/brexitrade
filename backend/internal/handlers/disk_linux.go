//go:build linux

package handlers

import "syscall"

func getHomeShareDiskUsage(path string) HomeShareDiskUsage {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil || stat.Blocks == 0 {
		return HomeShareDiskUsage{}
	}
	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bavail * uint64(stat.Bsize)
	usedPct := 0
	if total > 0 && total >= free {
		usedPct = int(((total - free) * 100) / total)
	}
	return HomeShareDiskUsage{
		FreeBytes:  free,
		TotalBytes: total,
		FreeHuman:  formatBytesUA(int64(free)),
		TotalHuman: formatBytesUA(int64(total)),
		UsedPct:    usedPct,
	}
}
