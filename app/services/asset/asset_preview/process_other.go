//go:build !unix

package asset_preview

import "os/exec"

func setProcessGroup(cmd *exec.Cmd) {}
