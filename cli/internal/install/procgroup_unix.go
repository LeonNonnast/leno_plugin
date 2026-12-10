//go:build unix

package install

import (
	"os/exec"
	"syscall"
)

// killGroup startet den Client in einer eigenen Prozessgruppe und beendet
// beim Abbruch die ganze Gruppe, damit kein hängender Kindprozess (etwa
// hinter einem Startskript) zurückbleibt.
func killGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
