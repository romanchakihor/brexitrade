//go:build !linux

package handlers

func getHomeShareDiskUsage(_ string) HomeShareDiskUsage {
	return HomeShareDiskUsage{}
}
