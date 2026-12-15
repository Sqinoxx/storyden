package server_metrics

import "github.com/shirou/gopsutil/v4/disk"

func storageUsage(roots []string) (total, used uint64) {
	seen := map[uint64]bool{}
	for _, root := range roots {
		u, err := disk.Usage(root)
		if err != nil {
			continue
		}
		if dev, ok := deviceID(root); ok {
			if seen[dev] {
				continue
			}
			seen[dev] = true
		}
		total += u.Total
		used += u.Used
	}
	return total, used
}
