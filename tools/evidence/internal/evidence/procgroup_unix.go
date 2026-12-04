//go:build !windows

package evidence

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// A scanner runs as the leader of its own process group, so a timeout or the
// cleanup after a run reaches whatever it started as well as itself.

func startGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func cancelGroup(cmd *exec.Cmd) error {
	return killGroup(cmd.Process.Pid)
}

// reapGroup kills whatever the scanner left running after it exited. The group
// is still addressable by the leader's id once the leader is gone.
func reapGroup(cmd *exec.Cmd) {
	killGroup(cmd.Process.Pid)
}

func killGroup(leader int) error {
	err := syscall.Kill(-leader, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
}
