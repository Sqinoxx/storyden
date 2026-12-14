//go:build unix

package asset_preview

import (
	"os/exec"
	"syscall"
)

// soffice forks soffice.bin, so a timeout must kill the whole group or the
// renderer keeps running and holding memory.
func setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
