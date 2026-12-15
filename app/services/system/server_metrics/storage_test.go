package server_metrics

import (
	"testing"

	"github.com/shirou/gopsutil/v4/disk"
	"github.com/stretchr/testify/require"
)

func TestStorageUsageCountsEachFilesystemOnce(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()

	u, err := disk.Usage(a)
	require.NoError(t, err)

	total, _ := storageUsage([]string{a, b})
	require.Equal(t, u.Total, total)
}

func TestStorageUsageSkipsMissingRoots(t *testing.T) {
	total, used := storageUsage([]string{"/nonexistent/storyden-volume"})
	require.Zero(t, total)
	require.Zero(t, used)
}
