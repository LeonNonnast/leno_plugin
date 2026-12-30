//go:build !windows

package office

import (
	"errors"
	"os/exec"
	"syscall"
)

// alive fragt, ob der Prozess noch läuft.
func alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// detach löst den Wächter vom Hook: eigene Sitzung, kein Terminal.
func detach(cmd *exec.Cmd) bool {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return true
}
