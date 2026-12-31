//go:build !linux

package main

func getDiskUsage(_ string) DiskUsage {
	return DiskUsage{}
}
