//go:build !linux

package handlers

func getRawFsStats(_ string) (freeBytes uint64, totalBytes uint64) {
	return 0, 0
}
