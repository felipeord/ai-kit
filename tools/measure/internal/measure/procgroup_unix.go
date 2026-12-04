//go:build !windows

package measure

import (
	"os/exec"
	"syscall"
)

// A recipe runs as the leader of its own process group, and cancelling it asks
// the whole group to stop: SIGTERM first, with WaitDelay as the hard limit.

func startGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func cancelGroup(cmd *exec.Cmd) error {
	return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
}
