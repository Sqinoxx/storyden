//go:build unix

package server_metrics

import (
	"os"
	"syscall"
)

func deviceID(root string) (uint64, bool) {
	info, err := os.Stat(root)
	if err != nil {
		return 0, false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return uint64(st.Dev), true
}
