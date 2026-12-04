//go:build windows

package evidence

import (
	"os/exec"
	"strconv"
)

// Windows has no process groups. The nearest equivalent is the process tree,
// which taskkill /T walks by parent id.

func startGroup(cmd *exec.Cmd) {}

// cancelGroup runs while Wait still holds the scanner's process handle, so its
// id cannot have been reused yet and the tree under it is the scanner's own.
// If taskkill cannot run, the scanner itself is still killed.
func cancelGroup(cmd *exec.Cmd) error {
	if exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run() == nil {
		return nil
	}
	return cmd.Process.Kill()
}

// reapGroup does nothing: once Wait has returned, the scanner's id may already
// belong to an unrelated process, and killing a tree by that id could reach
// it. A child that outlives its scanner is left running.
func reapGroup(cmd *exec.Cmd) {}
