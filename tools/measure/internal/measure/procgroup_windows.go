//go:build windows

package measure

import (
	"os/exec"
	"strconv"
)

// Windows has no process groups and no SIGTERM for console programs, so
// cancelling a recipe ends its process tree at once instead of asking it to
// stop. It runs while Wait still holds the recipe's process handle, so the id
// cannot have been reused yet. If taskkill cannot run, the recipe itself is
// still killed.

func startGroup(cmd *exec.Cmd) {}

func cancelGroup(cmd *exec.Cmd) error {
	if exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run() == nil {
		return nil
	}
	return cmd.Process.Kill()
}
