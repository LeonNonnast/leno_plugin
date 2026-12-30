//go:build !windows

package office

import (
	"errors"
	"syscall"
)

// alive fragt, ob der Prozess noch läuft.
func alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
