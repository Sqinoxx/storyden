//go:build !unix

package server_metrics

func deviceID(string) (uint64, bool) { return 0, false }
